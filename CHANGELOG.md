# Changelog

All notable changes to this project are documented in this file.

## 2026-11-27

- Commit: Added admin/client roles, ViaCEP, catalog CRUD and client history.
  - Breaking: separate admin/client auth; books have price_cents and purchases; ViaCEP on register and GET /address/cep/{cep}; admin seed via ADMIN_EMAIL/PASSWORD.

- Commit: Added Books Go API with SQLite, JWT and library endpoints.
  - Chi REST API with user registration/login (bcrypt + JWT), public book catalog reads, authenticated book creation; SQLite via modernc.org/sqlite; Swagger in development; CORS; Docker/Kiri on port 8091; GitHub Actions CI (test, swagger drift, docker smoke); unit and handler tests; English README.

- Commit: Update project architecture.
  - Refined the project structure and responsibilities to improve maintainability and extensibility.

## 2023-11-18

- Commit: update dev dependencies.
  - Refreshed dependency versions and related build configuration to keep the project current.

## 2023-08-10

- Commit: fix swagger.
  - Applied the change described by this commit and integrated it into the project history.

## 2023-08-03

- Commit: Initial commit.
  - Added NestJS application scaffold (auth, todo modules, tests, and tooling).

- Commit: Initial commit.
  - Added MIT LICENSE.