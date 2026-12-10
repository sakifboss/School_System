package teacher

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	database *pgxpool.Pool
	timezone string
}

func NewRepository(database *pgxpool.Pool, timezone string) *Repository {
	if timezone == "" {
		timezone = "Asia/Dhaka"
	}
	return &Repository{database: database, timezone: timezone}
}

func (repository *Repository) Create(ctx context.Context, values input) (Teacher, error) {
	var teacher Teacher
	err := repository.database.QueryRow(ctx, `
		INSERT INTO teachers (teacher_id, name, email, phone, subject)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, teacher_id, name, email, phone, subject, (user_id IS NOT NULL), created_at, updated_at
	`, values.TeacherID, values.Name, values.Email, values.Phone, values.Subject).Scan(
		&teacher.ID, &teacher.TeacherID, &teacher.Name, &teacher.Email, &teacher.Phone,
		&teacher.Subject, &teacher.AccountLinked, &teacher.CreatedAt, &teacher.UpdatedAt,
	)
	if err != nil {
		return Teacher{}, databaseError(err)
	}
	return teacher, nil
}

func (repository *Repository) List(ctx context.Context, search string, limit, offset int) ([]Teacher, int64, error) {
	var total int64
	if err := repository.database.QueryRow(ctx, `
		SELECT COUNT(*) FROM teachers
		WHERE deleted_at IS NULL
			AND ($1::TEXT = '' OR name ILIKE $1 ESCAPE '\' OR teacher_id ILIKE $1 ESCAPE '\' OR email ILIKE $1 ESCAPE '\' OR subject ILIKE $1 ESCAPE '\')
	`, search).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := repository.database.Query(ctx, `
		SELECT id, teacher_id, name, email, phone, subject, (user_id IS NOT NULL), created_at, updated_at
		FROM teachers
		WHERE deleted_at IS NULL
			AND ($1::TEXT = '' OR name ILIKE $1 ESCAPE '\' OR teacher_id ILIKE $1 ESCAPE '\' OR email ILIKE $1 ESCAPE '\' OR subject ILIKE $1 ESCAPE '\')
		ORDER BY id LIMIT $2 OFFSET $3
	`, search, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	teachers := make([]Teacher, 0)
	for rows.Next() {
		var teacher Teacher
		if err := scanTeacher(rows, &teacher); err != nil {
			return nil, 0, err
		}
		teachers = append(teachers, teacher)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return teachers, total, nil
}

func (repository *Repository) Get(ctx context.Context, id int64) (Teacher, error) {
	var teacher Teacher
	err := repository.database.QueryRow(ctx, `
		SELECT id, teacher_id, name, email, phone, subject, (user_id IS NOT NULL), created_at, updated_at
		FROM teachers WHERE id = $1 AND deleted_at IS NULL
	`, id).Scan(
		&teacher.ID, &teacher.TeacherID, &teacher.Name, &teacher.Email, &teacher.Phone,
		&teacher.Subject, &teacher.AccountLinked, &teacher.CreatedAt, &teacher.UpdatedAt,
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
		WHERE id = $1 AND deleted_at IS NULL
		RETURNING id, teacher_id, name, email, phone, subject, (user_id IS NOT NULL), created_at, updated_at
	`, id, values.TeacherID, values.Name, values.Email, values.Phone, values.Subject).Scan(
		&teacher.ID, &teacher.TeacherID, &teacher.Name, &teacher.Email, &teacher.Phone,
		&teacher.Subject, &teacher.AccountLinked, &teacher.CreatedAt, &teacher.UpdatedAt,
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
	result, err := repository.database.Exec(ctx, `UPDATE teachers SET deleted_at = NOW() WHERE id = $1 AND deleted_at IS NULL`, id)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

func (repository *Repository) ListAvailableAccounts(ctx context.Context) ([]TeacherAccount, error) {
	rows, err := repository.database.Query(ctx, `
		SELECT u.id, u.name, u.email, u.created_at
		FROM users u
		WHERE u.role = 'STUDENT'
			AND NOT EXISTS (SELECT 1 FROM students s WHERE s.user_id = u.id)
			AND NOT EXISTS (SELECT 1 FROM teachers t WHERE t.user_id = u.id)
		ORDER BY u.name, u.id
		LIMIT 100
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	accounts := make([]TeacherAccount, 0)
	for rows.Next() {
		var account TeacherAccount
		if err := rows.Scan(&account.ID, &account.Name, &account.Email, &account.CreatedAt); err != nil {
			return nil, err
		}
		accounts = append(accounts, account)
	}
	return accounts, rows.Err()
}

func (repository *Repository) LinkAccount(ctx context.Context, teacherID, userID int64) (Teacher, error) {
	tx, err := repository.database.Begin(ctx)
	if err != nil {
		return Teacher{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var teacherEmail string
	var currentUserID pgtype.Int8
	if err := tx.QueryRow(ctx, `SELECT email, user_id FROM teachers WHERE id = $1 AND deleted_at IS NULL FOR UPDATE`, teacherID).Scan(&teacherEmail, &currentUserID); err != nil {
		return Teacher{}, err
	}
	if currentUserID.Valid {
		if currentUserID.Int64 != userID {
			return Teacher{}, errAccountConflict
		}
		var teacher Teacher
		err := scanTeacher(tx.QueryRow(ctx, `
			SELECT id, teacher_id, name, email, phone, subject, (user_id IS NOT NULL), created_at, updated_at
			FROM teachers WHERE id = $1 AND deleted_at IS NULL
		`, teacherID), &teacher)
		return teacher, err
	}

	var accountEmail, role string
	var accountAlreadyLinked bool
	err = tx.QueryRow(ctx, `
		SELECT u.email, u.role,
			EXISTS (SELECT 1 FROM teachers t WHERE t.user_id = u.id)
				OR EXISTS (SELECT 1 FROM students s WHERE s.user_id = u.id)
		FROM users u WHERE u.id = $1
	`, userID).Scan(&accountEmail, &role, &accountAlreadyLinked)
	if err != nil || role != "STUDENT" || !strings.EqualFold(accountEmail, teacherEmail) {
		return Teacher{}, errInvalidTeacherAccount
	}
	if accountAlreadyLinked {
		return Teacher{}, errAccountConflict
	}
	if _, err := tx.Exec(ctx, `UPDATE users SET role = 'TEACHER', updated_at = NOW() WHERE id = $1`, userID); err != nil {
		return Teacher{}, err
	}
	if _, err := tx.Exec(ctx, `UPDATE teachers SET user_id = $2, updated_at = NOW() WHERE id = $1`, teacherID, userID); err != nil {
		return Teacher{}, databaseError(err)
	}
	if err := tx.Commit(ctx); err != nil {
		return Teacher{}, err
	}
	return repository.Get(ctx, teacherID)
}

func (repository *Repository) Dashboard(ctx context.Context, userID int64) (TeacherDashboard, error) {
	var dashboard TeacherDashboard
	err := repository.database.QueryRow(ctx, `
		SELECT id, teacher_id, name, email, phone, subject, (user_id IS NOT NULL), created_at, updated_at
		FROM teachers WHERE user_id = $1 AND deleted_at IS NULL
	`, userID).Scan(
		&dashboard.Profile.ID, &dashboard.Profile.TeacherID, &dashboard.Profile.Name,
		&dashboard.Profile.Email, &dashboard.Profile.Phone, &dashboard.Profile.Subject,
		&dashboard.Profile.AccountLinked, &dashboard.Profile.CreatedAt, &dashboard.Profile.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return TeacherDashboard{}, errProfileNotLinked
	}
	if err != nil {
		return TeacherDashboard{}, err
	}
	classes, err := repository.AssignedClasses(ctx, userID)
	if err != nil {
		return TeacherDashboard{}, err
	}
	dashboard.AssignedClasses = classes
	dashboard.TotalClasses = int64(len(classes))
	for _, class := range classes {
		dashboard.TotalStudents += class.StudentCount
	}
	if err := repository.database.QueryRow(ctx, `
		SELECT COUNT(*),
			COUNT(*) FILTER (WHERE a.status = 'PRESENT'),
			COUNT(*) FILTER (WHERE a.status = 'ABSENT'),
			COUNT(*) FILTER (WHERE a.status = 'LATE'),
			COUNT(*) FILTER (WHERE a.status = 'LEAVE')
		FROM attendance a
		JOIN students s ON s.id = a.student_id
		JOIN classes c ON c.id = s.class_id
		JOIN teachers t ON t.id = c.teacher_id
		WHERE t.user_id = $1
			AND a.attendance_date = (NOW() AT TIME ZONE $2)::DATE
	`, userID, repository.timezone).Scan(
		&dashboard.TodayAttendance.TotalCount,
		&dashboard.TodayAttendance.PresentCount,
		&dashboard.TodayAttendance.AbsentCount,
		&dashboard.TodayAttendance.LateCount,
		&dashboard.TodayAttendance.LeaveCount,
	); err != nil {
		return TeacherDashboard{}, err
	}
	rows, err := repository.database.Query(ctx, `
		SELECT e.id, e.name, c.name, c.section, e.exam_date::TEXT
		FROM exams e
		JOIN classes c ON c.id = e.class_id
		JOIN teachers t ON t.id = c.teacher_id
		WHERE t.user_id = $1
		ORDER BY e.exam_date DESC, e.id DESC
		LIMIT 5
	`, userID)
	if err != nil {
		return TeacherDashboard{}, err
	}
	defer rows.Close()
	dashboard.RecentExams = make([]DashboardRecentExam, 0)
	for rows.Next() {
		var exam DashboardRecentExam
		if err := rows.Scan(&exam.ID, &exam.Name, &exam.ClassName, &exam.Section, &exam.ExamDate); err != nil {
			return TeacherDashboard{}, err
		}
		dashboard.RecentExams = append(dashboard.RecentExams, exam)
	}
	if err := rows.Err(); err != nil {
		return TeacherDashboard{}, err
	}
	return dashboard, nil
}

func (repository *Repository) AssignedClasses(ctx context.Context, userID int64) ([]AssignedClass, error) {
	rows, err := repository.database.Query(ctx, `
		SELECT c.id, c.name, c.section, COUNT(s.id)
		FROM classes c
		JOIN teachers t ON t.id = c.teacher_id
		LEFT JOIN students s ON s.class_id = c.id AND s.deleted_at IS NULL
		WHERE t.user_id = $1 AND t.deleted_at IS NULL
		GROUP BY c.id
		ORDER BY c.name, c.section, c.id
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	classes := make([]AssignedClass, 0)
	for rows.Next() {
		var class AssignedClass
		if err := rows.Scan(&class.ID, &class.Name, &class.Section, &class.StudentCount); err != nil {
			return nil, err
		}
		classes = append(classes, class)
	}
	return classes, rows.Err()
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanTeacher(row rowScanner, teacher *Teacher) error {
	return row.Scan(
		&teacher.ID, &teacher.TeacherID, &teacher.Name, &teacher.Email, &teacher.Phone,
		&teacher.Subject, &teacher.AccountLinked, &teacher.CreatedAt, &teacher.UpdatedAt,
	)
}

func databaseError(err error) error {
	var postgresError *pgconn.PgError
	if errors.As(err, &postgresError) && postgresError.Code == "23505" {
		return errConflict
	}
	return err
}

var (
	errConflict              = errors.New("teacher ID or email is already in use")
	errInvalidTeacherAccount = errors.New("selected account must have the same email as this teacher and the STUDENT role")
	errAccountConflict       = errors.New("teacher or account is already linked")
	errProfileNotLinked      = errors.New("your login is not linked to a teacher profile yet; ask the school admin to link it")
)
