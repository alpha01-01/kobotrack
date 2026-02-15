package repository

import (
	"KoboTC/internal/domain"
	"database/sql"
	"fmt"
)

type StudentRepository struct {
	db *sql.DB
}

func NewStudentRepository(db *sql.DB) *StudentRepository {
	return &StudentRepository{db: db}
}

func (r *StudentRepository) Create(student *domain.Student) error {
	query := `
		INSERT INTO accounts (school_id, account_type, account_code, first_name, last_name, phone_number, contact_phone, class_name)
		OUTPUT INSERTED.id, INSERTED.created_at, INSERTED.updated_at
		VALUES (?, 'student', ?, ?, ?, ?, ?, ?)
	`
	return r.db.QueryRow(query,
		student.SchoolID, student.StudentID, student.FirstName, student.LastName,
		student.PhoneNumber, student.ParentPhone, student.ClassName,
	).Scan(&student.ID, &student.CreatedAt, &student.UpdatedAt)
}

func (r *StudentRepository) GetByID(id int) (*domain.Student, error) {
	student := &domain.Student{}
	var phoneNumber, className sql.NullString

	query := `SELECT id, school_id, account_code, first_name, last_name, phone_number, contact_phone, class_name, created_at, updated_at
	          FROM accounts WHERE id = ? AND account_type = 'student'`
	err := r.db.QueryRow(query, id).Scan(
		&student.ID, &student.SchoolID, &student.StudentID, &student.FirstName, &student.LastName,
		&phoneNumber, &student.ParentPhone, &className,
		&student.CreatedAt, &student.UpdatedAt,
	)
	if phoneNumber.Valid {
		student.PhoneNumber = phoneNumber.String
	}
	if className.Valid {
		student.ClassName = className.String
	}
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("student not found")
	}
	return student, err
}

func (r *StudentRepository) GetByPhone(phone string) (*domain.Student, error) {
	student := &domain.Student{}
	var phoneNumber, className sql.NullString
	query := `SELECT id, school_id, account_code, first_name, last_name, phone_number, contact_phone, class_name, created_at, updated_at
	          FROM accounts WHERE contact_phone = ? AND account_type = 'student'`
	err := r.db.QueryRow(query, phone).Scan(
		&student.ID, &student.SchoolID, &student.StudentID, &student.FirstName, &student.LastName,
		&phoneNumber, &student.ParentPhone, &className,
		&student.CreatedAt, &student.UpdatedAt,
	)
	if phoneNumber.Valid {
		student.PhoneNumber = phoneNumber.String
	}
	if className.Valid {
		student.ClassName = className.String
	}
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("student not found")
	}
	return student, err
}

func (r *StudentRepository) GetByStudentIDAndParentPhone(studentID, parentPhone string) (*domain.Student, error) {
	student := &domain.Student{}
	var phoneNumber, className sql.NullString
	query := `SELECT id, school_id, account_code, first_name, last_name, phone_number, contact_phone, class_name, created_at, updated_at
	          FROM accounts WHERE account_code = ? AND contact_phone = ? AND account_type = 'student'`
	err := r.db.QueryRow(query, studentID, parentPhone).Scan(
		&student.ID, &student.SchoolID, &student.StudentID, &student.FirstName, &student.LastName,
		&phoneNumber, &student.ParentPhone, &className,
		&student.CreatedAt, &student.UpdatedAt,
	)
	if phoneNumber.Valid {
		student.PhoneNumber = phoneNumber.String
	}
	if className.Valid {
		student.ClassName = className.String
	}
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("student not found")
	}
	return student, err
}

func (r *StudentRepository) GetByIDAndParentPhone(id int, parentPhone string) (*domain.Student, error) {
	student := &domain.Student{}
	var phoneNumber, className sql.NullString
	query := `SELECT id, school_id, account_code, first_name, last_name, phone_number, contact_phone, class_name, created_at, updated_at
	          FROM accounts WHERE id = ? AND contact_phone = ? AND account_type = 'student'`
	err := r.db.QueryRow(query, id, parentPhone).Scan(
		&student.ID, &student.SchoolID, &student.StudentID, &student.FirstName, &student.LastName,
		&phoneNumber, &student.ParentPhone, &className,
		&student.CreatedAt, &student.UpdatedAt,
	)
	if phoneNumber.Valid {
		student.PhoneNumber = phoneNumber.String
	}
	if className.Valid {
		student.ClassName = className.String
	}
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("student not found")
	}
	return student, err
}

func (r *StudentRepository) ListByParentPhone(parentPhone string) ([]domain.Student, error) {
	query := `SELECT id, school_id, account_code, first_name, last_name, phone_number, contact_phone, class_name, created_at, updated_at
	          FROM accounts WHERE contact_phone = ? AND account_type = 'student' ORDER BY class_name, last_name, first_name`
	rows, err := r.db.Query(query, parentPhone)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var students []domain.Student
	for rows.Next() {
		var s domain.Student
		var phoneNumber, className sql.NullString
		if err := rows.Scan(&s.ID, &s.SchoolID, &s.StudentID, &s.FirstName, &s.LastName,
			&phoneNumber, &s.ParentPhone, &className, &s.CreatedAt, &s.UpdatedAt); err != nil {
			return nil, err
		}
		if phoneNumber.Valid {
			s.PhoneNumber = phoneNumber.String
		}
		if className.Valid {
			s.ClassName = className.String
		}
		students = append(students, s)
	}
	return students, nil
}

