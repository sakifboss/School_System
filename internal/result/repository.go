package result

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct{ database *pgxpool.Pool }

func NewRepository(database *pgxpool.Pool) *Repository { return &Repository{database: database} }

func (repository *Repository) Create(ctx context.Context, values input, grade string) (Result, error) {
	var result Result
	err := repository.database.QueryRow(ctx, `
		INSERT INTO results (student_id, exam_id, subject_id, marks, grade)
		SELECT s.id, e.id, sub.id, $4, $5
		FROM students s
		JOIN exams e ON e.id = $2 AND e.class_id = s.class_id
		JOIN subjects sub ON sub.id = $3
		WHERE s.id = $1
		RETURNING id, student_id, exam_id, subject_id, marks, grade, created_at
	`, values.StudentID, values.ExamID, values.SubjectID, values.Marks, grade).Scan(
		&result.ID, &result.StudentID, &result.ExamID, &result.SubjectID,
		&result.Marks, &result.Grade, &result.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Result{}, errInvalidAssociation
	}
	if err != nil {
		var postgresError *pgconn.PgError
		if errors.As(err, &postgresError) && postgresError.Code == "23505" {
			return Result{}, errDuplicate
		}
		return Result{}, err
	}
	return result, nil
}

func (repository *Repository) ListForStudent(ctx context.Context, studentID int64, search string, limit, offset int) ([]Result, int64, error) {
	var total int64
	if err := repository.database.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM results r
		JOIN exams e ON e.id = r.exam_id
		JOIN subjects sub ON sub.id = r.subject_id
		WHERE r.student_id = $1
			AND ($2::TEXT = '' OR e.name ILIKE $2 ESCAPE '\' OR sub.name ILIKE $2 ESCAPE '\')
	`, studentID, search).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := repository.database.Query(ctx, `
		SELECT r.id, r.student_id, s.name, r.exam_id, e.name, r.subject_id, sub.name,
			r.marks, r.grade, r.created_at
		FROM results r
		JOIN students s ON s.id = r.student_id
		JOIN exams e ON e.id = r.exam_id
		JOIN subjects sub ON sub.id = r.subject_id
		WHERE r.student_id = $1
			AND ($2::TEXT = '' OR e.name ILIKE $2 ESCAPE '\' OR sub.name ILIKE $2 ESCAPE '\')
		ORDER BY e.exam_date DESC, sub.name, r.id
		LIMIT $3 OFFSET $4
	`, studentID, search, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	results := make([]Result, 0)
	for rows.Next() {
		var result Result
		if err := rows.Scan(
			&result.ID, &result.StudentID, &result.StudentName, &result.ExamID, &result.ExamName,
			&result.SubjectID, &result.SubjectName, &result.Marks, &result.Grade, &result.CreatedAt,
		); err != nil {
			return nil, 0, err
		}
		results = append(results, result)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return results, total, nil
}

func (repository *Repository) ListForExam(ctx context.Context, examID int64, search string, limit, offset int) ([]Result, int64, error) {
	var total int64
	if err := repository.database.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM results r
		JOIN students s ON s.id = r.student_id
		JOIN subjects sub ON sub.id = r.subject_id
		WHERE r.exam_id = $1
			AND ($2::TEXT = '' OR s.name ILIKE $2 ESCAPE '\' OR s.student_id ILIKE $2 ESCAPE '\' OR sub.name ILIKE $2 ESCAPE '\')
	`, examID, search).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := repository.database.Query(ctx, `
		SELECT r.id, r.student_id, s.name, r.exam_id, e.name, r.subject_id, sub.name,
			r.marks, r.grade, r.created_at
		FROM results r
		JOIN students s ON s.id = r.student_id
		JOIN exams e ON e.id = r.exam_id
		JOIN subjects sub ON sub.id = r.subject_id
		WHERE r.exam_id = $1
			AND ($2::TEXT = '' OR s.name ILIKE $2 ESCAPE '\' OR s.student_id ILIKE $2 ESCAPE '\' OR sub.name ILIKE $2 ESCAPE '\')
		ORDER BY s.name, sub.name, r.id
		LIMIT $3 OFFSET $4
	`, examID, search, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	results := make([]Result, 0)
	for rows.Next() {
		var result Result
		if err := rows.Scan(
			&result.ID, &result.StudentID, &result.StudentName, &result.ExamID, &result.ExamName,
			&result.SubjectID, &result.SubjectName, &result.Marks, &result.Grade, &result.CreatedAt,
		); err != nil {
			return nil, 0, err
		}
		results = append(results, result)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return results, total, nil
}

func (repository *Repository) UpdateMarks(ctx context.Context, id int64, marks float64, grade string) (Result, error) {
	var result Result
	err := repository.database.QueryRow(ctx, `
		UPDATE results SET marks = $2, grade = $3
		WHERE id = $1
		RETURNING id, student_id, exam_id, subject_id, marks, grade, created_at
	`, id, marks, grade).Scan(
		&result.ID, &result.StudentID, &result.ExamID, &result.SubjectID,
		&result.Marks, &result.Grade, &result.CreatedAt,
	)
	return result, err
}

var (
	errInvalidAssociation = errors.New("student, exam, and subject must exist; student must belong to exam class")
	errDuplicate          = errors.New("a result already exists for this student, exam, and subject")
)
