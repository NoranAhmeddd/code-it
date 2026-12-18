# Backend Architecture

## Stack
- **Language / Runtime:** Go `1.27.4` (`backend/go.mod`)
- **HTTP Transport:** Standard library `net/http` (`http.ServeMux` with method/path routing and graceful `http.Server` shutdown)
- **Database:** Microsoft SQL Server / Azure SQL via `database/sql` and `github.com/microsoft/go-mssqldb`
- **Configuration:** Environment variables loaded via `github.com/joho/godotenv` (`.env` / `backend/.env`)

## Layered Package Structure (`backend/`)

```text
backend/
├── cmd/
│   ├── api/main.go             # Application entrypoint, config loading, DB startup, graceful HTTP server
│   └── judge/                  # Docker judge worker entrypoint
└── internal/
    ├── config/
    │   ├── config.go           # Typed ServerConfig and DBConfig loaded from env vars
    │   └── database.go         # SQL Server connection pool setup (OpenDB, OpenDBWithConfig)
    ├── router/
    │   └── router.go           # Central HTTP route registration + middleware composition
    ├── middleware/
    │   └── middleware.go       # Chain, Recover (panic -> 500 JSON), RequestLogger, CORS
    ├── response/
    │   └── response.go         # Standard JSON responses, AppError, and SQL Server error mapping
    ├── handler/
    │   ├── health_handler.go   # GET /api/health (liveness) & GET /api/health/db, /api/ready (DB readiness)
    │   └── problem_handler.go  # HTTP handler for /api/problems
    ├── service/                # Business logic and contest scoring
    ├── repository/
    │   ├── helpers.go          # Shared PingDB, WithTx transaction wrapper, and lookup/formatting helpers
    │   ├── problem_repo.go     # SQL queries for dbo.problems, tags, and examples
    │   ├── user_repo.go        # SQL queries for dbo.users, profiles, friendships, bookmarks, ratings, activity
    │   ├── contest_repo.go     # SQL queries for dbo.contests, contest_problems, participants, standings
    │   ├── submission_repo.go  # SQL queries for dbo.submissions, programming_languages, progress, activity
    │   └── blog_repo.go        # SQL queries for dbo.blogs, blog_tags, blog_comments
    ├── model/                  # Domain structs mapped to database/schema/001_competitive_arena_schema.sql
    └── judge/                  # C++ Docker runtime, worker queue, limits, and cleanup
```

## Request Lifecycle & Error Conventions

1. **Middleware Chain:** `Recover` → `RequestLogger` → `CORS` → `http.ServeMux` route handler.
2. **Database Access:** Handlers pass `r.Context()` with a request timeout to repositories. Multi-step writes use `repository.WithTx` for atomic commit/rollback.
3. **Consistent Responses:**
   - Success payloads are written with `response.JSON(w, status, payload)` (`Content-Type: application/json`).
   - Errors use `{"error": {"code": "...", "message": "..."}}` via `response.Error` or `response.FromError`, which maps:
     - `sql.ErrNoRows` → `404 not_found`
     - SQL Server `2627` / `2601` (unique constraint/index violation) → `409 conflict`
     - SQL Server `547` (FK or `CHECK` constraint violation) → `400 constraint_violation`
     - `context.DeadlineExceeded` → `504 timeout`
     - Unhandled errors / recovered panics → `500 internal_error`

## Environment Variables
See `backend/.env.example`:
- Server: `APP_ENV`, `PORT`, `CORS_ORIGIN`
- SQL Server: `DB_SERVER`, `DB_PORT`, `DB_NAME`, `DB_USER`, `DB_PASSWORD`, `DB_ENCRYPT`, `DB_TRUST_SERVER_CERTIFICATE`
- Pool tuning (optional): `DB_MAX_OPEN_CONNS`, `DB_MAX_IDLE_CONNS`
- Judge callback: `JUDGE_CALLBACK_TOKEN` (same private value in API and worker)
- Worker callback URL: `JUDGE_API_BASE_URL` (optional; enables API callback and live standings)

## C++ Judge

The worker supports only C++17 and builds `codearena-judge-cpp:1.0.0` from
`backend/docker/judge/cpp/Dockerfile`. The frontend posts to
`POST /api/submissions`; the worker claims queued jobs from SQL Server and loads
all corresponding `dbo.test_cases` rows. The judge rejects new submissions for
problems without test cases and compares one exact expected output per case.

Run the API and worker as separate processes from `backend/` after setting
database variables in `backend/.env`. Build the image with
`.\docker\judge\build.ps1`, run the API with `go run ./cmd/api`, and start the
worker with `go run ./cmd/judge`. The worker needs access to both SQL Server and
the Docker daemon. See the repository README for full local setup steps.

Untrusted source is written into a per-submission temporary workspace and run
in containers with no network, a read-only root filesystem, a non-root UID,
and bounded CPU, memory, process count, output, file size, and execution time.
Containers and workspaces are cleaned up after each run. Judge result callbacks
require `Authorization: Bearer <JUDGE_CALLBACK_TOKEN>` with a secret of at
least 32 characters; when that secret is unset or too short, callback requests
are disabled.

The current frontend identity is mock data and the API does not yet authenticate
users. Do not treat usernames supplied by the frontend as verified ownership;
add real authentication and authorization before deploying user-specific
submission/source-code access publicly.

## Health Checks
- `GET /api/health`: Process liveness (`200 {"status":"ok","service":"code-it-api"}`).
- `GET /api/health/db` and `GET /api/ready`: Executes `repository.PingDB` (`PingContext` + `SELECT 1`), returning `200 {"status":"ok","database":"connected"}` or `503 {"error":{"code":"database_unavailable",...}}`.
