# Code It

A competitive programming and learning platform with a Go API, SQL Server
storage, and a Docker-isolated C++17 judge.

## Requirements

- Go 1.27.4 or newer compatible with `backend/go.mod`
- Docker Desktop on Windows with the Linux container engine running (WSL 2 backend recommended)
- SQL Server 2016+ or Azure SQL
- Node.js and npm to run the frontend

The judge image installs the C++ compiler inside Docker; you do not need to
install `g++` on the host. Python and Java are not enabled in the judge.

## Database setup

Create a SQL Server database, then run these scripts in order from SQL Server
Management Studio or `sqlcmd`:

1. `database/schema/001_competitive_arena_schema.sql`
2. `database/schema/002_seed_data.sql`

Add test cases for each problem to `dbo.test_cases`. A problem with no test
cases cannot be submitted. Keep private cases in that table with `is_hidden = 1`;
the problem API only serves examples, while the judge worker loads all test
cases directly from SQL Server. Each row has one `expected_output`; use a
different row for each input/output pair and a unique increasing
`display_order` per problem. For example:

```sql
INSERT INTO dbo.test_cases
    (problem_id, input_data, expected_output, is_sample, is_hidden, points, display_order)
SELECT problem_id, N'2 3', N'5', 0, 1, 1, 1
FROM dbo.problems
WHERE problem_code = N'DEMO001';
```

Create `backend/.env` (do not commit it) with your database settings:

```dotenv
APP_ENV=development
PORT=8080
CORS_ORIGIN=http://localhost:5173
DB_SERVER=localhost
DB_PORT=1433
DB_NAME=code_it
DB_USER=sa
DB_PASSWORD=replace-with-your-local-password
DB_ENCRYPT=false
DB_TRUST_SERVER_CERTIFICATE=true
JUDGE_CALLBACK_TOKEN=replace-with-a-random-secret
JUDGE_API_BASE_URL=http://localhost:8080
```

Use the same randomly generated `JUDGE_CALLBACK_TOKEN` (at least 32 characters)
for the API and worker. Keep it private; it protects the endpoint used to
report judged verdicts. For example, generate a token in PowerShell:

```powershell
$bytes = New-Object byte[] 32
$rng = [Security.Cryptography.RandomNumberGenerator]::Create()
$rng.GetBytes($bytes)
[Convert]::ToBase64String($bytes)
$rng.Dispose()
```

Copy the printed value into `backend/.env`. Use the appropriate secure SQL
connection settings instead of the local development values for a remote
database.

## Build and run the judge

In PowerShell, from the repository root:

```powershell
cd backend
go mod download
.\docker\judge\build.ps1
```

The build downloads the pinned Debian base image and builds
`codearena-judge-cpp:1.0.0`. It may take several minutes on first run. Confirm
that Docker Desktop is running and that Linux containers are enabled.

Open three terminals, all with the current directory set to `backend`:

```powershell
go run ./cmd/api
```

```powershell
go run ./cmd/judge
```

```powershell
cd ..\frontend
npm install
npm run dev
```

Open the frontend URL printed by Vite (normally `http://localhost:5173`). The
judge worker polls queued submissions from SQL Server, compiles C++17, and
compares output against every stored test case. It reports `AC`, `WA`, `TLE`,
`MLE`, `RE`, or `CE`; time and memory limits come from each problem and are
bounded by the worker's safety policy. Output comparison is exact after
normalizing line endings and trimming trailing whitespace; alternate correct
outputs are not supported.

Submission Containers have no network, run as an unprivileged user, have a
read-only root filesystem, and receive CPU, memory, process-count, file-size,
and wall-time limits. They are removed after execution. The frontend receives
no Docker socket or container-control endpoint. The app currently uses mock
users and has no authentication; usernames submitted by the frontend are not
proof of ownership, so add real authentication and authorization before
publicly exposing user-specific submission/source-code access.

## Run only the frontend

```powershell
cd frontend
npm install
npm run dev
```

The Vite development server proxies `/api` requests to `http://localhost:8080`.
