# School Management System

A small, beginner-friendly school management system built as a monolithic REST API.

## Current status

The backend and core Admin, Teacher, and Student frontend workflows are implemented, including authentication, school records, attendance (PRESENT/ABSENT/LATE/LEAVE), exams, results, fees with due dates and overdue filtering, notices, and dashboards. List endpoints return a `total` count and support `?search=`; deleting a student or teacher archives the record instead of destroying its attendance, results, and fees. CI (GitHub Actions) runs Go vet/tests and web lint/typecheck/build, and the whole stack can run with Docker Compose. The next step is manual workflow testing with your school accounts and data.

## Tech stack

- Go
- Chi router
- PostgreSQL and pgx
- JWT authentication and bcrypt password hashing (Milestone 3)
- Next.js, TypeScript, and Tailwind CSS

## Web app

The Next.js frontend includes Admin login/dashboard and management pages for students, teachers, classes, subjects, exams, results, fees, and notices. Students can sign up and view their profile, attendance, results, fees, and notices. Teachers can view assigned-class rosters, today's attendance summary, recent exams, enter marks, review results, and read notices. Install Node.js (version 20.9 or newer), then from PowerShell run:

```powershell
cd web
Copy-Item .env.local.example .env.local
npm install
npm run dev
```

Keep the Go API running on port `8080`, then open `http://localhost:3000`. The Next.js development server proxies `/api/v1` requests to the backend. Sign in with the Admin account created earlier.

## Run everything with Docker

With Docker Desktop running, set a JWT secret and start all three services (PostgreSQL, API, web):

```sh
# PowerShell: $env:JWT_SECRET = "a-random-secret-at-least-32-characters-long"
# bash:       export JWT_SECRET="a-random-secret-at-least-32-characters-long"
docker compose up --build
```

