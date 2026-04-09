# TaskFlow

## 1. Overview

TaskFlow is a small full-stack task manager: users register and sign in, create **projects**, add **tasks** with status/priority/assignee/due date, and filter work on a project page. This submission is a **Go** REST API on **PostgreSQL**, a **React + TypeScript** SPA (Vite), and **Docker Compose** so reviewers can run everything with a single command.

**Stack**

- **Backend:** Go 1.22, chi router, pgx, golang-migrate, JWT (HS256, 24h), bcrypt (cost 12), slog  
- **Frontend:** React 18, TypeScript, Vite, React Router, TanStack Query — **custom Tailwind UI** (no shadcn/MUI), `@dnd-kit/core` for the optional board view  
- **Infra:** Docker Compose (Postgres 16, API, Nginx static frontend)

---

## 2. Architecture Decisions

- **Monorepo (`/backend`, `/frontend`)** — one clone, one Compose file, aligned with the brief.
- **SQL migrations over ORM auto-migrate** — explicit `up`/`down` files under [`backend/migrations`](backend/migrations); schema is reviewable in Git.
- **Access model for projects** — `GET /projects` returns projects you **own**, or where you have a task **assigned to you**, or where you **created** a task (`owner_id` OR `assignee_id` OR `creator_id` on a task in that project).
- **`creator_id` on tasks** — required so `DELETE /tasks/:id` can allow **project owner or task creator** as specified.
- **JWT in `Authorization: Bearer`** — access token only; claims include `user_id` and `email`; secret from **`JWT_SECRET`**, never from code.
- **Seed data in SQL** — loaded automatically after migrations via [`internal/seed`](backend/internal/seed/seed.go) (idempotent `ON CONFLICT`); no manual `psql` in the happy path.
- **Frontend state** — TanStack Query for server cache, `localStorage` for the token/user snapshot, optimistic updates for **task status** changes with rollback on error.
- **CORS** — `CORS_ORIGIN` (default `http://localhost:3000`) so browser calls to the API succeed from the SPA.
- **HTTP router in one place** — [`internal/app/router.go`](backend/internal/app/router.go) is shared by `cmd/api` and integration tests.

**Tradeoffs / omissions**

- No refresh tokens (access token only, 24h).
- Assignee picker uses UUIDs/short labels unless the assignee is “Me”; there is no global user directory endpoint.
- **Real-time** task sync (WebSocket/SSE) is not implemented — polling/refetch only.

---

## 3. Running Locally

**Prerequisites:** Docker with Compose v2 (and this repo).

```bash
git clone <your-repo-url> taskflow
cd taskflow
cp .env.example .env
docker compose up --build
```

