# TaskFlow

Hi — this is my take-home: a small task manager where people can sign up, create projects, and track tasks (status, priority, assignee, due date). Backend is **Go + PostgreSQL**, frontend is **React + TypeScript (Vite)**, and everything spins up with **Docker Compose** so you don’t have to chase local Postgres by hand.

---

## What’s implemented

- **Accounts:** Register and login; JWT in `Authorization: Bearer` (24h access token).
- **Projects:** Create, read, update, delete; you see a project if you **own** it, have a task **assigned to you**, or **created** a task there.
- **Tasks:** Full CRUD on a project; filter by status / assignee; **delete** allowed for the **project owner** or the **task creator** (tracked via `creator_id`).
- **API extras:** Pagination on `GET /projects` and `GET /projects/:id/tasks` when you pass `page` / `limit`; **`GET /projects/:id/stats`** for counts by status and assignee.
- **Database:** SQL migrations with up/down, seed user on startup, bcrypt for passwords.
- **Frontend:** Auth flow, project list (paginated in the UI), project detail with **list view** and **board view** (drag-and-drop between status columns), optimistic status updates, error handling.
- **Dark mode:** Auto / light / dark, stored in `localStorage` so it survives refresh.
- **Tests:** `go test ./...` for the backend; optional **integration** tests against a real Postgres (`TEST_DATABASE_URL` — see below).

**Stack (short):** Go (chi, pgx, golang-migrate), Postgres 16, React 18, TanStack Query, Tailwind, `@dnd-kit` for the board.

---

## What I’d add next (first on the list)

- **Assign tasks to other people from the UI.** The API already accepts any valid user UUID as `assignee_id`; what’s missing is a **nice picker**: e.g. a **`GET /users`** (or project-scoped members) plus search/autocomplete so you don’t have to paste IDs. That’s the main UX gap I’d close with more time.
- Refresh tokens, real-time sync (WebSocket/SSE), E2E tests — same ideas as in a typical production roadmap.

---

## Run it

**You need:** Docker with Compose.

```bash
git clone <your-repo-url> taskflow
cd taskflow
cp .env.example .env
docker compose up --build
```

- **App:** [http://localhost:3000](http://localhost:3000)  
- **API:** [http://localhost:8080](http://localhost:8080)  

Ports can be changed with `API_PORT` and `WEB_PORT` in `.env`.

**Without Docker (optional):** Run Postgres locally, set `DATABASE_URL` and `JWT_SECRET`, then `go run ./cmd/api` from `backend/`. For the frontend: `npm install` in `frontend/` and point `VITE_API_URL` at your API.

---

## Migrations

They run **when the API starts**. To run them manually (e.g. debugging):

```bash
cd backend
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
migrate -path migrations -database "$DATABASE_URL" up
```

---

## Test login (seeded)

| | |
|--|--|
| Email | `test@example.com` |
| Password | `password123` |

---

## API (quick reference)

Base: `http://localhost:8080` — JSON everywhere.

**Auth**

| Method | Path | Notes |
|--------|------|--------|
| `POST` | `/auth/register` | Body: `name`, `email`, `password` → `token` + `user` |
| `POST` | `/auth/login` | Body: `email`, `password` → `token` + `user` |

**Projects** (Bearer required)

| Method | Path | Notes |
|--------|------|--------|
| `GET` | `/projects` | Optional `?page=&limit=` for pagination meta |
| `POST` | `/projects` | `name`, optional `description` |
| `GET` | `/projects/:id` | Project + `tasks` |
| `PATCH` | `/projects/:id` | Owner only |
| `DELETE` | `/projects/:id` | Owner only |

**Tasks** (Bearer required)

| Method | Path | Notes |
|--------|------|--------|
| `GET` | `/projects/:id/tasks` | Query: `status`, `assignee`; optional `page`, `limit` |
| `POST` | `/projects/:id/tasks` | `title`, optional `description`, `status`, `priority`, `assignee_id`, `due_date` |
| `PATCH` | `/tasks/:id` | Partial updates; `assignee_id` / `due_date` can be null |
| `DELETE` | `/tasks/:id` | Owner or creator |

**Bonus endpoints**

| Method | Path | Notes |
|--------|------|--------|
| `GET` | `/projects/:id/stats` | Counts by status and assignee |

**Errors:** `400` (validation + `fields`), `401`, `403`, `404` — JSON body `{ "error": "..." }`.

---

## Tests

```bash
cd backend && go test ./...
cd ../frontend && npm run build
```

**Integration tests** (needs a disposable Postgres DB):

```bash
export TEST_DATABASE_URL='postgres://postgres:postgres@localhost:5433/taskflow_test?sslmode=disable'
cd backend && go test ./integration/... -count=1
```

---
