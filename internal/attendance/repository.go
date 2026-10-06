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

func (repository *Repository) ListForStudent(ctx context.Context, studentID int64, limit, offset int) ([]Attendance, error) {
	rows, err := repository.database.Query(ctx, `
		SELECT a.id, a.student_id, s.name, a.attendance_date::TEXT, a.status, a.created_at
		FROM attendance a
		JOIN students s ON s.id = a.student_id
		WHERE a.student_id = $1
		ORDER BY a.attendance_date DESC, a.id DESC
		LIMIT $2 OFFSET $3
	`, studentID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	records := make([]Attendance, 0)
	for rows.Next() {
		var record Attendance
		if err := rows.Scan(&record.ID, &record.StudentID, &record.StudentName, &record.AttendanceAt, &record.Status, &record.CreatedAt); err != nil {
			return nil, err
		}
		records = append(records, record)
	}
	return records, rows.Err()
}

func (repository *Repository) ListForClass(ctx context.Context, classID int64, date time.Time, limit, offset int) ([]Attendance, error) {
	rows, err := repository.database.Query(ctx, `
		SELECT a.id, a.student_id, s.name, a.attendance_date::TEXT, a.status, a.created_at
		FROM attendance a
		JOIN students s ON s.id = a.student_id
		WHERE s.class_id = $1 AND a.attendance_date = $2
		ORDER BY s.name, a.id
		LIMIT $3 OFFSET $4
	`, classID, date, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	records := make([]Attendance, 0)
	for rows.Next() {
		var record Attendance
		if err := rows.Scan(&record.ID, &record.StudentID, &record.StudentName, &record.AttendanceAt, &record.Status, &record.CreatedAt); err != nil {
			return nil, err
		}
		records = append(records, record)
	}
	return records, rows.Err()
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
