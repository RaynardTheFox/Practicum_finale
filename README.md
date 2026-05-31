# Планировщик задач

Веб-приложение — аналог TODO-листа с поддержкой повторяющихся задач. Пользователь может добавлять, редактировать, удалять и отмечать выполненными задачи с дедлайном, заголовком, комментарием и правилами повторения.

## Задания со звёздочкой

- Порт сервера через переменную окружения `TODO_PORT`
- Путь к БД через переменную окружения `TODO_DBFILE`
- Правила повторения `w` (по дням недели) и `m` (по дням месяца)
- Поиск задач по тексту и дате (`/api/tasks?search=...`)
- JWT-аутентификация через `TODO_PASSWORD`
- Docker-образ для деплоя

## Запуск локально

```bash
go run main.go
```

Приложение доступно по адресу: http://localhost:7540/

### Переменные окружения

| Переменная       | Описание                          | По умолчанию    |
|------------------|-----------------------------------|-----------------|
| `TODO_PORT`      | Порт HTTP-сервера                 | `7540`          |
| `TODO_DBFILE`    | Путь к файлу SQLite               | `scheduler.db`  |
| `TODO_PASSWORD`  | Пароль для входа (JWT). Если пуст — аутентификация отключена | — |

Пример (PowerShell):

```powershell
$env:TODO_PORT = "7540"
$env:TODO_DBFILE = "scheduler.db"
$env:TODO_PASSWORD = "mysecretpassword123"
go run main.go
```

Страница входа: http://localhost:7540/login.html

После успешного входа токен выводится в консоль сервера — его можно использовать для тестов.

## Запуск тестов

Перед запуском тестов сервер должен быть запущен:

```bash
go run main.go
```

В другом терминале:

```bash
go test ./tests
```

Параметры в `tests/settings.go`:

```go
var Port = 7540
var DBFile = "../scheduler.db"
var FullNextDate = true   // тесты правил w и m
var Search = true         // тесты поиска
var Token = ``            // JWT-токен, если включён TODO_PASSWORD
```

Если задан `TODO_PASSWORD`, получите токен через `/api/signin` и укажите его в `Token`.

## Docker

Сборка образа:

```bash
docker build -t scheduler .
```

Запуск с БД на хосте (Windows):

```powershell
docker run -p 7540:7540 `
  -v ${PWD}/scheduler.db:/data/scheduler.db `
  -e TODO_DBFILE=/data/scheduler.db `
  -e TODO_PASSWORD=mysecretpassword123 `
  scheduler
```

Откройте http://localhost:7540/

## API

| Метод  | Путь              | Описание                |
|--------|-------------------|-------------------------|
| GET    | `/api/tasks`      | Список задач            |
| POST   | `/api/task`       | Добавить задачу         |
| GET    | `/api/task?id=`   | Получить задачу         |
| PUT    | `/api/task`       | Изменить задачу         |
| DELETE | `/api/task?id=`   | Удалить задачу          |
| POST   | `/api/task/done`  | Отметить выполненной    |
| GET    | `/api/nextdate`   | Следующая дата          |
| POST   | `/api/signin`     | Вход по паролю          |
