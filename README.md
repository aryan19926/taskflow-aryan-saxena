# TaskFlow

## 1. Overview

**What this is:** A small full-stack task manager (take-home submission).

**What it does:** Users register and sign in, create **projects**, add **tasks** with status, priority, optional assignee and due date, and work from a **list** or **kanban-style board** (drag-and-drop between columns). Projects use an access rule so you see work you own, are assigned on, or created.

**Tech stack**

| Layer | Choices |
|-------|---------|
| Backend | Go 1.22, chi, pgx, golang-migrate, JWT (HS256), bcrypt |
| Database | PostgreSQL 16 |
| Frontend | React 18, TypeScript, Vite, TanStack Query, Tailwind, `@dnd-kit/core` (board) |
| Ops | Docker Compose (Postgres + API + static frontend via Nginx) |

**Features at a glance:** Auth (JWT in `Authorization: Bearer`), project/task CRUD with filters, pagination on list endpoints and in the UI, project stats endpoint, dark/light/system theme (persisted in `localStorage`), optimistic task status updates, backend unit tests and optional Postgres integration tests.

---

## 2. Architecture Decisions

**Why this shape**

- **Monorepo (`/backend`, `/frontend`)** — One clone, one `docker compose`, easy for reviewers.
- **SQL migrations in Git** — Explicit `up`/`down` under `backend/migrations` instead of silent ORM auto-migrate; schema is reviewable and reversible.
- **Access model** — `GET /projects` returns projects where you are **owner**, have a task **assigned to you**, or **created** a task (`creator_id`). That keeps collaboration meaningful without a full membership table.
- **`creator_id` on tasks** — Lets `DELETE /tasks/:id` allow **project owner or task creator**, as required.
- **JWT only (access token)** — Claims carry `user_id` and `email`; secret from `JWT_SECRET`. No refresh-token flow to keep scope small.
- **Seed via SQL + startup** — Idempotent seed user so reviewers can log in immediately.
- **TanStack Query + `localStorage` token** — Cached API data and a simple auth snapshot; optimistic updates for task **status** with rollback on error.
- **CORS** — `CORS_ORIGIN` (default `http://localhost:3000`) so the browser can call the API.

**Tradeoffs and omissions**

- **No refresh tokens** — 24h access token only; acceptable for a demo, not for production session hygiene.
- **No global user directory** — Assignee is a UUID in the API/UI; a searchable user list would be the next step (see section 7).
- **No real-time sync** — Refetch/polling only; no WebSocket/SSE.
- **Assignee display** — Minimal (e.g. truncated UUID) without a profile/names service.

---

## 3. Running Locally

**Prerequisites:** Docker with Compose v2 (nothing else required).

```bash
git clone https://github.com/your-name/taskflow
cd taskflow
cp .env.example .env
docker compose up --build
# App available at http://localhost:3000
# API at http://localhost:8080
```

Replace the clone URL with your repository. First run uses `--build` to build images; later you can use `docker compose up` if you prefer.

Adjust `API_PORT` / `WEB_PORT` in `.env` if ports clash.

---

## 4. Running Migrations

**Migrations run automatically when the API process starts** (`golang-migrate` in `backend/cmd/api/main.go`). You do not need a separate migrate step for normal local runs.

**Manual run** (e.g. debugging against `DATABASE_URL`):

```bash
cd backend
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
migrate -path migrations -database "$DATABASE_URL" up
```

Rollback one step:

```bash
migrate -path migrations -database "$DATABASE_URL" down 1
```

---

## 5. Test Credentials

Seed user (created idempotently on startup) — use this to log in without registering:

| Field | Value |
|-------|--------|
| Email | `test@example.com` |
| Password | `password123` |

---

## 6. API Reference

Base URL: `http://localhost:8080` — all endpoints expect `Content-Type: application/json` where a body is used.

**Auth header (protected routes):** `Authorization: Bearer <token>`

### Auth

**`POST /auth/register`** — `201 Created`

Request:

```json
{
  "name": "Ada Lovelace",
  "email": "ada@example.com",
  "password": "hunter2121"
}
```

Response:

```json
{
  "token": "<jwt>",
  "user": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "name": "Ada Lovelace",
    "email": "ada@example.com",
    "created_at": "2026-01-15T10:00:00.000000000Z"
  }
}
```

