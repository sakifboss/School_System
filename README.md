# School Management System

A small, beginner-friendly school management system built as a monolithic REST API.

## Current status

Milestone 2 is complete: the API connects to PostgreSQL and applies versioned SQL migrations at startup. Application features will be added in later milestones.

## Tech stack

- Go
- Chi router
- PostgreSQL and pgx
- Next.js, TypeScript, and Tailwind CSS (planned)

## Run the API

Install Go 1.26 or newer and Docker Desktop. Copy `.env.example` to `.env`, then start PostgreSQL:

```sh
docker compose up -d postgres
```

Set the API environment variables in PowerShell and start the server:

```powershell
$env:DATABASE_URL = "postgres://school:school_dev_password@localhost:5432/school_management?sslmode=disable"
$env:PORT = "8080"
go run ./cmd/server
```

The server listens on port `8080` by default. It checks the database connection and applies any new SQL migrations before listening. The database URL and port are configured with `DATABASE_URL` and `PORT`.

To stop PostgreSQL, run `docker compose down`. Database data stays in the `postgres_data` Docker volume.

## Check server health

Send a `GET` request to `http://localhost:8080/health`. A healthy server returns HTTP 200:

```json
{"data":{"status":"ok"}}
```

## Database migrations

Migration files live in `internal/database/migrations`. Applied filenames are stored in the `schema_migrations` table. Add a new numbered SQL file for future schema changes; do not edit migrations that have already been applied.
