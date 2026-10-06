package fee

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

func (repository *Repository) Create(ctx context.Context, values createInput, paymentDate *time.Time) (Fee, error) {
	var fee Fee
	err := repository.database.QueryRow(ctx, `
		INSERT INTO fees (student_id, amount, status, payment_date, description)
		VALUES (
			$1, $2, $3,
			CASE WHEN $3 = 'PAID' THEN COALESCE($4::DATE, CURRENT_DATE) ELSE NULL END,
			$5
		)
		RETURNING id, student_id, amount, status,
			COALESCE(TO_CHAR(payment_date, 'YYYY-MM-DD'), ''), description, created_at, updated_at
	`, values.StudentID, values.Amount, values.Status, paymentDate, values.Description).Scan(
		&fee.ID, &fee.StudentID, &fee.Amount, &fee.Status, &fee.PaymentDate,
		&fee.Description, &fee.CreatedAt, &fee.UpdatedAt,
	)
	if err != nil {
		return Fee{}, mapDatabaseError(err)
	}
	return fee, nil
}

func (repository *Repository) List(ctx context.Context, studentID *int64, status string, limit, offset int) ([]Fee, error) {
	rows, err := repository.database.Query(ctx, `
		SELECT id, student_id, amount, status,
			COALESCE(TO_CHAR(payment_date, 'YYYY-MM-DD'), ''), description, created_at, updated_at
		FROM fees
		WHERE ($1::BIGINT IS NULL OR student_id = $1)
			AND ($2::TEXT = '' OR status = $2)
		ORDER BY created_at DESC, id DESC
		LIMIT $3 OFFSET $4
	`, studentID, status, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	fees := make([]Fee, 0)
	for rows.Next() {
		var fee Fee
		if err := scanFee(rows, &fee); err != nil {
			return nil, err
		}
		fees = append(fees, fee)
	}
	return fees, rows.Err()
}

func (repository *Repository) Get(ctx context.Context, id int64) (Fee, error) {
	var fee Fee
	err := repository.database.QueryRow(ctx, `
		SELECT id, student_id, amount, status,
			COALESCE(TO_CHAR(payment_date, 'YYYY-MM-DD'), ''), description, created_at, updated_at
		FROM fees WHERE id = $1
	`, id).Scan(
		&fee.ID, &fee.StudentID, &fee.Amount, &fee.Status, &fee.PaymentDate,
		&fee.Description, &fee.CreatedAt, &fee.UpdatedAt,
	)
	return fee, err
}

func (repository *Repository) UpdateStatus(ctx context.Context, id int64, status string, paymentDate *time.Time) (Fee, error) {
	var fee Fee
	err := repository.database.QueryRow(ctx, `
		UPDATE fees SET
			status = $2,
			payment_date = CASE WHEN $2 = 'PAID' THEN COALESCE($3::DATE, CURRENT_DATE) ELSE NULL END,
			updated_at = NOW()
		WHERE id = $1
		RETURNING id, student_id, amount, status,
			COALESCE(TO_CHAR(payment_date, 'YYYY-MM-DD'), ''), description, created_at, updated_at
	`, id, status, paymentDate).Scan(
		&fee.ID, &fee.StudentID, &fee.Amount, &fee.Status, &fee.PaymentDate,
		&fee.Description, &fee.CreatedAt, &fee.UpdatedAt,
	)
	return fee, err
}

func scanFee(row interface{ Scan(dest ...any) error }, fee *Fee) error {
	return row.Scan(
		&fee.ID, &fee.StudentID, &fee.Amount, &fee.Status, &fee.PaymentDate,
		&fee.Description, &fee.CreatedAt, &fee.UpdatedAt,
	)
}

func mapDatabaseError(err error) error {
	var postgresError *pgconn.PgError
	if errors.As(err, &postgresError) && postgresError.Code == "23503" {
		return errInvalidStudent
	}
	return err
}

var (
	errInvalidStudent = errors.New("student_id does not refer to an existing student")
)
