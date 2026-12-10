package classroom

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct{ database *pgxpool.Pool }

func NewRepository(database *pgxpool.Pool) *Repository { return &Repository{database: database} }

func (repository *Repository) Create(ctx context.Context, values input) (Class, error) {
	var class Class
	err := repository.database.QueryRow(ctx, `
		INSERT INTO classes (name, section) VALUES ($1, $2)
		RETURNING id, name, section, COALESCE(teacher_id, 0), created_at, updated_at
	`, values.Name, values.Section).Scan(&class.ID, &class.Name, &class.Section, &class.TeacherID, &class.CreatedAt, &class.UpdatedAt)
	if err != nil {
		return Class{}, databaseError(err)
	}
	return class, nil
}

func (repository *Repository) List(ctx context.Context, search string, limit, offset int) ([]Class, int64, error) {
	var total int64
	if err := repository.database.QueryRow(ctx, `
		SELECT COUNT(*) FROM classes
		WHERE ($1::TEXT = '' OR name ILIKE $1 ESCAPE '\' OR section ILIKE $1 ESCAPE '\')
	`, search).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := repository.database.Query(ctx, `
		SELECT id, name, section, COALESCE(teacher_id, 0), created_at, updated_at
		FROM classes
		WHERE ($1::TEXT = '' OR name ILIKE $1 ESCAPE '\' OR section ILIKE $1 ESCAPE '\')
		ORDER BY name, section, id LIMIT $2 OFFSET $3
	`, search, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	classes := make([]Class, 0)
	for rows.Next() {
		var class Class
		if err := rows.Scan(&class.ID, &class.Name, &class.Section, &class.TeacherID, &class.CreatedAt, &class.UpdatedAt); err != nil {
			return nil, 0, err
		}
		classes = append(classes, class)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return classes, total, nil
}

func (repository *Repository) Get(ctx context.Context, id int64) (Class, error) {
	var class Class
	err := repository.database.QueryRow(ctx, `
		SELECT id, name, section, COALESCE(teacher_id, 0), created_at, updated_at FROM classes WHERE id = $1
	`, id).Scan(&class.ID, &class.Name, &class.Section, &class.TeacherID, &class.CreatedAt, &class.UpdatedAt)
	return class, err
}

func (repository *Repository) Update(ctx context.Context, id int64, values input) (Class, error) {
	var class Class
	err := repository.database.QueryRow(ctx, `
		UPDATE classes SET name = $2, section = $3, updated_at = NOW()
		WHERE id = $1
		RETURNING id, name, section, COALESCE(teacher_id, 0), created_at, updated_at
	`, id, values.Name, values.Section).Scan(&class.ID, &class.Name, &class.Section, &class.TeacherID, &class.CreatedAt, &class.UpdatedAt)
	if err != nil {
		return Class{}, databaseError(err)
	}
	return class, nil
}

func (repository *Repository) AssignTeacher(ctx context.Context, classID int64, teacherID *int64) (Class, error) {
	var class Class
	err := repository.database.QueryRow(ctx, `
		UPDATE classes SET teacher_id = $2, updated_at = NOW()
		WHERE id = $1
			AND ($2::BIGINT IS NULL OR EXISTS (SELECT 1 FROM teachers WHERE id = $2 AND deleted_at IS NULL))
		RETURNING id, name, section, COALESCE(teacher_id, 0), created_at, updated_at
	`, classID, teacherID).Scan(&class.ID, &class.Name, &class.Section, &class.TeacherID, &class.CreatedAt, &class.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Class{}, err
		}
		var postgresError *pgconn.PgError
		if errors.As(err, &postgresError) && postgresError.Code == "23503" {
			return Class{}, errInvalidTeacher
		}
		return Class{}, err
	}
	return class, nil
}

func (repository *Repository) Delete(ctx context.Context, id int64) error {
	result, err := repository.database.Exec(ctx, `DELETE FROM classes WHERE id = $1`, id)
	if err != nil {
		return databaseError(err)
	}
	if result.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

func databaseError(err error) error {
	var postgresError *pgconn.PgError
	if errors.As(err, &postgresError) {
		switch postgresError.Code {
		case "23505":
			return errConflict
		case "23503":
			return errInUse
		}
	}
	return err
}

var (
	errConflict       = errors.New("a class with this name and section already exists")
	errInUse          = errors.New("class is used by an exam and cannot be deleted")
	errInvalidTeacher = errors.New("teacher_id does not refer to an existing teacher")
)
