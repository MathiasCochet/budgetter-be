# budgetter-be

Go backend for Budgetter. Postgres, a protobuf-over-HTTP API, and Docker Compose. In production it runs on a NUC behind a Cloudflare Tunnel.

## Requirements

- Go 1.25+
- Docker with Compose
- `buf`, only when you change `.proto` files: `go install github.com/bufbuild/buf/cmd/buf@v1.75.0`

## Run locally

```sh
cp .env.example .env              # then replace both values: openssl rand -hex 32
docker compose up -d --build      # Postgres + API on :8080
```

Check it:

```sh
set -a; . ./.env; set +a
curl -i -H "Authorization: Bearer $API_TOKEN" localhost:8080/health
```

`200` and `Content-Type: application/x-protobuf` means the API and Postgres are up. To read the body as JSON:

```sh
curl -s -H "Authorization: Bearer $API_TOKEN" localhost:8080/health \
  | buf convert proto --type budget.v1.HealthResponse --from -#format=binpb --to -#format=json
```

### Run the API outside Docker

```sh
docker compose up -d db
set -a; . ./.env; set +a
DATABASE_URL="postgres://budgetter:$POSTGRES_PASSWORD@localhost:5432/budgetter?sslmode=disable" go run ./cmd/api
```

Stop with `docker compose down`. Add `-v` to delete the database volume.

## Configuration

| Variable       | Required | Default | Purpose                                 |
|----------------|----------|---------|-----------------------------------------|
| `DATABASE_URL` | yes      |         | Postgres connection string              |
| `API_TOKEN`    | yes      |         | Bearer token required on every request  |
| `API_ADDR`     | no       | `:8080` | Listen address                          |

## API contract

`.proto` files live in `proto/budget/v1/`. Request and response bodies are protobuf with `Content-Type: application/x-protobuf`. Every route needs `Authorization: Bearer <API_TOKEN>`.

| Route         | Response         | Status                                     |
|---------------|------------------|--------------------------------------------|
| `GET /health` | `HealthResponse` | `200` ok, `503` database down, `401` token |

After editing a `.proto` file:

```sh
buf lint
buf generate                                  # writes gen/, which is committed
../budgetter-fe/scripts/sync-proto.sh         # copies the contract to the app
```

## Test

```sh
go test ./...
```

## Layout

```
cmd/api/           entry point, config, graceful shutdown
internal/server/   routes, auth middleware, handlers
proto/budget/v1/   API contract (source of truth)
gen/               generated Go code (do not edit)
```

Never commit `.env`, real balances, holdings, or other personal data. This repo is public.
