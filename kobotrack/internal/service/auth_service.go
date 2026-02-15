package service

import (
	"KoboTC/internal/domain"
	"KoboTC/internal/repository"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	userRepo    *repository.UserRepository
	sessionRepo *repository.SessionRepository
	auditRepo   *repository.AuditRepository
}

func NewAuthService(
	userRepo *repository.UserRepository,
	sessionRepo *repository.SessionRepository,
	auditRepo *repository.AuditRepository,
) *AuthService {
	return &AuthService{
		userRepo:    userRepo,
		sessionRepo: sessionRepo,
		auditRepo:   auditRepo,
	}
}

// LoginRequest contains login credentials
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// LoginResponse contains user info and token
type LoginResponse struct {
	User  *domain.User `json:"user"`
	Token string       `json:"token"`
}

// Login authenticates a user and returns a session token
func (s *AuthService) Login(email, password, ipAddress string) (*LoginResponse, error) {
	// Get user by email
	user, err := s.userRepo.GetByEmail(email)
	if err != nil {
		s.logAudit(nil, "login_failed", "", "", "Invalid email: "+email, ipAddress)
		return nil, fmt.Errorf("invalid credentials")
	}

	// Check if user is active
	if !user.IsActive {
		s.logAudit(&user.ID, "login_failed", "", "", "User inactive", ipAddress)
		return nil, fmt.Errorf("account is inactive")
	}

	// Verify password
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		s.logAudit(&user.ID, "login_failed", "", "", "Invalid password", ipAddress)
		return nil, fmt.Errorf("invalid credentials")
	}

	// Generate session token
	token, err := s.generateToken()
	if err != nil {
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	// Create session (expires in 24 hours)
	session := &domain.Session{
		SessionID: uuid.New().String(),
		UserID:    user.ID,
		Token:     token,
		ExpiresAt: time.Now().Add(24 * time.Hour),
	}

	if err := s.sessionRepo.Create(session); err != nil {
		return nil, fmt.Errorf("failed to create session: %w", err)
	}

	// Update last login
	s.userRepo.UpdateLastLogin(user.ID)

	// Log successful login
	s.logAudit(&user.ID, "login_success", "", "", fmt.Sprintf("Role: %s", user.Role), ipAddress)

	// Don't return password hash
	user.PasswordHash = ""

	return &LoginResponse{
		User:  user,
		Token: token,
	}, nil
}

// Logout invalidates a session
func (s *AuthService) Logout(token string, userID int, ipAddress string) error {
	if err := s.sessionRepo.DeleteByToken(token); err != nil {
		return err
	}

	s.logAudit(&userID, "logout", "", "", "Session ended", ipAddress)
	return nil
}

// ValidateToken checks if a token is valid and returns the user
func (s *AuthService) ValidateToken(token string) (*domain.User, error) {
	// Get session by token
	session, err := s.sessionRepo.GetByToken(token)
	if err != nil {
		return nil, fmt.Errorf("invalid or expired token")
	}

	// Get user
	user, err := s.userRepo.GetByID(session.UserID)
	if err != nil {
		return nil, fmt.Errorf("user not found")
	}

	// Check if user is active
	if !user.IsActive {
		return nil, fmt.Errorf("account is inactive")
	}

	// Don't return password hash
	user.PasswordHash = ""

	return user, nil
}

// ChangePassword updates a user's password
func (s *AuthService) ChangePassword(userID int, oldPassword, newPassword, ipAddress string) error {
	// Get user
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return fmt.Errorf("user not found")
	}

	// Verify old password
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(oldPassword)); err != nil {
		s.logAudit(&userID, "password_change_failed", "", "", "Invalid old password", ipAddress)
		return fmt.Errorf("invalid old password")
	}

	// Hash new password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

	// Update password
	if err := s.userRepo.UpdatePassword(userID, string(hashedPassword)); err != nil {
		return err
	}

	// Invalidate all sessions for this user (force re-login)
	s.sessionRepo.DeleteByUserID(userID)

	s.logAudit(&userID, "password_changed", "", "", "Password updated", ipAddress)
	return nil
}

