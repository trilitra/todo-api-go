# To-Do API (Go + Postgres)

## Run Postgres
docker compose up -d

## Env
Create `.env`:
DATABASE_URL=postgres://todo:todo@localhost:5432/todo?sslmode=disable

## Migrations
goose -dir migrations postgres "$DATABASE_URL" up

## Run API
go run ./cmd/api

## Endpoints
- GET /tasks
- POST /tasks { "title": "..." }
- PUT /tasks/{id} { "done": true, "title": "..." }
- DELETE /tasks/{id}
