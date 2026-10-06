package teacher

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	database *pgxpool.Pool
}

func NewRepository(database *pgxpool.Pool) *Repository {
	return &Repository{database: database}
}

func (repository *Repository) Create(ctx context.Context, values input) (Teacher, error) {
	var teacher Teacher
	err := repository.database.QueryRow(ctx, `
		INSERT INTO teachers (teacher_id, name, email, phone, subject)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, teacher_id, name, email, phone, subject, created_at, updated_at
	`, values.TeacherID, values.Name, values.Email, values.Phone, values.Subject).Scan(
		&teacher.ID, &teacher.TeacherID, &teacher.Name, &teacher.Email, &teacher.Phone,
		&teacher.Subject, &teacher.CreatedAt, &teacher.UpdatedAt,
	)
	if err != nil {
		return Teacher{}, databaseError(err)
	}
	return teacher, nil
}

func (repository *Repository) List(ctx context.Context, limit, offset int) ([]Teacher, error) {
	rows, err := repository.database.Query(ctx, `
		SELECT id, teacher_id, name, email, phone, subject, created_at, updated_at
		FROM teachers ORDER BY id LIMIT $1 OFFSET $2
	`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	teachers := make([]Teacher, 0)
	for rows.Next() {
		var teacher Teacher
		if err := scanTeacher(rows, &teacher); err != nil {
			return nil, err
		}
		teachers = append(teachers, teacher)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return teachers, nil
}

func (repository *Repository) Get(ctx context.Context, id int64) (Teacher, error) {
	var teacher Teacher
	err := repository.database.QueryRow(ctx, `
		SELECT id, teacher_id, name, email, phone, subject, created_at, updated_at
		FROM teachers WHERE id = $1
	`, id).Scan(
		&teacher.ID, &teacher.TeacherID, &teacher.Name, &teacher.Email, &teacher.Phone,
		&teacher.Subject, &teacher.CreatedAt, &teacher.UpdatedAt,
	)
	if err != nil {
		return Teacher{}, err
	}
	return teacher, nil
}

func (repository *Repository) Update(ctx context.Context, id int64, values input) (Teacher, error) {
	var teacher Teacher
	err := repository.database.QueryRow(ctx, `
		UPDATE teachers SET
			teacher_id = $2, name = $3, email = $4, phone = $5, subject = $6, updated_at = NOW()
		WHERE id = $1
		RETURNING id, teacher_id, name, email, phone, subject, created_at, updated_at
	`, id, values.TeacherID, values.Name, values.Email, values.Phone, values.Subject).Scan(
		&teacher.ID, &teacher.TeacherID, &teacher.Name, &teacher.Email, &teacher.Phone,
		&teacher.Subject, &teacher.CreatedAt, &teacher.UpdatedAt,
	)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return Teacher{}, databaseError(err)
	}
	if err != nil {
		return Teacher{}, err
	}
	return teacher, nil
}

func (repository *Repository) Delete(ctx context.Context, id int64) error {
	result, err := repository.database.Exec(ctx, `DELETE FROM teachers WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanTeacher(row rowScanner, teacher *Teacher) error {
	return row.Scan(
		&teacher.ID, &teacher.TeacherID, &teacher.Name, &teacher.Email, &teacher.Phone,
		&teacher.Subject, &teacher.CreatedAt, &teacher.UpdatedAt,
	)
}

func databaseError(err error) error {
	var postgresError *pgconn.PgError
	if errors.As(err, &postgresError) && postgresError.Code == "23505" {
		return errConflict
	}
	return err
}

var errConflict = errors.New("teacher ID or email is already in use")