func (r *StudentRepository) ListByParentPhoneAndSchool(parentPhone string, schoolID int) ([]domain.Student, error) {
	query := `SELECT id, school_id, account_code, first_name, last_name, phone_number, contact_phone, class_name, created_at, updated_at
	          FROM accounts WHERE contact_phone = ? AND school_id = ? AND account_type = 'student' ORDER BY class_name, last_name, first_name`
	rows, err := r.db.Query(query, parentPhone, schoolID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var students []domain.Student
	for rows.Next() {
		var s domain.Student
		var phoneNumber, className sql.NullString
		if err := rows.Scan(&s.ID, &s.SchoolID, &s.StudentID, &s.FirstName, &s.LastName,
			&phoneNumber, &s.ParentPhone, &className, &s.CreatedAt, &s.UpdatedAt); err != nil {
			return nil, err
		}
		if phoneNumber.Valid {
			s.PhoneNumber = phoneNumber.String
		}
		if className.Valid {
			s.ClassName = className.String
		}
		students = append(students, s)
	}
	return students, nil
}

func (r *StudentRepository) GetByStudentIDAndParentPhoneInSchool(studentID, parentPhone string, schoolID int) (*domain.Student, error) {
	student := &domain.Student{}
	var phoneNumber, className sql.NullString
	query := `SELECT id, school_id, account_code, first_name, last_name, phone_number, contact_phone, class_name, created_at, updated_at
	          FROM accounts WHERE account_code = ? AND contact_phone = ? AND school_id = ? AND account_type = 'student'`
	err := r.db.QueryRow(query, studentID, parentPhone, schoolID).Scan(
		&student.ID, &student.SchoolID, &student.StudentID, &student.FirstName, &student.LastName,
		&phoneNumber, &student.ParentPhone, &className,
		&student.CreatedAt, &student.UpdatedAt,
	)
	if phoneNumber.Valid {
		student.PhoneNumber = phoneNumber.String
	}
	if className.Valid {
		student.ClassName = className.String
	}
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("student not found")
	}
	return student, err
}

func (r *StudentRepository) ListBySchool(schoolID int) ([]domain.Student, error) {
	query := `SELECT id, school_id, account_code, first_name, last_name, phone_number, contact_phone, class_name, created_at, updated_at
	          FROM accounts WHERE school_id = ? AND account_type = 'student' ORDER BY class_name, last_name, first_name`
	rows, err := r.db.Query(query, schoolID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var students []domain.Student
	for rows.Next() {
		var s domain.Student
		var phoneNumber, className sql.NullString
		if err := rows.Scan(&s.ID, &s.SchoolID, &s.StudentID, &s.FirstName, &s.LastName,
			&phoneNumber, &s.ParentPhone, &className, &s.CreatedAt, &s.UpdatedAt); err != nil {
			return nil, err
		}
		if phoneNumber.Valid {
			s.PhoneNumber = phoneNumber.String
		}
		if className.Valid {
			s.ClassName = className.String
		}
		students = append(students, s)
	}
	return students, nil
}

func (r *StudentRepository) Update(student *domain.Student) error {
	query := `
		UPDATE accounts 
		SET first_name = ?, last_name = ?, phone_number = ?, 
		    contact_phone = ?, class_name = ?, updated_at = GETDATE()
		WHERE id = ? AND account_type = 'student'
	`
	result, err := r.db.Exec(query, student.FirstName, student.LastName,
		student.PhoneNumber, student.ParentPhone, student.ClassName, student.ID)
	if err != nil {
		return err
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("student not found")
	}
	return nil
}

func (r *StudentRepository) Delete(id int) error {
	query := `DELETE FROM accounts WHERE id = ? AND account_type = 'student'`
	result, err := r.db.Exec(query, id)
	if err != nil {
		return err
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("student not found")
	}
	return nil
}

func (r *StudentRepository) GetCountBySchool(schoolID int) (int, error) {
	var count int
	query := `SELECT COUNT(*) FROM accounts WHERE school_id = ? AND account_type = 'student'`
	err := r.db.QueryRow(query, schoolID).Scan(&count)
	return count, err
}

func (r *StudentRepository) GetCountAll() (int, error) {
	var count int
	query := `SELECT COUNT(*) FROM accounts WHERE account_type = 'student'`
	err := r.db.QueryRow(query).Scan(&count)
	return count, err
}

func (r *StudentRepository) GetBalance(id int) (*domain.StudentBalance, error) {
	balance := &domain.StudentBalance{}
	var phoneNumber sql.NullString
	query := `SELECT id, school_id, student_id, first_name, last_name, phone_number, parent_phone, class_name, 
	                 total_charges, total_payments, balance, created_at, updated_at
	          FROM vw_student_balances WHERE id = ?`
	err := r.db.QueryRow(query, id).Scan(
		&balance.ID, &balance.SchoolID, &balance.StudentID, &balance.FirstName, &balance.LastName,
		&phoneNumber, &balance.ParentPhone, &balance.ClassName,
		&balance.TotalCharges, &balance.TotalPayments, &balance.Balance,
		&balance.CreatedAt, &balance.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("student not found")
	}
	if err != nil {
		return nil, err
	}
	if phoneNumber.Valid {
		balance.PhoneNumber = phoneNumber.String
	}
	return balance, nil
}
