# Stock Predictor Service

Микросервисное приложение для прогнозирования котировок акций Московской биржи (MOEX), объединяющее backend-сервисы на **Go** и ML-сервис на **Python** через **gRPC / Protocol Buffers**.

## Архитектура

![Структура проекта](art/structure.png)

### Сервисы

1. **Client / API Gateway (`client/`, Go + Echo, `:8080`)** — единая точка входа для веб-клиента (`/register`, `/login`, `/activate`, `/forgot-password`, `/reset-password`, `/search`, `/predict`), проверка JWT и gRPC-вызовы к внутренним сервисам.
2. **Auth Service (`auth/`, Go + gRPC, `:42022`)** — регистрация и аутентификация пользователей, выдача JWT, подтверждение аккаунта и сброс пароля по email, хранение пользователей в **PostgreSQL** (`authDB`, `:5432`).
3. **Predictor Service (`predictor/`, Python + gRPC, `:42020`)** — загрузка часовых свечей с API Московской биржи (`iss.moex.com`), 4-слойная нейросеть **LSTM** (`TensorFlow / Keras`) для прогноза на 24 шага вперёд по окну из 60 часов, дообучение под новые тикеры и кэширование прогнозов в **PostgreSQL** (`predictDB`, `:5440`, TTL 4 часа). В репозитории уже лежат предобученные модели для `SBER`, `TCSG` и `YDEX`.
4. **Frontend (`front/`, Nginx, `:3000`)** — статический веб-интерфейс для просмотра графиков и прогнозов.
5. **Protobuf-контракты (`protos/`)** — схемы [`auth.proto`](protos/proto/auth/auth.proto) (`Auth`, `AccountManager`) и [`predict.proto`](protos/proto/predict/predict.proto) (`StonksPredictor`).

## Стек

`Go` · `Echo` · `Python` · `gRPC` · `Protocol Buffers` · `TensorFlow / Keras (LSTM)` · `scikit-learn` · `PostgreSQL` · `Nginx` · `Docker Compose`

## Запуск через Docker Compose

### 1. Клонирование

```bash
git clone https://github.com/MonoBear123/Predictor.git
cd Predictor
```

### 2. Переменные окружения для отправки писем (опционально)

Для работы email-активации и сброса пароля задайте переменные в окружении сервиса `auth` (например, через `.env` или `docker-compose.yml`):

- `SMTP_HOST` (по умолчанию `smtp.mail.ru`)
- `SMTP_PORT` (по умолчанию `587`)
- `SMTP_USER` — логин/адрес отправителя
- `SMTP_PASSWORD` — пароль приложения SMTP
- `APP_BASE_URL` — базовый хост ссылок в письмах (по умолчанию `localhost:3000`)

### 3. Сборка и запуск

```bash
docker compose up -d --build
```

### 4. Порты сервисов

| Сервис | Назначение | Порт |
|---|---|---|
| `frontend` | Веб-интерфейс (Nginx) | `3000` |
| `client` | HTTP API Gateway (Go Echo) | `8080` |
| `predictor` | ML-сервис прогнозирования (Python gRPC) | `42020` |
| `auth` | Сервис аутентификации (Go gRPC) | `42022` |
| `authDB` / `predictDB` | PostgreSQL | `5432` / `5440` |
