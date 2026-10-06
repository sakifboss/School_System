# School Management System

A small, beginner-friendly school management system built as a monolithic REST API.

## Current status

Milestone 3 is complete: the API connects to PostgreSQL, applies versioned SQL migrations at startup, and supports JWT authentication.

## Tech stack

- Go
- Chi router
- PostgreSQL and pgx
- JWT authentication and bcrypt password hashing (Milestone 3)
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
$env:JWT_SECRET = "replace-this-with-a-random-secret-at-least-32-characters-long"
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

## Authentication API

Registration, login, and profile routes:

| Method | Endpoint | Access |
| --- | --- | --- |
| POST | `/api/v1/auth/register` | Public |
| POST | `/api/v1/auth/login` | Public |
| GET | `/api/v1/me` | Bearer token |

The first registered account becomes `ADMIN`. Later public registrations become `STUDENT`; the request cannot choose a role. Passwords must be 8–72 bytes. Access tokens use HS256 and expire after 24 hours.

Example registration body:

```json
{
  "name": "School Admin",
  "email": "admin@example.com",
  "password": "change-this-password"
}
```

The register and login success response includes `data.user` and `data.token`. To get the current user, send the token in this header:

```text
Authorization: Bearer <token>
```