- **Web UI:** [http://localhost:3000](http://localhost:3000)  
- **API:** [http://localhost:8080](http://localhost:8080)  

Adjust ports via `API_PORT` and `WEB_PORT` in `.env` if needed.

**Local dev without Docker (optional)**

- Backend: Postgres running locally, `DATABASE_URL` pointing to it, `JWT_SECRET` set, then from `backend/`: `go run ./cmd/api`
- Frontend: from `frontend/`: `npm install` → `npm run` with `VITE_API_URL=http://localhost:8080`

---

## 4. Running Migrations

Migrations run **automatically when the API process starts** (`golang-migrate` in [`cmd/api/main.go`](backend/cmd/api/main.go)).

To run migrations manually against `DATABASE_URL` (e.g. debugging):

```bash
cd backend
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
migrate -path migrations -database "$DATABASE_URL" up
migrate -path migrations -database "$DATABASE_URL" down 1
```

---

## 5. Test Credentials

Use the seeded account (also created idempotently on startup):

| Field    | Value              |
|----------|--------------------|
| Email    | `test@example.com` |
| Password | `password123`      |

---

## 6. API Reference

Base URL: `http://localhost:8080` (from host) — all JSON, `Content-Type: application/json`.

### Auth

| Method | Path | Body | Notes |
|--------|------|------|--------|
| `POST` | `/auth/register` | `{ "name", "email", "password" }` | `201` → `{ "token", "user" }` |
| `POST` | `/auth/login` | `{ "email", "password" }` | `200` → `{ "token", "user" }` |

`user` shape: `{ "id", "name", "email", "created_at" }`.

### Projects (Bearer required)

| Method | Path | Body | Success |
|--------|------|------|---------|
| `GET` | `/projects` | optional `?page=&limit=` (enables pagination meta) | `200` `{ "projects": [ ... ] }` — if paginating also `page`, `limit`, `total` |
| `POST` | `/projects` | `{ "name", "description?" }` | `201` project |
| `GET` | `/projects/:id` | — | `200` project + `tasks` array |
| `PATCH` | `/projects/:id` | `{ "name?", "description?" }` | `200` project (owner only) |
| `DELETE` | `/projects/:id` | — | `204` (owner only) |

### Tasks (Bearer required)

| Method | Path | Body / query | Success |
|--------|------|--------------|---------|
| `GET` | `/projects/:id/tasks` | `?status=&assignee=` — optional `?page=&limit=` | `200` `{ "tasks": [ ... ] }` (+ `page`, `limit`, `total` when paginating) |
| `POST` | `/projects/:id/tasks` | `{ "title", "description?", "status?", "priority?", "assignee_id?", "due_date?" }` | `201` task |
| `PATCH` | `/tasks/:id` | any of `title`, `description`, `status`, `priority`, `assignee_id` (nullable), `due_date` (nullable) | `200` task |
| `DELETE` | `/tasks/:id` | — | `204` (**owner** or **creator**) |

### Bonus (implemented here)

| Method | Path | Success |
|--------|------|---------|
| `GET` | `/projects/:id/stats` | `200` `{ "by_status": { ... }, "by_assignee": { ... } }` |
| `GET` | `/projects`, `/projects/:id/tasks` | With `?page=` and/or `?limit=` (1–100): includes `page`, `limit`, `total` in JSON |

### Errors

- `400` `{ "error": "validation failed", "fields": { "field": "message" } }`
- `401` `{ "error": "unauthorized" }`
- `403` `{ "error": "forbidden" }`
- `404` `{ "error": "not found" }`

---

## 7. What You’d Do With More Time

- **Refresh tokens** and tighter session rotation; optional **refresh** endpoint.
- **User search** for assignees (directory endpoint with pagination, or org-scoped users).
- **E2E tests** (Playwright) against Compose; expand **integration** coverage (see below) with CI Postgres.
- **Real-time** updates (WebSocket or SSE) for collaborative task boards.
- **Stricter audit fields** (`updated_by`) and soft deletes if the product needs history.
- **Virtualized** project/task lists when rows grow large.

**Implemented as assignment bonuses**

- Pagination on **GET `/projects`** and **GET `/projects/:id/tasks`** when `page`/`limit` query params are sent; projects list UI uses **12 items per page** with prev/next.
- **GET `/projects/:id/stats`** for counts by status and assignee.
- **Integration tests** (auth + project/task flow + pagination) in [`backend/integration`](backend/integration/api_test.go) — require a real Postgres `TEST_DATABASE_URL`.
- **Dark mode** toggle (cycles **Auto / Light / Dark**), persisted in `localStorage` (`taskflow-theme`), with Tailwind `class` dark mode.
- **Board view** with **drag-and-drop** between status columns (`@dnd-kit/core`); **List view** retains the status dropdown + optimistic updates.

**Shortcuts taken**

- Docker image build was validated via `go test` / `npm run build`; run `docker compose up --build` locally to confirm full integration when the Docker daemon is available.
- Assignee display is minimal (UUID truncation) without a profile service.

---

## Evaluation / tests (local)

```bash
cd backend && go test ./...
cd ../frontend && npm run build
```

**Integration tests (optional — needs Postgres):**

```bash
# Example: Postgres on localhost:5433, database `taskflow_test`
export TEST_DATABASE_URL='postgres://postgres:postgres@localhost:5433/taskflow_test?sslmode=disable'
cd backend && go test ./integration/... -count=1
```

Tests migrate the schema automatically; use a **disposable** database.

---

## License

MIT (or as required by your employer) — default for take-home unless stated otherwise.
