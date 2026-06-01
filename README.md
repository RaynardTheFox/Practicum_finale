# Планировщик задач

Веб-приложение — TODO-лист с дедлайнами, комментариями и правилами повторения задач.

## Запуск

```bash
go run main.go
```

Браузер: http://localhost:7540/ (вход: `/login.html`, если задан пароль).

## Переменные окружения

| Переменная | По умолчанию | Описание |
|------------|--------------|----------|
| `TODO_PORT` | `7540` | Порт сервера |
| `TODO_DBFILE` | `scheduler.db` | Файл SQLite |
| `TODO_PASSWORD` | — | Пароль; если пусто — аутентификация выключена |

## Тесты

В одном терминале: `go run main.go`, в другом:

```bash
go test ./tests
```

Параметры в `tests/settings.go`: `Port`, `DBFile`, `FullNextDate`, `Search`, `Token` (JWT при включённом `TODO_PASSWORD`).

## API

| Метод | Путь | Описание |
|-------|------|----------|
| GET | `/api/tasks` | Список задач (`?search=` — текст или `ДД.ММ.ГГГГ`) |
| POST | `/api/task` | Создать задачу |
| GET | `/api/task?id=` | Получить задачу |
| PUT | `/api/task` | Изменить задачу |
| DELETE | `/api/task?id=` | Удалить задачу |
| POST | `/api/task/done?id=` | Отметить выполненной |
| GET | `/api/nextdate` | Следующая дата (`now`, `date`, `repeat`) |
| POST | `/api/signin` | Вход (`password` → `token`) |
