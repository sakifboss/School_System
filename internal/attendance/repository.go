package attendance

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct{ database *pgxpool.Pool }

func NewRepository(database *pgxpool.Pool) *Repository {
	return &Repository{database: database}
}

func (repository *Repository) Mark(ctx context.Context, values markRequest, date time.Time) (Attendance, error) {
	var record Attendance
	err := repository.database.QueryRow(ctx, `
		INSERT INTO attendance (student_id, attendance_date, status)
		VALUES ($1, $2, $3)
		RETURNING id, student_id, attendance_date::TEXT, status, created_at
	`, values.StudentID, date, values.Status).Scan(
		&record.ID, &record.StudentID, &record.AttendanceAt, &record.Status, &record.CreatedAt,
	)
	if err != nil {
		return Attendance{}, mapDatabaseError(err)
	}
	return record, nil
}

func (repository *Repository) ListForStudent(ctx context.Context, studentID int64, status string, limit, offset int) ([]Attendance, int64, error) {
	var total int64
	if err := repository.database.QueryRow(ctx, `
		SELECT COUNT(*) FROM attendance
		WHERE student_id = $1 AND ($2::TEXT = '' OR status = $2)
	`, studentID, status).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := repository.database.Query(ctx, `
		SELECT a.id, a.student_id, s.name, a.attendance_date::TEXT, a.status, a.created_at
		FROM attendance a
		JOIN students s ON s.id = a.student_id
		WHERE a.student_id = $1 AND ($2::TEXT = '' OR a.status = $2)
		ORDER BY a.attendance_date DESC, a.id DESC
		LIMIT $3 OFFSET $4
	`, studentID, status, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	records := make([]Attendance, 0)
	for rows.Next() {
		var record Attendance
		if err := rows.Scan(&record.ID, &record.StudentID, &record.StudentName, &record.AttendanceAt, &record.Status, &record.CreatedAt); err != nil {
			return nil, 0, err
		}
		records = append(records, record)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return records, total, nil
}

func (repository *Repository) ListForClass(ctx context.Context, classID int64, date time.Time, status string, limit, offset int) ([]Attendance, int64, error) {
	var total int64
	if err := repository.database.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM attendance a
		JOIN students s ON s.id = a.student_id
		WHERE s.class_id = $1 AND a.attendance_date = $2 AND ($3::TEXT = '' OR a.status = $3)
	`, classID, date, status).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := repository.database.Query(ctx, `
		SELECT a.id, a.student_id, s.name, a.attendance_date::TEXT, a.status, a.created_at
		FROM attendance a
		JOIN students s ON s.id = a.student_id
		WHERE s.class_id = $1 AND a.attendance_date = $2 AND ($3::TEXT = '' OR a.status = $3)
		ORDER BY s.name, a.id
		LIMIT $4 OFFSET $5
	`, classID, date, status, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	records := make([]Attendance, 0)
	for rows.Next() {
		var record Attendance
		if err := rows.Scan(&record.ID, &record.StudentID, &record.StudentName, &record.AttendanceAt, &record.Status, &record.CreatedAt); err != nil {
			return nil, 0, err
		}
		records = append(records, record)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return records, total, nil
}

func mapDatabaseError(err error) error {
	var postgresError *pgconn.PgError
	if errors.As(err, &postgresError) {
		switch postgresError.Code {
		case "23505":
			return errDuplicate
		case "23503":
			return errInvalidStudent
		}
	}
	return err
}

var (
	errDuplicate      = errors.New("attendance is already recorded for this student and date")
	errInvalidStudent = errors.New("student_id does not refer to an existing student")
)
