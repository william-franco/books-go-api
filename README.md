# Books Go API

Library REST API with **admin** catalog management, **client** purchases (`price_cents`), ViaCEP address lookup, and separate JWT roles. SQLite, Swagger in development, Docker/Kiri on port **8091**.

See [CHANGELOG.md](CHANGELOG.md) for release history.

## Run Project

```bash
APP_ENV=development JWT_SECRET=dev ADMIN_EMAIL=admin@example.com ADMIN_PASSWORD=admin123456 go run ./cmd/api
```

Default port is `8080`. SQLite file defaults to `./data/books.db` (`DB_PATH`).

For Swagger UI and permissive CORS locally, set `APP_ENV=development`. Without it, the server behaves like production (no `/swagger` routes; `JWT_SECRET` is required).

## API (`/api/v1`)

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| GET | `/health` | — | Liveness |
| POST | `/auth/admin/login` | public | Admin JWT (`role=admin`) |
| POST | `/auth/client/register` | public | Client + CEP (ViaCEP) |
| POST | `/auth/client/login` | public | Client JWT |
| GET | `/address/cep/{cep}` | public | ViaCEP proxy |
| GET | `/books`, `/books/{id}` | public | Catalog with `price_cents` |
| POST/PUT/DELETE | `/books` | admin | CRUD |
| POST | `/purchases` | client | Buy by `book_id` |
| GET | `/clients/me`, `/clients/me/purchases` | client | Profile + history |

**Breaking:** legacy `/auth/register` and `/auth/login` removed. Delete old SQLite files after upgrade.

## Environment

| Variable | Notes |
|----------|--------|
| `PORT` | HTTP port (default `8080`) |
| `APP_ENV` | `development` enables Swagger and permissive CORS |
| `DB_PATH` | SQLite path (default `./data/books.db`) |
| `JWT_SECRET` | Required in production; dev default only when `APP_ENV=development` |
| `ADMIN_EMAIL` / `ADMIN_PASSWORD` | Bootstrap admin account on startup |
| `CORS_ALLOWED_ORIGINS` | Comma-separated when not in development |
| `LOG_FORMAT` | `json` or `text` |

## Unit tests

```bash
go test ./... -race -count=1
# or
make test
```

## Swagger

Swagger **HTTP routes** (`/swagger/*`) are registered only when `APP_ENV=development`. Generated files under `docs/` are versioned for CI.

```bash
go install github.com/swaggo/swag/cmd/swag@latest
make swagger
```

| Resource | URL when `APP_ENV=development` (compose :8091) |
|----------|-----------------------------------------------|
| Swagger UI | http://localhost:8091/swagger/index.html |
| OpenAPI JSON | http://localhost:8091/swagger/doc.json |

## Run with Kiri (Docker)

```bash
kiri compose build
kiri compose up -d
```

Equivalent:

```bash
docker compose build
docker compose up -d
```

Host port **8091** → container `8080`. SQLite data is stored in the `books_sqlite` volume (`DB_PATH=/data/books.db`).

`make docker-build` builds `books-go-api:local`.

## CI (GitHub Actions)

Workflow [`.github/workflows/ci.yml`](.github/workflows/ci.yml): **test**, **swagger drift**, **docker** + smoke (`scripts/e2e-smoke.sh`).

## Smoke test (E2E)

```bash
make smoke
# BASE_URL=http://localhost:8080 make smoke   # when using go run only
```

## Structure

```mermaid
flowchart TB
  subgraph common["internal/common"]
    Router[router.New]
    DB[database.Open]
    MW[middleware]
    Router --> MW
    Router --> DB
  end
  Router --> HealthH[health.handler]
  Router --> AuthH[auth.handler]
  Router --> AddressH[address.handler]
  Router --> BooksH[books.handler]
  Router --> PurchasesH[purchases.handler]
  Router --> ClientsH[clients.handler]
  AuthH --> AuthSvc[auth.service]
  AuthSvc --> AuthRepo[auth.repository]
  BooksH --> BooksSvc[books.service]
  BooksSvc --> BooksRepo[books.repository]
  PurchasesH --> PurchasesSvc[purchases.service]
  PurchasesSvc --> PurchasesRepo[purchases.repository]
  PurchasesSvc --> BooksRepo
  ClientsH --> ClientsSvc[clients.service]
  ClientsSvc --> AuthRepo
  AuthRepo --> SQLite[(SQLite)]
  BooksRepo --> SQLite
  PurchasesRepo --> SQLite
```

## Stack

| Technology | Version |
|------------|---------|
| Go | 1.23 |
| Chi | v5.2.1 |
| go-chi/cors | v1.2.1 |
| golang-jwt/jwt | v5.2.2 |
| modernc.org/sqlite | v1.34.5 |
| Swag | v1.16.4 |
| http-swagger v2 | v2.0.2 |
| Compose host port | 8091 |

## Architecture

Feature-first MVC: HTTP handlers are thin controllers; services hold use cases; repositories execute SQL against SQLite via `internal/common/database`. DTOs and domain models live per feature under `internal/features/*/`. Shared config, middleware, ViaCEP client, HTTP helpers, and router wiring sit in `internal/common/`.

```
internal/
├── common/
│   ├── config/
│   ├── database/
│   ├── httputil/
│   ├── integration/viacep/
│   ├── middleware/
│   └── router/
└── features/
    ├── address/
    │   ├── dto/
    │   └── handler/
    ├── auth/
    │   ├── dto/
    │   ├── handler/
    │   ├── model/
    │   ├── repository/
    │   └── service/
    ├── books/
    │   ├── dto/
    │   ├── handler/
    │   ├── model/
    │   ├── repository/
    │   └── service/
    ├── clients/
    │   ├── dto/
    │   ├── handler/
    │   └── service/
    ├── health/
    │   ├── dto/
    │   └── handler/
    └── purchases/
        ├── dto/
        ├── handler/
        ├── model/
        ├── repository/
        └── service/
```

## Commits

```
git add . && git commit -m ":rocket: Initial commit." && git push
git add . && git commit -m ":building_construction: Added initial project architecture." && git push
git add . && git commit -m ":building_construction: Update project architecture." && git push
git add . && git commit -m ":memo: Updated project documentation." && git push
git add . && git commit -m ":memo: Updated code documentation." && git push
git add . && git commit -m ":white_check_mark: Added feature xyz." && git push
git add . && git commit -m ":wrench: Fixed xyz usage." && git push
git add . && git commit -m ":heavy_minus_sign: Removed xyz." && git push
git add . && git commit -m ":memo: Adjusted project imports." && git push
git add . && git commit -m ":arrow_up: Updated dependencies." && git push
git add . && git commit -m ":arrow_down: Removed dependencies." && git push
git add . && git commit -m ":wastebasket: Removed unused code." && git push
git add . && git commit -m ":test_tube: Added test functionality xyz." && git push
git add . && git commit -m ":construction_worker: Building in progress." && git push
git add . && git commit -m ":construction_worker: Added CI build system." && git push
```

## License

MIT License

Copyright (c) 2026 William Franco

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.