Then open `http://localhost:3000` (web), `http://localhost:8080/health` (API health), and stop with `docker compose down`. The first account you register becomes `ADMIN`. See [Demo seed data](#demo-seed-data) for sample logins.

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

Send a `GET` request to `http://localhost:8080/health`. The endpoint pings the database: a healthy server returns HTTP 200, and an unreachable database returns HTTP 503:

```json
{"data":{"status":"ok"}}
```

## Demo seed data

After the API has run its migrations once against a fresh database, load sample data (one admin, teacher, and student login, classes, subjects, an exam/result, attendance, fees — including an overdue one — and a notice):

```sh
psql "$DATABASE_URL" -f scripts/seed.sql
```

Demo logins (development only, change immediately): `admin@school.local` / `Admin@12345`, `teacher@school.local` / `Teacher@12345`, `student@school.local` / `Student@12345`. The script is safe to re-run.

## Database migrations

Migration files live in `internal/database/migrations`. Applied filenames are stored in the `schema_migrations` table. Add a new numbered SQL file for future schema changes; do not edit migrations that have already been applied.

## Authentication API

Registration, login, and profile routes:

| Method | Endpoint | Access |
| --- | --- | --- |
| POST | `/api/v1/auth/register` | Public |
| POST | `/api/v1/auth/login` | Public |
| GET | `/api/v1/me` | Bearer token |
| POST | `/api/v1/students` | ADMIN |
| GET | `/api/v1/students?page=1&limit=20` | ADMIN, TEACHER assigned students |
| GET | `/api/v1/students/{id}` | ADMIN, TEACHER assigned student |
| GET | `/api/v1/student-accounts` | ADMIN |
| PUT | `/api/v1/students/{id}` | ADMIN |
| PUT | `/api/v1/students/{id}/account` | ADMIN |
| DELETE | `/api/v1/students/{id}` | ADMIN |
| POST | `/api/v1/teachers` | ADMIN |
| GET | `/api/v1/teacher-accounts` | ADMIN |
| GET | `/api/v1/teachers?page=1&limit=20` | ADMIN |
| GET | `/api/v1/teachers/{id}` | ADMIN |
| PUT | `/api/v1/teachers/{id}/account` | ADMIN |
| PUT | `/api/v1/teachers/{id}` | ADMIN |
| DELETE | `/api/v1/teachers/{id}` | ADMIN |
| POST | `/api/v1/classes` | ADMIN |
| GET | `/api/v1/classes?page=1&limit=20` | ADMIN, TEACHER, STUDENT |
| GET | `/api/v1/classes/{id}` | ADMIN, TEACHER, STUDENT |
| PUT | `/api/v1/classes/{id}/teacher` | ADMIN |
| DELETE | `/api/v1/classes/{id}/teacher` | ADMIN |
| PUT | `/api/v1/classes/{id}` | ADMIN |
| DELETE | `/api/v1/classes/{id}` | ADMIN |
| POST | `/api/v1/subjects` | ADMIN |
| GET | `/api/v1/subjects?page=1&limit=20` | ADMIN, TEACHER, STUDENT |
| GET | `/api/v1/subjects/{id}` | ADMIN, TEACHER, STUDENT |
| PUT | `/api/v1/subjects/{id}` | ADMIN |
| DELETE | `/api/v1/subjects/{id}` | ADMIN |
| POST | `/api/v1/attendance` | ADMIN, TEACHER assigned students |
| GET | `/api/v1/attendance/student/{studentId}` | ADMIN, TEACHER assigned student, that STUDENT |
| GET | `/api/v1/attendance/class/{classId}?date=YYYY-MM-DD` | ADMIN, TEACHER assigned class |
| POST | `/api/v1/exams` | ADMIN, TEACHER assigned class |
| GET | `/api/v1/exams?page=1&limit=20` | ADMIN, TEACHER, STUDENT |
| GET | `/api/v1/exams/{id}` | ADMIN, TEACHER, STUDENT |
| POST | `/api/v1/results` | ADMIN, TEACHER assigned class |
| PUT | `/api/v1/results/{id}` | ADMIN, TEACHER assigned class |
| GET | `/api/v1/results/student/{studentId}` | ADMIN, TEACHER assigned student, that STUDENT |
| GET | `/api/v1/results/exam/{examId}` | ADMIN, TEACHER assigned class |
| POST | `/api/v1/fees` | ADMIN |
| GET | `/api/v1/fees?page=1&limit=20&status=UNPAID` | ADMIN |
| GET | `/api/v1/fees/{id}` | ADMIN |
| PUT | `/api/v1/fees/{id}` | ADMIN |
| GET | `/api/v1/student/fees?page=1&limit=20` | linked STUDENT, own fees only |
| POST | `/api/v1/notices` | ADMIN |
| GET | `/api/v1/notices?page=1&limit=20` | ADMIN, TEACHER, STUDENT |
| GET | `/api/v1/notices/{id}` | ADMIN, TEACHER, STUDENT |
| GET | `/api/v1/dashboard/admin` | ADMIN |
| GET | `/api/v1/dashboard/student` | linked STUDENT |
| GET | `/api/v1/dashboard/teacher` | linked TEACHER |
| GET | `/api/v1/teacher/classes` | TEACHER |
| GET | `/api/v1/teacher/classes/{classId}/students` | TEACHER assigned to that class |

The first registered account becomes `ADMIN`. Later public registrations become `STUDENT`; the request cannot choose a role. Passwords must be 8–72 bytes. Access tokens use HS256 and expire after 24 hours. Register and login are rate-limited to 10 requests per minute per IP, and browser origins allowed by CORS are configured with `CORS_ALLOWED_ORIGINS` (comma-separated, default `http://localhost:3000`). The school timezone for "today" (fee payment dates, overdue checks, teacher dashboard) is configured with `SCHOOL_TIMEZONE` (default `Asia/Dhaka`).

List endpoints accept `page` and `limit` (default 1/20, maximum limit 100) and return `data.total` alongside the page of records. Most lists also accept `?search=<term>` matching names, IDs, emails, subjects, or descriptions (for example `GET /api/v1/students?search=samira`).

Students can create an account from `/register` after the school Admin account exists. The Admin must create the student's school record, then link the registered login from the Students page. The login email must match the school record email, and the Admin should confirm the student's identity before linking. Until linked, the student dashboard shows a pending message. A linked student can view only their own dashboard, attendance, and results.

To create a Teacher login, first add the teacher record. The teacher registers from `/register` using the email on that record. The Admin then opens Teachers and links the matching account; this changes the account role to TEACHER. The teacher must sign out and sign in again to receive a Teacher token. The Admin assigns a teacher to each class from the Classes page. Teachers can view rosters, manage attendance, create exams, and enter or update marks only for classes assigned to them. Subjects must be created by the Admin before marks can be entered; grades are calculated automatically from marks out of 100.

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

Student routes require the bearer token. To create a student, use `POST /api/v1/students` with:

```json
{
  "student_id": "STU-001",
  "name": "Samira Rahman",
  "email": "samira@example.com",
  "phone": "01700000000",
  "date_of_birth": "2012-05-10",
  "gender": "Female",
  "address": "Dhaka",
  "class_id": null
}
```

`date_of_birth` and `class_id` are optional. `PUT` accepts the same fields as `POST` and replaces the student values. `DELETE /api/v1/students/{id}` archives the student (`deleted_at` is set): the record disappears from lists, dashboards, and teacher assignments, but attendance, results, and fees are preserved. The same applies to `DELETE /api/v1/teachers/{id}`. Archived rows can be restored by setting `deleted_at` back to `NULL` in the database.

To create a teacher, use `POST /api/v1/teachers` with an ADMIN bearer token and:

```json
{
  "teacher_id": "TCH-001",
  "name": "Rahim Uddin",
  "email": "rahim@example.com",
  "phone": "01800000000",
  "subject": "Mathematics"
}
```

Teacher login accounts can be linked by an Admin after the teacher has registered. Linking checks that the account email matches the teacher record and converts the account role to TEACHER.

To create a class, use `POST /api/v1/classes` with an ADMIN bearer token:

```json
{
  "name": "Class 6",
  "section": "A"
}
```

To create a subject, use `POST /api/v1/subjects` with an ADMIN bearer token:

```json
{
  "name": "Mathematics"
}
```

Both list routes default to 20 records per page and accept a `limit` up to 100. A class cannot be deleted while an exam uses it, and a subject cannot be deleted while a result uses it.

To mark attendance, use `POST /api/v1/attendance` with an ADMIN or TEACHER bearer token:

```json
{
  "student_id": 1,
  "date": "2026-10-06",
  "status": "PRESENT"
}
```

Status must be `PRESENT`, `ABSENT`, `LATE`, or `LEAVE`. A student can only view attendance for their own linked student profile. Class attendance queries require a date and list the records for that class on that date. Both attendance lists accept an optional `?status=` filter. Duplicate attendance for a student on the same date returns HTTP 409. On the student dashboard, `LATE` counts as attended and `LEAVE` is excluded from the attendance percentage denominator.

To create an exam, use `POST /api/v1/exams` with an ADMIN or TEACHER bearer token:

```json
{
  "name": "Mid Term",
  "class_id": 1,
  "exam_date": "2026-10-20"
}
```

To enter a result, use `POST /api/v1/results` with an ADMIN or TEACHER bearer token:

```json
{
  "student_id": 1,
  "exam_id": 1,
  "subject_id": 1,
  "marks": 85
}
```

The student must belong to the exam's class. Grade is calculated by the API: 80–100 A+, 70–79.99 A, 60–69.99 A-, 50–59.99 B, 40–49.99 C, 33–39.99 D, and below 33 F. Marks accept up to two decimal places. Use `PUT /api/v1/results/{id}` with `{"marks": 72}` to update a result; the grade is recalculated. Result and exam list endpoints default to 20 records per page and accept a `limit` up to 100.

The Admin can manage fees from `/admin/fees`. A student sees only their own fee records on `/student/fees`; the API derives the linked student profile from the login token.

To create a fee, use `POST /api/v1/fees` with an ADMIN bearer token:

```json
{
  "student_id": 1,
  "amount": 1500,
  "description": "October tuition fee"
}
```

Fees default to `UNPAID`. An optional `due_date` (`YYYY-MM-DD`) and `payment_method` (`CASH`, `BKASH`, `BANK`, `CARD`, or `OTHER`; case-insensitive, recorded when paid) can be sent on create:

```json
{
  "student_id": 1,
  "amount": 1500,
  "description": "October tuition fee",
  "due_date": "2026-10-10",
  "payment_method": "BKASH",
  "status": "PAID"
}
```

Filter fees with `student_id`, `status`, `search` (description), and/or `overdue=true` (UNPAID with a due date before today in `SCHOOL_TIMEZONE`). Update payment status with `PUT /api/v1/fees/{id}` and `{"status":"PAID","payment_method":"CASH"}`; when no `payment_date` is supplied, the API sets it to today's date. Setting status to `UNPAID` clears the payment date and payment method.

To publish a notice, send `POST /api/v1/notices` with an ADMIN bearer token:

```json
{
  "title": "School holiday",
  "content": "The school will be closed on Friday."
}
```

Authenticated admins, teachers, and students can view notices with `GET /api/v1/notices`; newest notices appear first. Use `GET /api/v1/notices/{id}` to retrieve one notice.

The Admin publishes notices from `/admin/notices`. Students and teachers can open their Notices page in the portal; select a notice to read its full message.

The Admin manages subjects at `/admin/subjects`. Subjects already used by results cannot be deleted.

The Admin creates exams from `/admin/exams` and enters or updates marks from `/admin/results`. Grade values are generated by the API based on each mark.

Teachers enter marks from `/teacher/assessments` and review saved results from `/teacher/results`; both pages are limited to classes assigned by the Admin.

The admin dashboard summary is available from `GET /api/v1/dashboard/admin` with an ADMIN bearer token. It returns totals for students, teachers, classes, subjects, unpaid fees and their amount, plus the five newest notices.
