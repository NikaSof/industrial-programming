# Практическая работа 10

**JWT-аутентификация и middleware авторизации**

Боровская В.В.  ЭФМО-01-26

## Выполненное задание

Создан отдельный Go-сервис с двумя учебными пользователями в памяти и bcrypt-хэшами паролей. После входа сервер выдаёт HS256 access-токен на 15 минут и refresh-токен на 7 дней. Middleware проверяет access и передаёт claims в context. RBAC ограничивает доступ к статистике ролью admin; ABAC разрешает user получать только собственный профиль.

POST `/api/v1/refresh` выдаёт новую пару и отзывает использованный refresh. Blacklist - защищённая mutex карта `jti → exp`; истёкшие записи удаляются при обновлении. Одновременное использование одного refresh допускает только одну успешную ротацию.

## Структура

```text
cmd/server/main.go                 конфигурация и HTTP-сервер
internal/http/router.go            маршруты и порядок middleware
internal/http/router_test.go       проверки потока входа и доступа
internal/http/middleware/authn.go  проверка access и context claims
internal/http/middleware/authz.go  роли и владение профилем
internal/core/user.go              профиль пользователя
internal/core/service.go           login, refresh, me, профиль, статистика
internal/repo/user_mem.go          два пользователя с bcrypt-хэшами
internal/platform/jwt/jwt.go       HS256, claims, ротация и blacklist
internal/platform/jwt/jwt_test.go  негативные проверки JWT
internal/platform/config/config.go переменные окружения
scripts/check.ps1                  curl-прогон с проверкой статусов
screenshots/                      результаты ручных проверок
```

## Запуск и сборка

```powershell
cd E:\study\MAGA\Ind_prog\practice-10
go mod download

# Случайный секрет создаётся локально и не записывается в репозиторий.
$secretBytes = New-Object byte[] 32
$rng = [System.Security.Cryptography.RandomNumberGenerator]::Create()
$rng.GetBytes($secretBytes)
$rng.Dispose()
$env:JWT_SECRET = [Convert]::ToBase64String($secretBytes)
$env:JWT_TTL = '15m'
$env:APP_PORT = '8080'
go run ./cmd/server
```

Ожидается строка с датой и временем:

```text
Listening on http://127.0.0.1:8080; access TTL=15m0s; refresh TTL=168h
```



| Переменная | Назначение | Значение |
|---|---|---|
| JWT_SECRET | Секрет HS256 | Обязателен, минимум 32 байта; генерируется случайно |
| JWT_TTL | Время жизни access | По умолчанию 15m, минимум 1s |
| APP_PORT | Локальный HTTP-порт | По умолчанию 8080 |

Refresh TTL фиксирован: 7 дней (168 часов). `.env` не загружается. При занятом порте задать `$env:APP_PORT = '8081'` и использовать 8081 в запросах.

Проверки и сборка:

```powershell
go test ./... -count=1
go vet ./...
go build -o bin/server.exe ./cmd/server
```

Тесты выводят `ok`; vet и build при успехе обычно ничего не выводят. Остановить `go run`, затем в терминале с переменными запустить:

```powershell
.\bin\server.exe
```


## Пользователи и маршруты

| ID | Email | Пароль для демонстрации | Роль |
|---|---|---|---|
| 1 | admin@example.com | secret123 | admin |
| 2 | user@example.com | secret123 | user |





| Метод и путь | Доступ | Результат |
|---|---|---|
| POST /api/v1/login | Email и пароль | Пара access/refresh |
| POST /api/v1/refresh | Refresh в JSON | Новая пара; старый refresh отзывается |
| GET /api/v1/me | Access, admin или user | Профиль из claims |
| GET /api/v1/admin/stats | Access, только admin | `{"users":2,"version":"1.0"}` |
| GET /api/v1/users/{id} | User - свой ID; admin - любой существующий | Профиль из памяти |



## Как работает JWT

Токен имеет три части: header.payload.signature. Payload кодируется, но не шифруется; паролей и bcrypt-хэшей там нет. Claims: строковый `sub`, `email`, `role`, `iat`, `exp`, `iss=pz10-auth`, `aud=pz10-clients`, случайный `jti` и `token_type` (access/refresh).

