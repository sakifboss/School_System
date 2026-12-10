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

func (repository *Repository) List(ctx context.Context, search string, limit, offset int) ([]Subject, int64, error) {
	var total int64
	if err := repository.database.QueryRow(ctx, `
		SELECT COUNT(*) FROM subjects
		WHERE ($1::TEXT = '' OR name ILIKE $1 ESCAPE '\')
	`, search).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := repository.database.Query(ctx, `
		SELECT id, name, created_at, updated_at
		FROM subjects
		WHERE ($1::TEXT = '' OR name ILIKE $1 ESCAPE '\')
		ORDER BY name, id LIMIT $2 OFFSET $3
	`, search, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	subjects := make([]Subject, 0)
	for rows.Next() {
		var subject Subject
		if err := rows.Scan(&subject.ID, &subject.Name, &subject.CreatedAt, &subject.UpdatedAt); err != nil {
			return nil, 0, err
		}
		subjects = append(subjects, subject)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return subjects, total, nil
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
