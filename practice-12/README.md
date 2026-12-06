# Практическая работа 12

**Подключение Swagger/OpenAPI и автоматическая генерация документации**

Боровская В.В.   ЭФМО-01-26

## Цель и выполненная работа

Подключить автогенерацию документации к CRUD заметок из практики 11 и предоставить интерактивный интерфейс на `/docs`. Использован подход code-first: комментарии в Go-коде и типы данных преобразуются генератором swag в спецификацию, которую отображает Swagger UI.


## Структура

```text
cmd/api/main.go                       запуск и общие аннотации API
internal/core/note.go                 Note с JSON-тегами и примерами
internal/core/service/note_service.go правила работы с заметками
internal/repo/note_mem.go             хранение в памяти
internal/repo/note_mem_test.go        проверки репозитория
internal/http/router.go               CRUD и маршруты /docs
internal/http/router_test.go          проверки CRUD
internal/http/docs_test.go            проверки документации и ресурсов UI
internal/http/handlers/notes.go       обработчики и аннотации операций
internal/http/handlers/dto.go         NoteCreate, NoteUpdate, ErrorResponse
docs/docs.go                          сгенерированная регистрация спецификации
docs/swagger.json                     сгенерированная спецификация JSON
docs/swagger.yaml                     сгенерированная спецификация YAML
scripts/swagger.ps1                   повторяемая генерация
screenshots/                          результаты ручных проверок
```

Файлы в `docs` не редактируются вручную: изменения вносятся в аннотации и Go-типы, затем запускается генератор.

## Как устроена генерация

В `main.go` указаны общие сведения:

```go
// @title Notes API
// @version 1.0
// @description CRUD заметок в памяти. Документация генерируется из Go-аннотаций.
// @BasePath /api/v1
```

Над обработчиками расположены аннотации. Например, список:

```go
// ListNotes godoc
// @Summary Список заметок
// @Description Все заметки по возрастанию ID. Пустой результат — []. Поиск и пагинация не реализованы.
// @Tags notes
// @Produce json
// @Success 200 {array} core.Note
// @Failure 500 {object} ErrorResponse "internal_server_error"
// @Router /notes [get]
```

Основные аннотации создания:

```go
// @Summary Создать заметку
// @Tags notes
// @Accept json
// @Produce json
// @Param input body NoteCreate true "Новая заметка"
// @Success 201 {object} core.Note
// @Header 201 {string} Location "Адрес созданной заметки"
// @Failure 400 {object} ErrorResponse "invalid_json или invalid_note_data"
// @Failure 415 {object} ErrorResponse "json_required"
// @Failure 500 {object} ErrorResponse "internal_server_error"
// @Router /notes [post]
```

Получение по ID:

```go
// @Summary Получить заметку
// @Tags notes
// @Produce json
// @Param id path int true "Положительный ID" minimum(1)
// @Success 200 {object} core.Note
// @Failure 400 {object} ErrorResponse "invalid_id"
// @Failure 404 {object} ErrorResponse "not_found"
// @Failure 500 {object} ErrorResponse "internal_server_error"
// @Router /notes/{id} [get]
```

Сочетание `@BasePath /api/v1` и `@Router /notes` даёт реальный адрес `/api/v1/notes`. Путь `/api/v1` не нужно дублировать в @Router.

NoteCreate и NoteUpdate используются непосредственно при декодировании запросов, а не только для документации. Примеры задаются тегом `example`. Тег `binding:"required"` помогает генератору отметить обязательный title; фактическая проверка выполняется кодом сервисного слоя, автоматически валидатор из тега не появляется.

## Публикация Swagger UI

В роутере импортируется сгенерированный пакет:

```go
_ "borovskaya/pr12/docs"
httpSwagger "github.com/swaggo/http-swagger"
```

Импорт с `_` запускает регистрацию спецификации. Без него UI не сможет получить описание API. Маршрут UI:

```go
r.Get("/docs/*", httpSwagger.Handler(httpSwagger.URL("/docs/doc.json")))
```

`GET /docs` перенаправляет на `/docs/index.html`. JSON доступен по `/docs/doc.json`. Адрес спецификации относительный к текущему серверу, внешний CDN для ресурсов интерфейса не нужен. Swagger UI отправляет запросы к тому же серверу.

## Генерация, запуск и сборка


```powershell
cd E:\study\MAGA\Ind_prog\practice-12
go mod download
.\scripts\swagger.ps1
go run ./cmd/api
```

Скрипт запускает фиксированную версию генератора без установки в PATH:


```powershell
go install github.com/swaggo/swag/cmd/swag@v1.16.6
swag init -g cmd/api/main.go -o docs --parseInternal
```

После запуска сервера ожидается:

```text
Server started at http://127.0.0.1:8080
```

