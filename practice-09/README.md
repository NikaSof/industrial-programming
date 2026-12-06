# Практическая работа 9

Боровская В.В. ЭФМО-01-26

## Цель и результат

Реализован сервис регистрации и входа пользователей на Go, chi, PostgreSQL и GORM. При регистрации пароль хэшируется bcrypt, в базе сохраняются email и хэш. При входе введённый пароль проверяется по сохранённому хэшу. Успех возвращает `status: ok`, ID и email. 

## Структура

```text
cmd/api/main.go                       запуск, миграция и два маршрута
internal/core/user.go                 модель пользователя
internal/repo/postgres.go             подключение к PostgreSQL
internal/repo/user_repo.go            создание пользователя и поиск email
internal/http/handlers/auth.go        Register, Login, JSON и валидация
internal/http/handlers/auth_test.go   проверка с реальной PostgreSQL
internal/platform/config/config.go   переменные окружения
docker-compose.yml                   отдельная учебная PostgreSQL
screenshots/                         результаты проверок
```

## Запуск



```powershell
cd E:\study\MAGA\Ind_prog\practice-09
docker compose up -d
docker compose ps
docker compose exec -T postgres pg_isready -U practice09 -d pz9
go mod download
$env:DB_DSN = 'postgres://practice09:practice09@127.0.0.1:5439/pz9?sslmode=disable'
$env:BCRYPT_COST = '12'
$env:APP_ADDR = '127.0.0.1:8080'
go run ./cmd/api
```

Docker публикует PostgreSQL только на локальном порту 5439; учебные имя и пароль указаны в Compose. Том `postgres_data` сохраняет данные между запусками. `pg_isready` должен сообщить `accepting connections`; если база ещё инициализируется, повторить проверку.

Сервер выводит сообщения с датой и временем:

```text
AutoMigrate users: OK; bcrypt cost: 12
Listening on http://127.0.0.1:8080
```



Если порт занят, задать `$env:APP_ADDR = '127.0.0.1:8081'` и использовать 8081 в Postman.

Повторный запуск: Docker Desktop → `docker compose up -d` → переменные окружения → `go run ./cmd/api`. PostgreSQL останавливается командой `docker compose stop`; данные остаются. Не использовать `docker compose down -v`, если данные нужно сохранить.

## Сборка и проверки

```powershell
go vet ./...
go build -o bin/api.exe ./cmd/api
.\bin\api.exe
```



Интеграционный тест можно запускать с той же учебной базой: он создаёт два пользователя с уникальными тестовыми email и удаляет только их после проверки.

```powershell
$env:TEST_DB_DSN = 'postgres://practice09:practice09@127.0.0.1:5439/pz9?sslmode=disable'
go test ./... -count=1 -v
Remove-Item Env:TEST_DB_DSN -ErrorAction SilentlyContinue
```

## Проверка через Postman

Для обоих маршрутов выбрать POST, Body → raw → JSON. Заголовок `Content-Type: application/json`. 

### Успешная регистрация

```text
POST http://localhost:8080/auth/register
```

```json
{"email":"user@example.com","password":"Secret123!"}
```

Ожидается `201 Created`:

```json
{"status":"ok","user":{"id":1,"email":"user@example.com"}}
```

 Email приводится к нижнему регистру, пробелы по краям удаляются. Пароль не обрезается и не меняется. Проверяется синтаксис email, а не существование почтового ящика. Пароль должен содержать минимум 8 Unicode-символов и максимум 72 байта UTF-8.

![](screenshots/register.png)

### Повторная регистрация

```text
POST http://localhost:8080/auth/register
```

```json
{"email":"user@example.com","password":"AnotherPass"}
```

Ожидается `409 Conflict`:

```json
{"error":"email_taken"}
```

Уникальный индекс базы запрещает дубликат. Пароль первого пользователя остаётся прежним. Регистрация с `USER@example.com` также считается повторной.

![](screenshots/register-conflict.png)

### Успешный вход

```text
POST http://localhost:8080/auth/login
```

```json
{"email":"user@example.com","password":"Secret123!"}
```

Ожидается `200 OK` и `{"status":"ok","user":{"id":1,"email":"user@example.com"}}` с реальным ID. Токена в ответе нет.

![](screenshots/login.png)

### Неверный пароль

```text
POST http://localhost:8080/auth/login
```

```json
{"email":"user@example.com","password":"wrong"}
```

Ожидается `401 Unauthorized`:

```json
{"error":"invalid_credentials"}
```

Вход с отсутствующим email возвращает такой же статус и тело. Это не раскрывает причину ошибки в сообщении, но не означает полного устранения различий по времени ответа.

