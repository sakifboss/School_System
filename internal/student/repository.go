package student

import (
	"context"
	"errors"
	"fmt"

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

func (repository *Repository) Create(ctx context.Context, values input) (Student, error) {
	var student Student
	err := repository.database.QueryRow(ctx, `
		INSERT INTO students (student_id, name, email, phone, date_of_birth, gender, address, class_id)
		VALUES ($1, $2, $3, $4, NULLIF($5, '')::DATE, $6, $7, $8)
		RETURNING id, student_id, name, email, phone,
			COALESCE(TO_CHAR(date_of_birth, 'YYYY-MM-DD'), ''), gender, address,
			COALESCE(class_id, 0), created_at, updated_at
	`, values.StudentID, values.Name, values.Email, values.Phone, values.DateOfBirth, values.Gender, values.Address, values.ClassID).Scan(
		&student.ID, &student.StudentID, &student.Name, &student.Email, &student.Phone,
		&student.DateOfBirth, &student.Gender, &student.Address, &student.ClassID,
		&student.CreatedAt, &student.UpdatedAt,
	)
	if err != nil {
		return Student{}, normalizeDatabaseError(err)
	}
	return student, nil
}

func (repository *Repository) List(ctx context.Context, limit, offset int) ([]Student, error) {
	rows, err := repository.database.Query(ctx, `
		SELECT id, student_id, name, email, phone,
			COALESCE(TO_CHAR(date_of_birth, 'YYYY-MM-DD'), ''), gender, address,
			COALESCE(class_id, 0), created_at, updated_at
		FROM students ORDER BY id LIMIT $1 OFFSET $2
	`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	students := make([]Student, 0)
	for rows.Next() {
		var student Student
		if err := scanStudent(rows, &student); err != nil {
			return nil, err
		}
		students = append(students, student)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return students, nil
}

func (repository *Repository) Get(ctx context.Context, id int64) (Student, error) {
	var student Student
	err := repository.database.QueryRow(ctx, `
		SELECT id, student_id, name, email, phone,
			COALESCE(TO_CHAR(date_of_birth, 'YYYY-MM-DD'), ''), gender, address,
			COALESCE(class_id, 0), created_at, updated_at
		FROM students WHERE id = $1
	`, id).Scan(
		&student.ID, &student.StudentID, &student.Name, &student.Email, &student.Phone,
		&student.DateOfBirth, &student.Gender, &student.Address, &student.ClassID,
		&student.CreatedAt, &student.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Student{}, err
	}
	if err != nil {
		return Student{}, err
	}
	return student, nil
}

func (repository *Repository) Update(ctx context.Context, id int64, values input) (Student, error) {
	var student Student
	err := repository.database.QueryRow(ctx, `
		UPDATE students SET
			student_id = $2, name = $3, email = $4, phone = $5,
			date_of_birth = NULLIF($6, '')::DATE, gender = $7, address = $8,
			class_id = $9, updated_at = NOW()
		WHERE id = $1
		RETURNING id, student_id, name, email, phone,
			COALESCE(TO_CHAR(date_of_birth, 'YYYY-MM-DD'), ''), gender, address,
			COALESCE(class_id, 0), created_at, updated_at
	`, id, values.StudentID, values.Name, values.Email, values.Phone, values.DateOfBirth, values.Gender, values.Address, values.ClassID).Scan(
		&student.ID, &student.StudentID, &student.Name, &student.Email, &student.Phone,
		&student.DateOfBirth, &student.Gender, &student.Address, &student.ClassID,
		&student.CreatedAt, &student.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Student{}, err
	}
	if err != nil {
		return Student{}, normalizeDatabaseError(err)
	}
	return student, nil
}

func (repository *Repository) Delete(ctx context.Context, id int64) error {
	result, err := repository.database.Exec(ctx, `DELETE FROM students WHERE id = $1`, id)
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

func scanStudent(row rowScanner, student *Student) error {
	return row.Scan(
		&student.ID, &student.StudentID, &student.Name, &student.Email, &student.Phone,
		&student.DateOfBirth, &student.Gender, &student.Address, &student.ClassID,
		&student.CreatedAt, &student.UpdatedAt,
	)
}

func normalizeDatabaseError(err error) error {
	var postgresError *pgconn.PgError
	if errors.As(err, &postgresError) {
		switch postgresError.Code {
		case "23505":
			return errConflict
		case "23503", "23514", "22007", "22008":
			return errInvalidReference
		}
	}
	return fmt.Errorf("student database operation: %w", err)
}

var (
	errConflict         = errors.New("student ID or email is already in use")
	errInvalidReference = errors.New("class_id does not refer to an existing class")
)
