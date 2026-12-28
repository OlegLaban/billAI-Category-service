# billAI-Category-service

Сервис категорий расходов пользователя.

## Роль в платформе

- Слушает Pub/Sub **`user-created`** и при регистрации создаёт набор дефолтных категорий.
- Читает очередь **`billai:category`** (action `categories`).
- Отдаёт список категорий для сборки промпта в пайплайне `POST /process`.

```text
user-service --PUBLISH user-created--> category-service --> INSERT default categories
gateway --RPUSH billai:category--> category-service --SET--> billai:result:<id>
```

Обзор: [billAI-gateway/README.md](../billAI-gateway/README.md).  
Зависит от: [billAI-queue](../billAI-queue), события из [billAI-user-service](../billAI-user-service).

## Требования

- Docker, Docker Compose, Go 1.26+
- `shared-broker-net` + Redis из `billAI-queue`
- user-service должен быть доступен для сценария «новый пользователь → категории»

## Запуск

```bash
cd ../billAI-gateway && make create-network
cd ../billAI-queue && docker compose up -d

cd ../billAI-Category-service
cp .env.example .env
# рекомендуется HTTP_PORT=8082 (чтобы не пересечься с другими сервисами)
make up
```

HTTP по умолчанию в `.env.example`: `8081` (в compose можно задать `8082`).  
Postgres (хост): `localhost:5433` → `categorydb`.

## Конфигурация

```env
POSTGRES_DSN=postgres://postgres:postgres@categorydb:5432/categorydb?sslmode=disable
HTTP_PORT=8082
REDIS_DSN=redis-broker:6379
```

Креды БД: `postgres` / `postgres`, БД `categorydb`.

## Очередь

| action | поля | результат |
|---|---|---|
| `categories` | `user_id` | `{"categories":[{"id","user_id","name"}]}` |

## HTTP (отладка)

```bash
curl http://localhost:8082/load \
  -H "X-UserID:<uuid>"
```

Если пользователя ещё нет в таблице категорий (не пришло `user-created`) — вернётся ошибка «User not found».

## Команды

```bash
make up
make down
make build
```
