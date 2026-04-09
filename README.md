# TaskFlow

## 1. Overview

TaskFlow is a small full-stack task manager: users register and sign in, create **projects**, add **tasks** with status/priority/assignee/due date, and filter work on a project page. This submission is a **Go** REST API on **PostgreSQL**, a **React + TypeScript** SPA (Vite), and **Docker Compose** so reviewers can run everything with a single command.

**Stack**

- **Backend:** Go 1.22, chi router, pgx, golang-migrate, JWT (HS256, 24h), bcrypt (cost 12), slog  
- **Frontend:** React 18, TypeScript, Vite, React Router, TanStack Query, Tailwind CSS  
- **Infra:** Docker Compose (Postgres 16, API, Nginx static frontend)

---

## 2. Architecture Decisions

- **Monorepo (`/backend`, `/frontend`)** — one clone, one Compose file, aligned with the brief.
- **SQL migrations over ORM auto-migrate** — explicit `up`/`down` files under [`backend/migrations`](backend/migrations); schema is reviewable in Git.
- **Access model for projects** — `GET /projects` returns projects you **own** or where you have at least one **assigned** task (query uses `owner_id` OR `tasks.assignee_id`).
- **`creator_id` on tasks** — required so `DELETE /tasks/:id` can allow **project owner or task creator** as specified.
- **JWT in `Authorization: Bearer`** — access token only; claims include `user_id` and `email`; secret from **`JWT_SECRET`**, never from code.
- **Seed data in SQL** — loaded automatically after migrations via [`internal/seed`](backend/internal/seed/seed.go) (idempotent `ON CONFLICT`); no manual `psql` in the happy path.
- **Frontend state** — TanStack Query for server cache, `localStorage` for the token/user snapshot, optimistic updates for **task status** changes with rollback on error.
- **CORS** — `CORS_ORIGIN` (default `http://localhost:3000`) so browser calls to the API succeed from the SPA.

**Tradeoffs / omissions**

- No refresh tokens (access token only, 24h).
- Assignee picker uses UUIDs/short labels unless the assignee is “Me”; there is no global user directory endpoint.
- Real-time updates (WebSocket/SSE) and drag-and-drop are out of scope for the core submission (listed under “more time” below).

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
| `GET` | `/projects` | — | `200` `{ "projects": [ ... ] }` |
| `POST` | `/projects` | `{ "name", "description?" }` | `201` project |
| `GET` | `/projects/:id` | — | `200` project + `tasks` array |
| `PATCH` | `/projects/:id` | `{ "name?", "description?" }` | `200` project (owner only) |
| `DELETE` | `/projects/:id` | — | `204` (owner only) |

### Tasks (Bearer required)

| Method | Path | Body / query | Success |
|--------|------|--------------|---------|
| `GET` | `/projects/:id/tasks` | `?status=todo|in_progress|done&assignee=<uuid>` | `200` `{ "tasks": [ ... ] }` |
| `POST` | `/projects/:id/tasks` | `{ "title", "description?", "status?", "priority?", "assignee_id?", "due_date?" }` | `201` task |
| `PATCH` | `/tasks/:id` | any of `title`, `description`, `status`, `priority`, `assignee_id` (nullable), `due_date` (nullable) | `200` task |
| `DELETE` | `/tasks/:id` | — | `204` (**owner** or **creator**) |

### Bonus

| Method | Path | Success |
|--------|------|---------|
| `GET` | `/projects/:id/stats` | `200` `{ "by_status": { ... }, "by_assignee": { ... } }` |

### Errors

- `400` `{ "error": "validation failed", "fields": { "field": "message" } }`
- `401` `{ "error": "unauthorized" }`
- `403` `{ "error": "forbidden" }`
- `404` `{ "error": "not found" }`

---

## 7. What You’d Do With More Time

- **Refresh tokens** and tighter session rotation; optional **refresh** endpoint.
- **User search** for assignees (directory endpoint with pagination, or org-scoped users).
- **E2E tests** (Playwright) against Compose, plus more **Go integration tests** hitting a real Postgres.
- **Pagination** (`page` / `limit`) on list endpoints and virtualized lists in the UI.
- **Drag-and-drop** columns and/or **dark mode** toggle persisted in `localStorage` (CSS already respects `prefers-color-scheme`).
- **Stricter audit fields** (`updated_by`) and soft deletes if the product needs history.

**Shortcuts taken**

- Docker image build was validated via `go test` / `npm run build`; run `docker compose up --build` locally to confirm full integration when the Docker daemon is available.
- Assignee display is minimal (UUID truncation) without a profile service.

---

## Evaluation / tests (local)

```bash
cd backend && go test ./...
cd ../frontend && npm run build
```

---

## License

MIT (or as required by your employer) — default for take-home unless stated otherwise.
