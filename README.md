# 📋 Task Scheduler — очередь задач с веб-интерфейсом

Сервис фоновой обработки задач с приоритетами, retry-логикой, dead letter queue и cron-расписанием.
Веб-дашборд показывает статусы задач, throughput и ошибки в реальном времени.

## Стек

`Go` `PostgreSQL` `Redis` `chi` `JWT` `Prometheus` `Docker Compose` `GitHub Actions CI`

## Возможности

- **Очередь задач** — приоритеты (high / normal / low), параллельная обработка воркерами
- **Retry с exponential backoff** — настраиваемое число попыток, задержка удваивается при каждой
- **Dead Letter Queue** — задачи превысившие лимит попыток изолируются для ручного разбора
- **Cron-расписание** — повторяющиеся задачи: ежедневно, еженедельно, ежемесячно, ежегодно
- **Rate limiting** — защита от перегрузки на уровне middleware
- **Graceful shutdown** — воркеры корректно завершают текущие задачи при остановке сервиса
- **Веб-дашборд** — статусы задач, throughput, счётчик ошибок, очередь в реальном времени
- **REST API + OpenAPI** — задокументированный API, Swagger UI
- **JWT аутентификация** — защищённые эндпоинты
- **Метрики** — Prometheus + Grafana, дашборд с RPS, латентностью, состоянием очереди

## Быстрый старт

```bash
git clone https://github.com/ashcld/TaskScheduler.git
cp .env.example .env
make up
make migrate
```

## Архитектура

```
HTTP Layer (chi router)
    │
    ├── Auth Middleware (JWT)
    ├── Rate Limiter
    └── Handlers
            │
        Service Layer
            │
    ┌───────┴────────┐
    │                │
 PostgreSQL       Redis
 (tasks, DLQ)    (queue, cache)
    │
 Worker Pool ──→ Retry Logic ──→ Dead Letter Queue
```

## Запуск локально

### Требования

- Go 1.25+

### Настройка переменных окружения

Приложение использует `.env` файл для конфигурации. Скопируйте шаблон `.env.example` в новый файл `.env` и заполните его:

Пример содержимого файла `.env`:

```env
TODO_PORT=7540
TODO_DBPATH=scheduler.db
TODO_PASSWORD=sydney
```

| Переменная      | Описание                                                         | По умолчанию   |
| --------------- | ---------------------------------------------------------------- | -------------- |
| `TODO_PORT`     | Порт веб-сервера                                                 | `7540`         |
| `TODO_DBPATH`   | Путь к файлу базы данных SQLite                                  | `scheduler.db` |
| `TODO_PASSWORD` | Пароль для входа. Если пароль не задан, то авторизация отключена | —              |

### Запуск

```bash
go run ./cmd/scheduler/main.go
```

Приложение будет доступно по адресу: [http://localhost:7540]

## Запуск тестов

1. Откройте файл `tests/settings.go` и настройте параметры:

```go
var Port = 7540                // порт сервера
var DBFile = "../scheduler.db" // путь к БД относительно папки tests
var FullNextDate = true        // включить тесты правил w и m
var Search = true              // включить тесты поиска
var Token = ``                 // JWT-токен
```

2. Если в `.env` задан `TODO_PASSWORD`, нужно будет получить JWT-токен. Для его получения запустите сервер, затем выполните запрос:

```bash
curl -X POST http://localhost:7540/api/signin \
  -d '{"password":"sydney"}'
```

Скопируйте значение поля `token` из ответа и вставьте в `settings.go`.

Токен действителен 8 часов. Если тесты начинают падать с ошибкой авторизации — получите новый токен.

3. Запустите тесты:

```bash
go test ./tests
```

## Сборка и запуск через Docker

### Сборка образа

```bash
docker build -t scheduler .
```

### Запуск контейнера

База данных хранится на хосте, поэтому при перезапуске или удалении контейнера ваши данные сохраняются.

**Без пароля:**

```bash
docker run -d \
  -p 7540:7540 \
  -v $(pwd)/scheduler.db:/app/scheduler.db \
  --name scheduler \
  scheduler
```

**С паролем:**

```bash
docker run -d \
  -p 7540:7540 \
  -v $(pwd)/scheduler.db:/app/scheduler.db \
  -e TODO_PASSWORD=sydney \
  --name scheduler \
  scheduler
```

Приложение будет доступно по адресу: [http://localhost:7540]

### Остановка контейнера

```bash
docker stop scheduler
docker rm scheduler
```
