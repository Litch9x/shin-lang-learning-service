# shin-lang / learning-service

Service quản lý nội dung học tập: **từ vựng (vocabulary)**, ngữ pháp, kanji, bài tập.

## Stack
- Go 1.22 + Gin + GORM + PostgreSQL 16
- golang-migrate, go-i18n/v2, golang-jwt/v5
- Database riêng (`learning_db`)

## Endpoints

| Method | Path                              | Mô tả                                  |
|--------|-----------------------------------|----------------------------------------|
| GET    | `/healthz`                        | Health check                           |
| GET    | `/api/v1/vocabulary`              | List (filter `learn`, `category`, page)|
| GET    | `/api/v1/vocabulary/:id`          | Get one                                |
| POST   | `/api/v1/vocabulary`              | Create                                 |
| PUT    | `/api/v1/vocabulary/:id`          | Update                                 |
| DELETE | `/api/v1/vocabulary/:id`          | Delete                                 |
| GET    | `/swagger/learning`               | Swagger UI                             |

Tất cả `/api/v1/*` yêu cầu `Authorization: Bearer <JWT>` (do auth-service phát hành).
Nội dung trả về dịch theo `Accept-Language: vi|en|ja|zh`.

## Mô hình dữ liệu

- `vocabularies` — từ vựng đa ngôn ngữ (meaning_vi/en/ja/zh)
- `grammars` — sẵn schema, chưa có endpoint
- `kanjis` — sẵn schema, chưa có endpoint

## Chạy local

```bash
cp .env.example .env
docker compose -f ../docker-compose.yml up -d learning-db
go run ./cmd/server
```

## Tests

```bash
go test ./...
```

## ENV

| Var           | Default        |
|---------------|----------------|
| APP_PORT      | 8082           |
| DB_HOST       | localhost      |
| DB_PORT       | 5432           |
| DB_USER       | learning       |
| DB_PASSWORD   | learningpass   |
| DB_NAME       | learning_db    |
| JWT_SECRET    | (đồng bộ với auth-service) |

## Cấu trúc

```
learning-service/
├── cmd/server/main.go
├── internal/{config,database,handler,middleware,model,router}
├── migrations/        # 000001_init.{up,down}.sql + embed.go
├── i18n/              # vi/en/ja/zh.toml
└── docs/openapi.yaml
```
