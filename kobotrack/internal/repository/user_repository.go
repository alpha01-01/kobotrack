package repository

import (
	"KoboTC/internal/domain"
	"database/sql"
	"fmt"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(user *domain.User) error {
	query := `
		INSERT INTO users (school_id, user_id, email, password_hash, full_name, role, is_active)
		OUTPUT INSERTED.id, INSERTED.created_at, INSERTED.updated_at
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`
	return r.db.QueryRow(query,
		user.SchoolID, user.UserID, user.Email, user.PasswordHash, user.FullName, user.Role, user.IsActive,
	).Scan(&user.ID, &user.CreatedAt, &user.UpdatedAt)
}

func (r *UserRepository) GetByEmail(email string) (*domain.User, error) {
	user := &domain.User{}
	var lastLogin sql.NullTime

	query := `SELECT id, school_id, user_id, email, password_hash, full_name, role, is_active, 
	                 created_at, updated_at, last_login
	          FROM users WHERE email = ?`
	err := r.db.QueryRow(query, email).Scan(
		&user.ID, &user.SchoolID, &user.UserID, &user.Email, &user.PasswordHash, &user.FullName,
		&user.Role, &user.IsActive, &user.CreatedAt, &user.UpdatedAt, &lastLogin,
	)

	if lastLogin.Valid {
		user.LastLogin = &lastLogin.Time
	}

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("user not found")
	}
	return user, err
}

func (r *UserRepository) GetByID(id int) (*domain.User, error) {
	user := &domain.User{}
	var lastLogin sql.NullTime

	query := `SELECT id, school_id, user_id, email, password_hash, full_name, role, is_active, 
	                 created_at, updated_at, last_login
	          FROM users WHERE id = ?`
	err := r.db.QueryRow(query, id).Scan(
		&user.ID, &user.SchoolID, &user.UserID, &user.Email, &user.PasswordHash, &user.FullName,
		&user.Role, &user.IsActive, &user.CreatedAt, &user.UpdatedAt, &lastLogin,
	)

	if lastLogin.Valid {
		user.LastLogin = &lastLogin.Time
	}

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("user not found")
	}
	return user, err
}

func (r *UserRepository) UpdateLastLogin(userID int) error {
	query := `UPDATE users SET last_login = GETDATE() WHERE id = ?`
	_, err := r.db.Exec(query, userID)
	return err
}

func (r *UserRepository) ListBySchool(schoolID int) ([]domain.User, error) {
	query := `SELECT id, school_id, user_id, email, full_name, role, is_active, created_at, updated_at, last_login
	          FROM users WHERE school_id = ? ORDER BY created_at DESC`
	rows, err := r.db.Query(query, schoolID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []domain.User
	for rows.Next() {
		var u domain.User
		var lastLogin sql.NullTime

		if err := rows.Scan(&u.ID, &u.SchoolID, &u.UserID, &u.Email, &u.FullName, &u.Role,
			&u.IsActive, &u.CreatedAt, &u.UpdatedAt, &lastLogin); err != nil {
			return nil, err
		}

		if lastLogin.Valid {
			u.LastLogin = &lastLogin.Time
		}

		users = append(users, u)
	}
	return users, nil
}

func (r *UserRepository) ListAll() ([]domain.User, error) {
	query := `SELECT id, school_id, user_id, email, full_name, role, is_active, created_at, updated_at, last_login
	          FROM users ORDER BY created_at DESC`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []domain.User
	for rows.Next() {
		var u domain.User
		var lastLogin sql.NullTime

		if err := rows.Scan(&u.ID, &u.SchoolID, &u.UserID, &u.Email, &u.FullName, &u.Role,
			&u.IsActive, &u.CreatedAt, &u.UpdatedAt, &lastLogin); err != nil {
			return nil, err
		}

		if lastLogin.Valid {
			u.LastLogin = &lastLogin.Time
		}

		users = append(users, u)
	}
	return users, nil
}

func (r *UserRepository) GetByEmailAndSchool(schoolID int, email string) (*domain.User, error) {
	user := &domain.User{}
	var lastLogin sql.NullTime
	query := `SELECT id, school_id, user_id, email, password_hash, full_name, role, is_active,
	                 created_at, updated_at, last_login
	          FROM users WHERE school_id = ? AND email = ?`
	err := r.db.QueryRow(query, schoolID, email).Scan(
		&user.ID, &user.SchoolID, &user.UserID, &user.Email, &user.PasswordHash, &user.FullName,
		&user.Role, &user.IsActive, &user.CreatedAt, &user.UpdatedAt, &lastLogin,
	)
	if lastLogin.Valid {
		user.LastLogin = &lastLogin.Time
	}
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("user not found")
	}
	return user, err
}

func (r *UserRepository) UpdatePassword(userID int, passwordHash string) error {
	query := `UPDATE users SET password_hash = ?, updated_at = GETDATE() WHERE id = ?`
	result, err := r.db.Exec(query, passwordHash, userID)
	if err != nil {
		return err
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("user not found")
	}
	return nil
}

func (r *UserRepository) Update(user *domain.User) error {
	query := `UPDATE users
	          SET school_id = ?, email = ?, full_name = ?, role = ?, is_active = ?, updated_at = GETDATE()
	          WHERE id = ?`
	result, err := r.db.Exec(query, user.SchoolID, user.Email, user.FullName, user.Role, user.IsActive, user.ID)
	if err != nil {
		return err
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("user not found")
	}
	return nil
}
