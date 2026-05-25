# QuickSlot

Backend-платформа онлайн-записи: REST API на Go с JWT/RBAC, транзакционным бронированием слотов, Redis-кэшем, event-driven уведомлениями через Kafka и контейнеризованной инфраструктурой (Docker Compose). Архитектура: **handler - service - repository**.

## Highlights

- REST API (Go 1.22+ routing) с валидацией входных данных и единым JSON-форматом ошибок
- JWT (HS256) + роли `USER` / `ADMIN`
- MySQL: транзакции и `SELECT … FOR UPDATE` при бронировании (защита от double-booking)
- Redis: кэширование организаций и сотрудников
- Kafka: асинхронные события `appointment.booked` / `appointment.cancelled`
- Фоновый worker (goroutine): очистка просроченных слотов
- Rate limiting (per IP), CORS, graceful shutdown
- Отдельный notification microservice (Kafka consumer)
- Unit-тесты: service, middleware, httputil, JWT

## Tech Stack

| Категория | Технологии |
|-----------|------------|
| Backend | Go 1.25, `net/http`, layered architecture |
| Database | MySQL 8.0, sqlx, golang-migrate |
| Cache | Redis 7 |
| Messaging | Kafka (Redpanda), segmentio/kafka-go |
| Auth | JWT HS256, bcrypt |
| API docs | Swagger UI (`/swagger/index.html`) |
| Infra | Docker, Docker Compose, GitHub Actions (CI) |

## Запуск

### С Docker

```bash
docker-compose up --build
```

Приложение будет доступно на `http://localhost:8080`.

### Локально

1. Создать MySQL базу данных `QuickSlot`
2. Скопировать `.env.example` в `.env` и заполнить данные
3. Запустить миграции вручную или через код
4. Запустить приложение:

```bash
go run ./cmd/app
```

## Переменные окружения

| Переменная | Описание | По умолчанию |
|---|---|---|
| DB_HOST | Хост MySQL | localhost |
| DB_PORT | Порт MySQL | 3306 |
| DB_USER | Пользователь MySQL | root |
| DB_PASS | Пароль MySQL | — |
| DB_NAME | Название базы | QuickSlot |
| DB_SSL | SSL-режим | false |
| REDIS_URL | Адрес Redis | redis://localhost:6379 |
| KAFKA_ENABLED | Включить публикацию событий | false |
| KAFKA_BROKERS | Брокеры Kafka | kafka:9092 |
| JWT_SECRET | Секрет для JWT-токенов | — |
| SERVER_PORT | Порт сервера | 8080 |

## Архитектура

```
HTTP → CORS → Logging → RateLimit → Router
  → [Auth / Admin middleware]
  → Handler (validation, JSON)
  → Service (business logic)
  → Repository (SQL)
  → MySQL

AppointmentService → Kafka → notification-service → log/email stub
Organization/EmployeeService → Redis (cache-aside)
main → goroutine: CleanExpiredSlots (ticker 5m)
```

**Сервисы в Docker Compose:** `app`, `db` (MySQL), `redis`, `kafka` (Redpanda), `notification`.

## Структура проекта

```
QuickSlot/
├── cmd/
│   ├── app/                 — основной HTTP API
│   └── notification/        — Kafka consumer (уведомления)
├── database/migrations/     — SQL-миграции
├── internal/
│   ├── handler/             — HTTP handlers (REST)
│   ├── httputil/            — validation, unified errors
│   ├── middleware/          — JWT, RBAC, CORS, rate limit, logging
│   ├── model/
│   ├── repository/          — MySQL (sqlx)
│   ├── service/
│   └── worker/              — фоновая очистка слотов
├── pkg/
│   ├── auth/                — JWT
│   ├── database/mysql|redis
│   ├── events/              — Kafka event schemas
│   └── kafka/               — publisher / consumer
├── docs/                    — Swagger (swag)
├── Dockerfile
├── Dockerfile.notification
├── docker-compose.yml
└── README.md
```

## Swagger