**`POST /auth/login`** — `200 OK`

Request:

```json
{
  "email": "test@example.com",
  "password": "password123"
}
```

Response: same shape as register (`token` + `user`).

---

### Projects (Bearer required)

**`GET /projects`** — `200 OK`  
Optional query: `?page=1&limit=12` (enables `page`, `limit`, `total` in the response).

```json
{
  "projects": [
    {
      "id": "...",
      "name": "Sprint board",
      "description": "Q1",
      "owner_id": "...",
      "created_at": "2026-01-15T10:00:00.000000000Z"
    }
  ],
  "page": 1,
  "limit": 12,
  "total": 3
}
```

**`POST /projects`** — `201 Created`

Request:

```json
{
  "name": "New project",
  "description": "Optional"
}
```

Response: single project object (same fields as each element in `projects` above).

**`GET /projects/:id`** — `200 OK`  
Returns the project plus embedded **`tasks`** (full list for that project).

**`PATCH /projects/:id`** — `200 OK` (owner only)  
Body: optional `name`, `description`.

**`DELETE /projects/:id`** — `204 No Content` (owner only)

---

### Tasks (Bearer required)

**`GET /projects/:id/tasks`** — `200 OK`  
Query: `status` (`todo` \| `in_progress` \| `done`), `assignee` (UUID), optional `page`, `limit`.

```json
{
  "tasks": [
    {
      "id": "...",
      "title": "Fix login",
      "description": "optional",
      "status": "todo",
      "priority": "medium",
      "project_id": "...",
      "creator_id": "...",
      "assignee_id": null,
      "due_date": "2026-02-01",
      "created_at": "...",
      "updated_at": "..."
    }
  ],
  "page": 1,
  "limit": 20,
  "total": 5
}
```

**`POST /projects/:id/tasks`** — `201 Created`

Request (only `title` is required; others default on the server if omitted):

```json
{
  "title": "Ship feature",
  "description": "Optional",
  "status": "todo",
  "priority": "high",
  "assignee_id": "550e8400-e29b-41d4-a716-446655440000",
  "due_date": "2026-03-01"
}
```

**`PATCH /tasks/:id`** — `200 OK`  
Partial JSON; send only fields to change. Use `null` for `assignee_id` or `due_date` to clear.

```json
{
  "status": "in_progress",
  "assignee_id": null
}
```

**`DELETE /tasks/:id`** — `204 No Content` — allowed if you are **project owner** or **task creator**.

---

### Bonus / stats

**`GET /projects/:id/stats`** — `200 OK`

```json
{
  "by_status": { "todo": 2, "in_progress": 1, "done": 0 },
  "by_assignee": { "550e8400-e29b-41d4-a716-446655440000": 3 }
}
```

### Errors

- `400` — `{ "error": "validation failed", "fields": { "email": "is required" } }`
- `401` — `{ "error": "unauthorized" }`
- `403` — `{ "error": "forbidden" }`
- `404` — `{ "error": "not found" }`

---

## 7. What You'd Do With More Time

**Honest reflection**

- **Assign tasks to teammates in the product sense:** The API already accepts any valid `assignee_id`, but there is no **user search**, **directory endpoint**, or **picker** — you effectively need another user’s UUID. I would add something like `GET /users?q=` (with pagination and sensible limits) or project-scoped members, plus autocomplete in the task form. That’s the biggest UX gap relative to “assign to others.”
- **Refresh tokens** and rotation for longer-lived sessions.
- **Real-time** updates (WebSocket or SSE) so two people on the same board see changes without refresh.
- **E2E tests** (e.g. Playwright) against Docker Compose; expand integration coverage in CI with a service container for Postgres.
- **Virtualized lists** if task volume grows.

**Shortcuts taken**

- Access token only (no refresh flow).
- Assignee shown with minimal labeling (no org-wide profile service).
- Full Docker Compose verification depends on a working Docker daemon locally; backend `go test` and frontend `npm run build` validate compile/build separately.

---

## Evaluation (optional)

```bash
cd backend && go test ./...
cd ../frontend && npm run build
```

Integration tests (disposable Postgres DB):

```bash
export TEST_DATABASE_URL='postgres://postgres:postgres@localhost:5433/taskflow_test?sslmode=disable'
cd backend && go test ./integration/... -count=1
```

---

## License

MIT (or as required by your employer).
