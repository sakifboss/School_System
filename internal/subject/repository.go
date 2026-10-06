package subject

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct{ database *pgxpool.Pool }

func NewRepository(database *pgxpool.Pool) *Repository { return &Repository{database: database} }

func (repository *Repository) Create(ctx context.Context, values input) (Subject, error) {
	var subject Subject
	err := repository.database.QueryRow(ctx, `
		INSERT INTO subjects (name) VALUES ($1)
		RETURNING id, name, created_at, updated_at
	`, values.Name).Scan(&subject.ID, &subject.Name, &subject.CreatedAt, &subject.UpdatedAt)
	if err != nil {
		return Subject{}, databaseError(err)
	}
	return subject, nil
}

func (repository *Repository) List(ctx context.Context, limit, offset int) ([]Subject, error) {
	rows, err := repository.database.Query(ctx, `
		SELECT id, name, created_at, updated_at
		FROM subjects ORDER BY name, id LIMIT $1 OFFSET $2
	`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	subjects := make([]Subject, 0)
	for rows.Next() {
		var subject Subject
		if err := rows.Scan(&subject.ID, &subject.Name, &subject.CreatedAt, &subject.UpdatedAt); err != nil {
			return nil, err
		}
		subjects = append(subjects, subject)
	}
	return subjects, rows.Err()
}

func (repository *Repository) Get(ctx context.Context, id int64) (Subject, error) {
	var subject Subject
	err := repository.database.QueryRow(ctx, `
		SELECT id, name, created_at, updated_at FROM subjects WHERE id = $1
	`, id).Scan(&subject.ID, &subject.Name, &subject.CreatedAt, &subject.UpdatedAt)
	return subject, err
}

func (repository *Repository) Update(ctx context.Context, id int64, values input) (Subject, error) {
	var subject Subject
	err := repository.database.QueryRow(ctx, `
		UPDATE subjects SET name = $2, updated_at = NOW()
		WHERE id = $1
		RETURNING id, name, created_at, updated_at
	`, id, values.Name).Scan(&subject.ID, &subject.Name, &subject.CreatedAt, &subject.UpdatedAt)
	if err != nil {
		return Subject{}, databaseError(err)
	}
	return subject, nil
}

func (repository *Repository) Delete(ctx context.Context, id int64) error {
	result, err := repository.database.Exec(ctx, `DELETE FROM subjects WHERE id = $1`, id)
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
	errConflict = errors.New("subject name is already in use")
	errInUse    = errors.New("subject is used by a result and cannot be deleted")
)