После запуска: [http://localhost:8080/swagger/index.html](http://localhost:8080/swagger/index.html)

```bash
# перегенерация спецификации (нужен swag CLI)
go install github.com/swaggo/swag/cmd/swag@latest
swag init -g cmd/app/main.go -o docs
```

## API Endpoints (REST)

Ошибки возвращаются в едином JSON-формате:

```json
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "validation failed",
    "details": [
      { "field": "email", "message": "must be a valid email address" }
    ]
  }
}
```

Коды: `VALIDATION_ERROR`, `UNAUTHORIZED`, `FORBIDDEN`, `NOT_FOUND`, `CONFLICT`, `INTERNAL_ERROR`.

### Аутентификация

| Метод | Путь | Auth | Описание |
|---|---|---|---|
| POST | `/auth/register` | — | Регистрация |
| POST | `/auth/login` | — | Логин, JWT |
| GET | `/auth/me` | JWT | Проверка токена |

### Организации

| Метод | Путь | Auth | Описание |
|---|---|---|---|
| GET | `/organizations` | — | Список |
| POST | `/organizations` | JWT | Создать |
| GET | `/organizations/{id}` | — | По ID |
| PUT | `/organizations/{id}` | JWT + Admin | Обновить |
| DELETE | `/organizations/{id}` | JWT + Admin | Удалить |

### Сотрудники

| Метод | Путь | Auth | Описание |
|---|---|---|---|
| GET | `/organizations/{orgId}/employees` | — | Список по организации |
| POST | `/organizations/{orgId}/employees` | JWT + Admin | Создать |
| GET | `/employees/{id}` | — | По ID |
| PUT | `/employees/{id}` | JWT + Admin | Обновить |
| DELETE | `/employees/{id}` | JWT + Admin | Удалить |

### Слоты

| Метод | Путь | Auth | Описание |
|---|---|---|---|
| POST | `/employees/{id}/slots` | JWT + Admin | Сгенерировать слоты |
| GET | `/employees/{id}/slots?from=&to=` | — | Доступные слоты |

**Generate slots:**
```json
POST /employees/1/slots
{
  "date": "2026-06-01",
  "start_hour": 9,
  "end_hour": 18,
  "duration": 30
}
```

### Бронирования

| Метод | Путь | Auth | Описание |
|---|---|---|---|
| POST | `/appointments` | JWT | Забронировать |
| DELETE | `/appointments/{id}` | JWT | Отменить |
| GET | `/appointments?from=&to=` | JWT | История |

```json
POST /appointments
{ "slot_id": 1 }
```

### Отзывы

| Метод | Путь | Auth | Описание |
|---|---|---|---|
| GET | `/organizations/{orgId}/reviews` | — | Список |
| POST | `/organizations/{orgId}/reviews` | JWT | Создать |
| DELETE | `/reviews/{id}` | JWT | Удалить свой |

```json
POST /organizations/1/reviews
{ "rating": 5, "comment": "Отличный сервис!" }
```

## Авторизация

Для защищённых эндпоинтов добавьте заголовок:
```
Authorization: Bearer <token>
```

Роли:
- `USER` — обычный пользователь (бронирование, отзывы)
- `ADMIN` — администратор (управление организациями, сотрудниками, слотами)

## Make-команды

| Команда | Описание |
|---|---|
| `make test` | Запуск всех тестов |
| `make test-v` | Тесты с подробным выводом (для демо) |
| `make test-cover` | Тесты + отчёт покрытия кода |
| `make build` | Собрать бинарь в `bin/` |
| `make run` | Запустить приложение локально |
| `make run-notification` | Запустить notification consumer |
| `make build-notification` | Собрать notification binary |
| `make docker-up` | Поднять Docker |
| `make docker-down` | Остановить Docker |
| `make clean` | Удалить артефакты сборки |

## Тесты

```bash
# все тесты одной командой
make test-v

# тесты с покрытием
make test-cover
```

Покрытие: auth service, slot service, review service, JWT-пакет.

## Демонстрация через cURL

Ниже — полный сценарий работы с API через cURL.

### 1. Регистрация и логин

```bash
# Регистрация
curl -s -X POST http://localhost:8080/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"demo@test.com","password":"pass1234"}'

# Логин — запомнить токен
TOKEN=$(curl -s -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"demo@test.com","password":"pass1234"}' | grep -o '"token":"[^"]*"' | cut -d'"' -f4)

echo "Token: $TOKEN"
```

### 2. Организации

```bash
# Создать организацию
curl -s -X POST http://localhost:8080/organizations \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"name":"Clinic Plus"}'

# Список организаций
curl -s http://localhost:8080/organizations
```

### 3. Слоты и бронирование

```bash
# Доступные слоты
curl -s "http://localhost:8080/employees/1/slots"

# Забронировать слот
BOOK_RESP=$(curl -s -X POST http://localhost:8080/appointments \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"slot_id":1}')
echo "$BOOK_RESP"

APPOINTMENT_ID=$(echo "$BOOK_RESP" | grep -o '"id":[0-9]*' | cut -d':' -f2)

# История бронирований
curl -s http://localhost:8080/appointments \
  -H "Authorization: Bearer $TOKEN"

# Отмена
curl -s -X DELETE "http://localhost:8080/appointments/$APPOINTMENT_ID" \
  -H "Authorization: Bearer $TOKEN"
```

### 4. Отзывы

```bash
# Оставить отзыв
REVIEW_RESP=$(curl -s -X POST http://localhost:8080/organizations/1/reviews \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"rating":5,"comment":"Отличный сервис!"}')
echo "$REVIEW_RESP"

REVIEW_ID=$(echo "$REVIEW_RESP" | grep -o '"id":[0-9]*' | cut -d':' -f2)

# Отзывы организации
curl -s "http://localhost:8080/organizations/1/reviews"

# Удалить свой отзыв
curl -s -X DELETE "http://localhost:8080/reviews/$REVIEW_ID" \
  -H "Authorization: Bearer $TOKEN"
```

### 5. Проверка авторизации

```bash
# Без токена — получим 401
curl -s http://localhost:8080/auth/me

# С токеном — получим 200
curl -s http://localhost:8080/auth/me \
  -H "Authorization: Bearer $TOKEN"
```

## Фоновые задачи

- **Очистка просроченных слотов** — background goroutine с `time.Ticker` каждые 5 минут удаляет незабронированные слоты в прошлом. Используются channels для остановки при graceful shutdown.

## Graceful Shutdown

Сервер обрабатывает `SIGINT`/`SIGTERM` сигналы и корректно завершает:
1. Останавливает фоновый worker (через `close(done)`)
2. Завершает текущие HTTP-запросы (через `server.Shutdown`)
3. Таймаут завершения — 10 секунд

