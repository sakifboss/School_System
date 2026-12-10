package exam

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct{ database *pgxpool.Pool }

func NewRepository(database *pgxpool.Pool) *Repository { return &Repository{database: database} }

func (repository *Repository) TeacherHasClass(ctx context.Context, userID, classID int64) (bool, error) {
	var assigned bool
	err := repository.database.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM classes c
			JOIN teachers t ON t.id = c.teacher_id
			WHERE c.id = $1 AND t.user_id = $2 AND t.deleted_at IS NULL
		)
	`, classID, userID).Scan(&assigned)
	return assigned, err
}

func (repository *Repository) Create(ctx context.Context, values input, examDate time.Time) (Exam, error) {
	var exam Exam
	err := repository.database.QueryRow(ctx, `
		INSERT INTO exams (name, class_id, exam_date)
		VALUES ($1, $2, $3)
		RETURNING id, name, class_id, exam_date::TEXT, created_at
	`, values.Name, values.ClassID, examDate).Scan(
		&exam.ID, &exam.Name, &exam.ClassID, &exam.ExamDate, &exam.CreatedAt,
	)
	if err != nil {
		var postgresError *pgconn.PgError
		if errors.As(err, &postgresError) && postgresError.Code == "23503" {
			return Exam{}, errInvalidClass
		}
		return Exam{}, err
	}
	return exam, nil
}

func (repository *Repository) List(ctx context.Context, search string, limit, offset int) ([]Exam, int64, error) {
	var total int64
	if err := repository.database.QueryRow(ctx, `
		SELECT COUNT(*) FROM exams e JOIN classes c ON c.id = e.class_id
		WHERE ($1::TEXT = '' OR e.name ILIKE $1 ESCAPE '\' OR c.name ILIKE $1 ESCAPE '\')
	`, search).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := repository.database.Query(ctx, `
		SELECT e.id, e.name, e.class_id, c.name, e.exam_date::TEXT, e.created_at
		FROM exams e JOIN classes c ON c.id = e.class_id
		WHERE ($1::TEXT = '' OR e.name ILIKE $1 ESCAPE '\' OR c.name ILIKE $1 ESCAPE '\')
		ORDER BY e.exam_date DESC, e.id DESC
		LIMIT $2 OFFSET $3
	`, search, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	exams := make([]Exam, 0)
	for rows.Next() {
		var exam Exam
		if err := rows.Scan(&exam.ID, &exam.Name, &exam.ClassID, &exam.ClassName, &exam.ExamDate, &exam.CreatedAt); err != nil {
			return nil, 0, err
		}
		exams = append(exams, exam)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return exams, total, nil
}

func (repository *Repository) ListForTeacher(ctx context.Context, userID int64, search string, limit, offset int) ([]Exam, int64, error) {
	var total int64
	if err := repository.database.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM exams e
		JOIN classes c ON c.id = e.class_id
		JOIN teachers t ON t.id = c.teacher_id
		WHERE t.user_id = $1 AND t.deleted_at IS NULL
			AND ($2::TEXT = '' OR e.name ILIKE $2 ESCAPE '\' OR c.name ILIKE $2 ESCAPE '\')
	`, userID, search).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := repository.database.Query(ctx, `
		SELECT e.id, e.name, e.class_id, c.name, e.exam_date::TEXT, e.created_at
		FROM exams e
		JOIN classes c ON c.id = e.class_id
		JOIN teachers t ON t.id = c.teacher_id
		WHERE t.user_id = $1 AND t.deleted_at IS NULL
			AND ($2::TEXT = '' OR e.name ILIKE $2 ESCAPE '\' OR c.name ILIKE $2 ESCAPE '\')
		ORDER BY e.exam_date DESC, e.id DESC
		LIMIT $3 OFFSET $4
	`, userID, search, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	exams := make([]Exam, 0)
	for rows.Next() {
		var exam Exam
		if err := rows.Scan(&exam.ID, &exam.Name, &exam.ClassID, &exam.ClassName, &exam.ExamDate, &exam.CreatedAt); err != nil {
			return nil, 0, err
		}
		exams = append(exams, exam)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return exams, total, nil
}

func (repository *Repository) Get(ctx context.Context, id int64) (Exam, error) {
	var exam Exam
	err := repository.database.QueryRow(ctx, `
		SELECT e.id, e.name, e.class_id, c.name, e.exam_date::TEXT, e.created_at
		FROM exams e JOIN classes c ON c.id = e.class_id
		WHERE e.id = $1
	`, id).Scan(&exam.ID, &exam.Name, &exam.ClassID, &exam.ClassName, &exam.ExamDate, &exam.CreatedAt)
	return exam, err
}

func (repository *Repository) GetForTeacher(ctx context.Context, userID, examID int64) (Exam, error) {
	var exam Exam
	err := repository.database.QueryRow(ctx, `
		SELECT e.id, e.name, e.class_id, c.name, e.exam_date::TEXT, e.created_at
		FROM exams e
		JOIN classes c ON c.id = e.class_id
		JOIN teachers t ON t.id = c.teacher_id
		WHERE e.id = $1 AND t.user_id = $2 AND t.deleted_at IS NULL
	`, examID, userID).Scan(&exam.ID, &exam.Name, &exam.ClassID, &exam.ClassName, &exam.ExamDate, &exam.CreatedAt)
	return exam, err
}

var (
	errInvalidClass = errors.New("class_id does not refer to an existing class")
	errForbidden    = errors.New("exam class is not assigned to the teacher")
)
