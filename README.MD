# Subscription API

REST-сервис для агрегации данных об онлайн подписках пользователей.

## Стек

- **Go 1.21+**
- **PostgreSQL 15**
- **chi** — HTTP-роутер
- **zap** — структурированные логи
- **swag** — Swagger-документация
- **golang-migrate** — миграции БД
- **Docker Compose** — оркестрация

---

## Запуск

### Через Docker Compose (рекомендуется)

```bash
cp .env.example .env   # при необходимости отредактируйте переменные
docker compose up --build
```

Сервис будет доступен на `http://localhost:8080`.  
Swagger UI: `http://localhost:8080/swagger/index.html`

### Локально

```bash
# Запустите PostgreSQL и заполните .env
go run ./cmd/app
```

---

## Переменные окружения (`.env`)

| Переменная    | По умолчанию    | Описание                  |
|---------------|-----------------|---------------------------|
| `DB_USER`     | `postgres`      | Пользователь БД           |
| `DB_PASSWORD` | `password`      | Пароль БД                 |
| `DB_HOST`     | `localhost`     | Хост БД                   |
| `DB_PORT`     | `5432`          | Порт БД                   |
| `DB_NAME`     | `subscriptions` | Имя базы данных           |
| `DB_SSLMODE`  | `disable`       | SSL режим                 |
| `SERVER_PORT` | `8080`          | Порт HTTP-сервера         |

---

## Модель данных

### Subscription

| Поле           | Тип       | Обязательное | Описание                          |
|----------------|-----------|:------------:|-----------------------------------|
| `id`           | `integer` | —            | ID подписки (генерируется БД)     |
| `user_id`      | `string`  | ✓            | UUID пользователя                 |
| `service_name` | `string`  | ✓            | Название сервиса                  |
| `price`        | `integer` | ✓            | Стоимость в рублях (> 0)         |
| `start_date`   | `string`  | ✓            | Дата начала (ISO 8601)            |
| `end_date`     | `string`  | —            | Дата окончания (ISO 8601)         |

### UpdateSubscriptionRequest (для PUT)

Все поля опциональны — передавайте только то, что нужно изменить.

| Поле           | Тип       | Описание                     |
|----------------|-----------|------------------------------|
| `service_name` | `string`  | Название сервиса             |
| `price`        | `integer` | Стоимость в рублях           |
| `start_date`   | `string`  | Дата начала (ISO 8601)       |
| `end_date`     | `string`  | Дата окончания (ISO 8601)    |

---

## API Endpoints

### POST /subscriptions — Создать подписку

**Тело запроса:**
```json
{
  "user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
  "service_name": "Yandex Plus",
  "price": 400,
  "start_date": "2025-07-01T00:00:00Z"
}
```

**Ответ `201 Created`:**
```json
{
  "id": 1,
  "user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
  "service_name": "Yandex Plus",
  "price": 400,
  "start_date": "2025-07-01T00:00:00Z"
}
```

---

### GET /subscriptions — Список подписок

**Query параметры:**

| Параметр | Тип     | Описание                  |
|----------|---------|---------------------------|
| `limit`  | integer | Кол-во записей (макс 100, по умолчанию 20) |
| `offset` | integer | Смещение (по умолчанию 0) |

**Ответ `200 OK`:**
```json
[
  {
    "id": 1,
    "user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
    "service_name": "Yandex Plus",
    "price": 400,
    "start_date": "2025-07-01T00:00:00Z"
  }
]
```

---

### GET /subscriptions/{id} — Получить подписку по ID

**Ответ `200 OK`:**
```json
{
  "id": 1,
  "user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
  "service_name": "Yandex Plus",
  "price": 400,
  "start_date": "2025-07-01T00:00:00Z"
}
```

**Ответ `404 Not Found`:**
```json
{"error": "subscription not found"}
```

---

### PUT /subscriptions/{id} — Частичное обновление подписки

Передавайте только изменяемые поля.

**Тело запроса:**
```json
{
  "price": 500,
  "service_name": "Yandex Plus Pro"
}
```

**Ответ `200 OK`:** обновлённая подписка.  
**Ответ `404 Not Found`:** если подписка не найдена.

---

### DELETE /subscriptions/{id} — Удалить подписку

**Ответ `200 OK`:**
```json
{"status": "deleted"}
```

**Ответ `404 Not Found`:** если подписка не найдена.

---

### GET /subscriptions/total — Суммарная стоимость за период

Считает суммарную стоимость с учётом количества месяцев, в которые подписка действовала внутри указанного периода.

**Query параметры:**

| Параметр       | Тип    | Обязательное | Описание                                     |
|----------------|--------|:------------:|----------------------------------------------|
| `from`         | string | ✓            | Начало периода в формате `MM-YYYY`           |
| `to`           | string | ✓            | Конец периода в формате `MM-YYYY`            |
| `user_id`      | string | —            | Фильтр по UUID пользователя                  |
| `service_name` | string | —            | Фильтр по названию сервиса                   |

**Пример запроса:**
```
GET /subscriptions/total?from=01-2025&to=12-2025&user_id=60601fee-2bf1-4721-ae6f-7636e79a0cba
```

**Ответ `200 OK`:**
```json
{"total": 4800}
```

> Подписка за 400 руб/мес, действующая весь 2025 год = 400 × 12 = 4800 руб.

---

## Swagger

После запуска сервиса документация доступна по адресу:

```
http://localhost:8080/swagger/index.html
```

---

## Архитектура

```
cmd/app/          — точка входа, сборка зависимостей, graceful shutdown
config/           — загрузка конфигурации из .env
internal/
  handler/        — HTTP-обработчики
  middleware/     — middleware (логирование запросов)
  model/          — модели данных
  repository/     — работа с PostgreSQL
  service/        — бизнес-логика и валидация
migrations/       — SQL миграции
pkg/
  database/       — подключение к PostgreSQL
  loger/          — инициализация zap logger
docs/             — сгенерированная Swagger-документация
```

## Логирование

Все HTTP-запросы логируются middleware с указанием метода, пути, статус-кода и времени обработки. Ошибки бизнес-логики и БД логируются через `zap` в structured JSON формате.