![](screenshots/login-invalid.png)

### Дополнительная валидация

| Запрос | Ожидаемый статус | error |
|---|---|---|
| Регистрация с email `invalid` | 400 | invalid_email |
| Регистрация с паролем `short` | 400 | password_min_8_chars_max_72_bytes |
| Регистрация с паролем длиннее 72 байт | 400 | password_min_8_chars_max_72_bytes |
| Вход с пустым email или паролем | 400 | email_and_password_required |
| Повреждённый JSON или неизвестное поле | 400 | invalid_json |
| Сбой БД при запросе | 500 | db_error |

## Код регистрации и входа

Полные обработчики находятся в [auth.go](internal/http/handlers/auth.go). Последовательность Register: JSON → нормализация email → проверка email и длины пароля → bcrypt → INSERT → 201. 

```go
hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), h.BcryptCost)
if err != nil {
    writeErr(w, 500, "hash_failed")
    return
}
u := core.User{Email: in.Email, PasswordHash: string(hash)}
```

Создание выполняется через `h.Users.Create(ctx, &u)`. `ErrEmailTaken` преобразуется в 409; другие ошибки базы - в 500. Успешный ответ содержит только ID и email.

Последовательность Login: JSON → проверка обязательных полей → поиск нормализованного email → сравнение пароля → 200. После успешного поиска пользователя:

```go
if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(in.Password)) != nil {
    writeErr(w, 401, "invalid_credentials")
    return
}
writeJSON(w, 200, authResp{
    Status: "ok",
    User: map[string]any{"id": u.ID, "email": u.Email},
})
```

Хэш не расшифровывается. Проверку выполняет bcrypt, используя параметры и соль из сохранённой строки. Повторный GenerateFromPassword при входе не нужен: он создал бы новую соль.

## Модель и AutoMigrate

`User` содержит ID, Email, PasswordHash, CreatedAt, UpdatedAt. У Email заданы `uniqueIndex`, `size:255`, `not null`; у хэша - `size:255`, `not null` и `json:"-"`. При запуске вызывается:

```go
return r.db.WithContext(ctx).AutoMigrate(&core.User{})
```

GORM создаёт таблицу `users` и уникальный индекс email. При подключении включён `TranslateError: true`, чтобы ошибка уникальности преобразовывалась в `gorm.ErrDuplicatedKey`. SQL-лог GORM выключен, поскольку INSERT содержит хэш.

Проверить миграцию из PowerShell:

```powershell
docker compose exec -T postgres psql -U practice09 -d pz9 -c '\d users'
```

Ожидаются столбцы `id`, `email`, `password_hash`, `created_at`, `updated_at` и уникальный индекс `idx_users_email`.

Проверка хранения без вывода самого хэша:

```powershell
docker compose exec -T postgres psql -U practice09 -d pz9 -c "SELECT id, email, length(password_hash) AS hash_length, left(password_hash, 7) AS bcrypt_parameters FROM users ORDER BY id;"
```

После регистрации ожидается пользователь, `hash_length = 60`, `bcrypt_parameters = $2a$12$` при cost 12. Само совпадение длины и префикса не доказывает корректность хэша: в интеграционном тесте дополнительно выполняется CompareHashAndPassword.



## Выводы и контрольные вопросы

1. **Пароль, хэш и соль.** Открытый пароль можно сразу использовать после утечки базы. По хэшу пароль проверяют, но не расшифровывают; слабый пароль всё ещё можно подобрать. Случайная соль делает хэши одинаковых паролей разными. bcrypt намеренно требует времени, а SHA-256 слишком быстр для непосредственного хранения паролей.
2. **Параметр cost.** Повышение cost на 1 примерно удваивает работу bcrypt, снижение ускоряет и проверку, и подбор. Значение выбирают по измерениям на целевом оборудовании с учётом нагрузки. 
3. **Статусы.** Регистрация: 201 при успехе, 409 при занятом email, 400 при неверном вводе. Вход: 200 при успехе, 401 при неверной паре, 400 при отсутствующих полях. Ошибки базы - 500.
4. **Подробные ошибки входа.** Разные сообщения «email не найден» и «пароль неверен» помогают узнать зарегистрированные адреса. Поэтому в обоих случаях возвращается `invalid_credentials`. Регистрация по заданию сообщает о дубликате через 409.
5. **Почему нет токена.** Работа проверяет регистрацию, хранение и сравнение паролей. Ответ `ok` не создаёт авторизованную сессию. В практике 10 после успешной проверки появится JWT и его проверка при обращении к защищённым маршрутам.