// CreateUser creates a new user (admin only) in the same school as the admin
func (s *AuthService) CreateUser(email, password, fullName, role string, adminID, schoolID int, ipAddress string) (*domain.User, error) {
	// Validate role
	if role != "admin" && role != "accountant" && role != "viewer" && role != "system_admin" {
		return nil, fmt.Errorf("invalid role")
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	user := &domain.User{
		SchoolID:     schoolID,
		UserID:       fmt.Sprintf("USR%s", uuid.New().String()[:8]),
		Email:        email,
		PasswordHash: string(hashedPassword),
		FullName:     fullName,
		Role:         role,
		IsActive:     true,
	}

	if err := s.userRepo.Create(user); err != nil {
		return nil, err
	}

	s.logAudit(&adminID, "user_created", "user", user.UserID,
		fmt.Sprintf("Created %s user: %s", role, email), ipAddress)

	user.PasswordHash = ""
	return user, nil
}

// generateToken creates a secure random token
func (s *AuthService) generateToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(b), nil
}

// logAudit creates an audit log entry
func (s *AuthService) logAudit(userID *int, action, entityType, entityID, details, ipAddress string) {
	log := &domain.AuditLog{
		UserID:     userID,
		Action:     action,
		EntityType: entityType,
		EntityID:   entityID,
		Details:    details,
		IPAddress:  ipAddress,
	}
	s.auditRepo.Create(log)
}

// GetCurrentUser returns the user from a token
func (s *AuthService) GetCurrentUser(token string) (*domain.User, error) {
	return s.ValidateToken(token)
}

// ListUsers returns all users for the given school (admin only)
func (s *AuthService) ListUsers(schoolID int) ([]domain.User, error) {
	users, err := s.userRepo.ListBySchool(schoolID)
	if err != nil {
		return nil, err
	}

	// Remove password hashes
	for i := range users {
		users[i].PasswordHash = ""
	}

	return users, nil
}

// ListAllUsers returns all users across schools (platform admin only).
func (s *AuthService) ListAllUsers() ([]domain.User, error) {
	users, err := s.userRepo.ListAll()
	if err != nil {
		return nil, err
	}

	for i := range users {
		users[i].PasswordHash = ""
	}

	return users, nil
}

func (s *AuthService) GetUserByID(id int) (*domain.User, error) {
	user, err := s.userRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	user.PasswordHash = ""
	return user, nil
}

func (s *AuthService) UpdateUser(updated *domain.User, adminID int, ipAddress string) error {
	if updated == nil {
		return fmt.Errorf("user is required")
	}
	if updated.Role != "admin" && updated.Role != "accountant" && updated.Role != "viewer" && updated.Role != "system_admin" {
		return fmt.Errorf("invalid role")
	}
	if err := s.userRepo.Update(updated); err != nil {
		return err
	}
	s.logAudit(&adminID, "user_updated", "user", updated.UserID, fmt.Sprintf("Updated user: %s", updated.Email), ipAddress)
	return nil
}

// GetAuditLogs returns recent audit logs
func (s *AuthService) GetAuditLogs(limit int) ([]domain.AuditLog, error) {
	return s.auditRepo.GetRecent(limit)
}

// CheckPermission checks if a user has permission for an action
func (s *AuthService) CheckPermission(role, action string) bool {
	permissions := map[string][]string{
		"system_admin": {
			"create_user", "delete_user", "view_users",
			"create_school",
			"create_student", "update_student", "delete_student",
			"create_charge", "delete_charge",
			"allocate_payment", "unallocate_payment",
			"view_dashboard", "view_reports", "view_audit",
		},
		"admin": {
			"create_user", "delete_user", "view_users",
			"create_student", "update_student", "delete_student",
			"create_charge", "delete_charge",
			"allocate_payment", "unallocate_payment",
			"view_dashboard", "view_reports", "view_audit",
		},
		"accountant": {
			"create_student", "update_student",
			"create_charge",
			"allocate_payment",
			"view_dashboard", "view_reports",
		},
		"viewer": {
			"view_dashboard", "view_reports",
		},
	}

	allowedActions, exists := permissions[role]
	if !exists {
		return false
	}

	for _, allowed := range allowedActions {
		if allowed == action {
			return true
		}
	}
	return false
}

// UpdateSessionLastActivityByToken updates a session's last activity timestamp.
// This is exported so middleware can refresh session activity without reaching
// into the repository field directly.
func (s *AuthService) UpdateSessionLastActivityByToken(token string, t time.Time) error {
	if s == nil || s.sessionRepo == nil {
		return nil
	}
	return s.sessionRepo.UpdateLastActivityByToken(token, t)
}
