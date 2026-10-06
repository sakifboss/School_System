# School Management System

A small, beginner-friendly school management system built as a monolithic REST API.

## Current status

Milestone 1 is in progress: the Go API scaffold and health endpoint are in place. Database and application features will be added in later milestones.

## Tech stack

- Go
- Chi router
- PostgreSQL and pgx (planned)
- Next.js, TypeScript, and Tailwind CSS (planned)

## Run the API

Install Go 1.26 or newer, then run:

```sh
go run ./cmd/server
```

The server listens on port `8080` by default. Set the `PORT` environment variable to use another port.

## Check server health

Send a `GET` request to `http://localhost:8080/health`. A healthy server returns HTTP 200:

```json
{"data":{"status":"ok"}}
```
