# FinOptima — Automated Financial Advisor

Веб-приложение для анализа расходов и получения персонализированных рекомендаций по оптимизации трат. LLM-модель (Claude) агрегирует транзакции за период и предлагает конкретные шаги по сокращению расходов.

**Стек:** Go · Gin · GORM · MySQL · goose · Vue 3 · Pinia · Chart.js · Anthropic Claude API

---

## Получение Anthropic API ключа

1. Зарегистрируйтесь на [console.anthropic.com](https://console.anthropic.com)
2. Перейдите в раздел **API Keys** → **Create Key**
3. Скопируйте ключ вида `sk-ant-api03-...`

> Бесплатный tier включает лимит запросов для разработки. Для генерации рекомендаций используется модель `claude-haiku-4-5` (самая экономичная).

---

## Быстрый старт (Docker)

### Требования

- [Docker](https://docs.docker.com/get-docker/) + Docker Compose v2
- Anthropic API ключ

### 1. Клонировать репозиторий

```bash
git clone https://github.com/gsixo/pris-fin-optima.git
cd pris-fin-optima
```

### 2. Создать `.env` файл

```bash
cp .env.example .env
```

Открыть `.env` и заполнить:

```env
ANTHROPIC_API_KEY=sk-ant-api03-...   # вставить свой ключ
MYSQL_ROOT_PASSWORD=rootpassword      # можно оставить как есть
MYSQL_PASSWORD=finoptima              # пароль пользователя БД
PORT=8080
```

### 3. Запустить

```bash
docker-compose up -d
```

Первый запуск займёт несколько минут (скачивание образов, сборка).

### 4. Открыть в браузере

```
http://localhost
```

---

## Разработка без Docker

### Backend

**Требования:** Go 1.23+, MySQL 8.0

```bash
cd backend
cp ../.env.example ../.env   # или задать переменные вручную

# Установить зависимости
go mod download

# Запустить (миграции применяются автоматически при старте)
DB_DSN="root:password@tcp(localhost:3306)/finoptima?parseTime=true&charset=utf8mb4" \
ANTHROPIC_API_KEY="sk-ant-..." \
go run ./cmd/server
```

Сервер запустится на `http://localhost:8080`.

### Frontend

**Требования:** Node.js 20+

```bash
cd frontend
npm install
npm run dev
```

Фронтенд запустится на `http://localhost:5173` и автоматически проксирует запросы `/api/` на бэкенд.

---

## Структура API

| Метод | URL | Описание |
|-------|-----|----------|
| `POST` | `/api/v1/persons` | Создать пользователя |
| `GET` | `/api/v1/persons/:id/accounts` | Список счетов |
| `POST` | `/api/v1/persons/:id/accounts` | Создать счёт |
| `GET` | `/api/v1/accounts/:id/transactions` | Транзакции с фильтрами |
| `POST` | `/api/v1/accounts/:id/transactions` | Добавить транзакцию |
| `POST` | `/api/v1/accounts/:id/transactions/bulk` | Массовый импорт (JSON) |
| `GET` | `/api/v1/categories` | Список категорий |
| `POST` | `/api/v1/persons/:id/offers/generate` | Сгенерировать рекомендации (LLM) |
| `GET` | `/api/v1/persons/:id/offers` | Список рекомендаций |
| `PUT` | `/api/v1/offers/:id` | Обновить статус рекомендации |
| `GET` | `/api/v1/persons/:id/analytics/summary` | Сводка расходов по категориям |

### Параметры фильтрации транзакций

```
GET /api/v1/accounts/:id/transactions
  ?month=3&year=2026       # фильтр по месяцу
  &category_id=1           # фильтр по категории
  &type=expense            # income / expense
  &sort_by=transaction_date  # amount / store
  &sort_order=desc         # asc
  &page=1&limit=50
```

---

## Формат массового импорта

```json
[
  {
    "transaction_date": "2026-03-01",
    "store": "Магнит",
    "category_id": 1,
    "type": "expense",
    "amount": 1540.50,
    "description": "Продукты"
  },
  {
    "transaction_date": "2026-03-05",
    "store": "Работодатель",
    "category_id": 7,
    "type": "income",
    "amount": 150000.00,
    "description": "Зарплата"
  }
]
```

ID системных категорий: 1 — Еда, 2 — Транспорт, 3 — Развлечения, 4 — Здоровье, 5 — Коммунальные, 6 — Покупки, 7 — Доход, 8 — Прочее.

---

## Миграции (goose)

Миграции применяются автоматически при запуске сервера. Файлы находятся в `backend/internal/database/migrations/`.

Для ручного управления:

```bash
# Установить goose
go install github.com/pressly/goose/v3/cmd/goose@latest

# Применить
goose -dir backend/internal/database/migrations mysql "DSN" up

# Откатить
goose -dir backend/internal/database/migrations mysql "DSN" down
```