Открыть [Swagger UI](http://localhost:8080/docs). Сервер оставить работающим. Остановка — Ctrl+C; после перезапуска заметки исчезают.

Проверки и сборка:

```powershell
go test ./... -count=1
go vet ./...
go build -o bin/api.exe ./cmd/api
```

Для запуска exe сначала остановить `go run`, затем выполнить `.\bin\api.exe`. После изменения аннотаций порядок такой: генерация → тесты → пересборка/перезапуск → обновление страницы браузера.

## Контракт пяти операций

| Метод и путь | Основной результат | Ошибки |
|---|---|---|
| GET /api/v1/notes | 200, массив по возрастанию ID | 500 |
| POST /api/v1/notes | 201, заметка и Location | 400, 415, 500 |
| GET /api/v1/notes/{id} | 200, заметка | 400, 404, 500 |
| PATCH /api/v1/notes/{id} | 200, изменённая заметка | 400, 404, 415, 500 |
| DELETE /api/v1/notes/{id} | 204, пустое тело | 400, 404, 500 |


### 1. Общий вид

На странице видны Notes API, Base URL `/api/v1`, пять операций в группе notes и раздел Models. 
![](screenshots/swagger-ui.png)

### 2. Создание через Try it out

Раскрыть **POST /notes**, нажать **Try it out**. В JSON оставить или ввести:

```json
{"title":"Первая заметка","content":"Это тест Swagger UI"}
```

![](screenshots/swagger-create.png)

### 3. Чтение

Раскрыть **GET /notes/{id}** → **Try it out** → в поле id ввести полученный ID → **Execute**. 
![](screenshots/swagger-get.png)


### 4. Обновление и удаление

Дополнительно для подтверждения CRUD выполнить **PATCH /notes/{id}** с тем же ID и телом:

```json
{"content":"Обновлено через Swagger UI"}
```

![](screenshots/patch.png)
![](screenshots/delete.png)

### 5. Генерация

![](screenshots/generation.png)




## Результаты проверки

- Сгенерированы docs.go, swagger.json, swagger.yaml; пять операций, модели Note, NoteCreate, NoteUpdate и ErrorResponse присутствуют.
- Автотест проверил перенаправление `/docs`, HTML Swagger UI, CSS/JavaScript, JSON спецификации, BasePath и успешные статусы пяти методов.
- CRUD и проверки репозитория из практики 11 прошли после подключения документации.
- `go vet` и сборка exe завершились успешно.
- В браузере открыт Swagger UI и выполнен POST через Try it out → Execute: получен реальный 201, корректный Request URL и заметка с кириллицей.
- После уточнения схемы ErrorResponse документация повторно сгенерирована, тесты и сборка повторно прошли. Проверочный сервер остановлен.
- Пользовательские скриншоты пока не добавлены. Аннотации и сценарии проверки подготовлены в этом отчёте.

## Выводы

К существующему API подключены автогенерация и интерактивная документация. Модели запросов используются и в коде, и в аннотациях; скрипт фиксирует версию генератора и параметры запуска. Swagger UI позволяет выполнить запрос и сравнить фактический ответ с описанием. Генерация не заменяет тесты и не доказывает корректность аннотаций: при изменении поведения нужно обновить комментарии и повторить проверки.

## Контрольные вопросы

1. **OpenAPI и Swagger.** OpenAPI — спецификация описания API; Swagger — семейство инструментов, включая UI. Выбранная версия swag создаёт прежний формат Swagger 2.0; это не тот же синтаксис, что OAS 3.
2. **Code-first и schema-first.** При code-first описание генерируется из кода и аннотаций: удобно для готового сервиса, но комментарии могут устареть. При schema-first сначала задаётся контракт, затем генерируются типы/интерфейсы; легче согласовать API заранее, но нужно поддерживать реализацию по схеме.
3. **Обязательные разделы.** Для OAS 3.0.3 верхний уровень требует openapi, info и paths; info содержит title и version. Servers и components не обязательны. В нашем Swagger 2.0 используются swagger, info, paths; модели помещены в definitions.
4. **components.schemas.** В OAS 3 это переиспользуемые схемы, на которые ссылаются через `$ref: '#/components/schemas/Note'`. В Swagger 2.0 аналог — `#/definitions/core.Note`. Одна модель используется в нескольких ответах без копирования определения.
5. **Аннотации.** @Param описывает входной параметр, @Success/@Failure — статусы и схемы ответа, @Router — путь и HTTP-метод, @Security — требуемую схему доступа. Это описание; само по себе оно не создаёт маршрут или проверку токена.
6. **Публикация и ограничение доступа.** Подключить http-swagger на `/docs/*`, зарегистрировать пакет docs и дать UI адрес JSON. При необходимости поставить middleware или ограничение reverse proxy на весь префикс, включая doc.json. Здесь документация доступна локально без аутентификации.
7. **Актуальность.** После изменения DTO, маршрута или статуса исправить аннотации, запустить генератор, проверить diff и тесты, пересобрать сервер. В CI можно повторять генерацию и отклонять изменения с незакоммиченным отличием docs.
8. **Bearer в спецификации.** В OAS 3 задаётся security scheme `type: http`, `scheme: bearer`, затем security у операций. В Swagger 2.0 обычно используется apiKey в заголовке Authorization; в UI вводят `Bearer <token>`. Появляется кнопка Authorize, но реальную проверку по-прежнему реализует сервер. В текущем проекте JWT нет, поэтому фиктивная защита в документацию не добавлена.