Проверка допускает только HS256, требует exp, проверяет подпись, срок, issuer, audience и тип токена. Refresh не принимается на защищённых маршрутах, access не принимается для обновления. Случайный jti обеспечивает разные токены даже при выпуске в одну секунду.

Цепочка: запрос → AuthN → AuthZ/OwnProfile → обработчик. AuthN читает `Authorization: Bearer <access>`, проверяет JWT и кладёт типизированные claims в context. Отсутствующий/недействительный токен даёт 401; корректный токен без нужных прав - 403.

Обновление проверяет refresh, создаёт пару и записывает jti старого refresh в blacklist. Блокировка охватывает проверку и отзыв, исключая двойную ротацию. Старый access при этом не отзывается и работает до exp.



### 1. Вход администратора

```text
POST http://localhost:8080/api/v1/login
```

```json
{"email":"admin@example.com","password":"secret123"}
```



![](screenshots/login.png)

### 2. Профиль администратора

```text
GET http://localhost:8080/api/v1/me
```

Bearer Token: `{{adminAccess}}`. Ожидается 200:

```json
{"id":1,"email":"admin@example.com","role":"admin"}
```

![](screenshots/me-admin.png)

### 3. Статистика администратора

```text
GET http://localhost:8080/api/v1/admin/stats
```

Bearer Token: `{{adminAccess}}`.

![](screenshots/stats-admin.png)

### 5. Проверка ABAC

С Bearer Token `{{userAccess}}`:

```text
GET http://localhost:8080/api/v1/users/2
```

![](screenshots/own-profile.png)

```text
GET http://localhost:8080/api/v1/users/1
```

![](screenshots/other-profile.png)

### 6. Обновление пары

```text
POST http://localhost:8080/api/v1/refresh
```

Authorization: No Auth. Body:

```json
{"refresh":"{{userRefresh}}"}
```


![](screenshots/refresh.png)

![](screenshots/refresh-reused.png)

![](screenshots/me-refreshed.png)



### Дополнительные проверки

| Сценарий | Ожидается |
|---|---|
| /me без Authorization | 401 unauthocd rized |
| /me с повреждённым, истёкшим или refresh-токеном | 401 unauthorized |
| /refresh с access вместо refresh | 401 unauthorized |
| /login с неверным паролем | 401 unauthorized |
| /login с пустыми полями | 400 invalid_credentials |
| POST с неверным Content-Type | 415 json_required |
| POST с повреждённым JSON | 400 invalid_json |


## Контрольные вопросы

1. **Claims и exp.** Claims - утверждения о пользователе или токене. Registered claims имеют стандартные имена, например sub, exp, iss. Public claims используют согласованные имена без коллизий; private определены участниками приложения, например наш token_type. После exp токен должен отклоняться, иначе украденный токен мог бы действовать бессрочно.
2. **JWT и сессии.** Сервер проверяет подпись access без поиска серверной сессии, что удобно для нескольких экземпляров API. Сессионная cookie обычно содержит ID, по которому сервер находит сессию и может немедленно удалить её. У JWT сложнее немедленный отзыв; refresh-blacklist в этой работе уже является серверным состоянием. Cookie - способ передачи/хранения, в неё также можно поместить JWT.
3. **Порядок middleware.** AuthN проверяет токен и создаёт доверенные claims в context. Затем AuthZ решает, разрешён ли маршрут этой роли. Без AuthN авторизация либо не имеет данных, либо рискует довериться неподтверждённым значениям.
4. **RBAC и ABAC.** RBAC подходит для групп прав: статистика только admin. ABAC проверяет атрибуты запроса и ресурса: ID профиля равен sub пользователя. Их можно сочетать: admin получает расширенный доступ, user - только к своему ресурсу.
5. **Пароли, соль, pepper.** Хранят bcrypt/Argon2-хэш, а не открытый пароль. Эти алгоритмы делают перебор дороже, чем быстрый SHA-256. Случайная соль различает хэши одинаковых паролей и хранится вместе с хэшем. Pepper - дополнительный общий секрет вне базы; в этой практике он не используется.
