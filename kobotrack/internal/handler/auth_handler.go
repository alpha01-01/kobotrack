package handler

import (
	"KoboTC/internal/logging"
	"KoboTC/internal/middleware"
	"KoboTC/internal/repository"
	"KoboTC/internal/sentryutil"
	"KoboTC/internal/service"
	"KoboTC/internal/validator"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"go.uber.org/zap"
)

type AuthHandler struct {
	authService *service.AuthService
	schoolRepo  *repository.SchoolRepository
	rateLimiter *middleware.RateLimiter
	auditRepo   *repository.AuditRepository
	sessionRepo *repository.SessionRepository
}

func NewAuthHandler(
	authService *service.AuthService,
	schoolRepo *repository.SchoolRepository,
	rateLimiter *middleware.RateLimiter,
	auditRepo *repository.AuditRepository,
	sessionRepo *repository.SessionRepository,
) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		schoolRepo:  schoolRepo,
		rateLimiter: rateLimiter,
		auditRepo:   auditRepo,
		sessionRepo: sessionRepo,
	}
}

// Login handles user login
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Validate input
	if req.Email == "" || req.Password == "" {
		respondError(w, http.StatusBadRequest, "Email and password are required")
		return
	}

	ipAddress := middleware.GetClientIP(r)
	logging.FromContext(r.Context()).Info("Login attempt",
		zap.String("ip", ipAddress),
		zap.String("email", req.Email),
	)

	// Authenticate (auth service logs login_failed/login_success internally)
	response, err := h.authService.Login(req.Email, req.Password, ipAddress)
	if err != nil {
		// Record failed attempt in rate limiter
		h.rateLimiter.RecordFailedAttempt(ipAddress)

		// Check if IP is now blocked - log ip_blocked for audit
		isBlocked, blockedUntil := h.rateLimiter.IsBlocked(ipAddress)
		if isBlocked {
			h.auditRepo.Log("ip_blocked", req.Email, ipAddress, map[string]interface{}{
				"email":         req.Email,
				"blocked_until": blockedUntil.Format(time.RFC3339),
				"reason":        "Too many failed login attempts",
			})
		}

		logging.FromContext(r.Context()).Warn("Login failed",
			zap.String("email", req.Email),
			zap.Error(err),
		)
		// Report handled authentication error (no sensitive data)
		sentryutil.CaptureError(err, map[string]interface{}{
			"endpoint": r.URL.Path,
			"method":   r.Method,
			"ip":       ipAddress,
		})
		respondError(w, http.StatusUnauthorized, err.Error())
		return
	}

	// Clear rate limit attempts on successful login
	h.rateLimiter.RecordSuccessfulLogin(ipAddress)

	logging.FromContext(r.Context()).Info("Login successful",
		zap.String("email", req.Email),
		zap.String("role", response.User.Role),
	)
	respondJSON(w, http.StatusOK, response)
}

// Logout handles user logout
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	// Get token from header
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		respondError(w, http.StatusBadRequest, "No token provided")
		return
	}

	parts := strings.Split(authHeader, " ")
	if len(parts) != 2 {
		respondError(w, http.StatusBadRequest, "Invalid token format")
		return
	}

	token := parts[1]
	user := middleware.GetUserFromContext(r.Context())
	ipAddress := middleware.GetClientIP(r)

	userID := 0
	if user != nil {
		userID = user.ID
	}

	if err := h.authService.Logout(token, userID, ipAddress); err != nil {
		logging.FromContext(r.Context()).Error("Logout failed",
			zap.Error(err),
		)
		sentryutil.CaptureError(err, map[string]interface{}{
			"endpoint": r.URL.Path,
			"method":   r.Method,
			"ip":       ipAddress,
			"user_id":  userID,
		})
		respondError(w, http.StatusInternalServerError, "Logout failed")
		return
	}

	logging.FromContext(r.Context()).Info("User logged out",
		zap.Int("user_id", userID),
	)
	respondJSON(w, http.StatusOK, map[string]string{"message": "Logged out successfully"})
}

// GetCurrentUser returns the current authenticated user with organization_type from their school
func (h *AuthHandler) GetCurrentUser(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		respondError(w, http.StatusUnauthorized, "Not authenticated")
		return
	}

	// Build response with organization_type for label switching (Students vs Customers, etc.)
	resp := map[string]interface{}{
		"id":                user.ID,
		"school_id":         user.SchoolID,
		"user_id":           user.UserID,
		"email":             user.Email,
		"full_name":         user.FullName,
		"role":              user.Role,
		"is_active":         user.IsActive,
		"created_at":        user.CreatedAt,
		"updated_at":        user.UpdatedAt,
		"last_login":        user.LastLogin,
		"organization_type": "school",
		"school_name":       "",
		"school_short_name": "",
		"logo_url":          "",
		"primary_color":     "",
		"secondary_color":   "",
	}
	school, err := h.schoolRepo.GetByID(user.SchoolID)
	if err == nil {
		if school.OrganizationType != "" {
			resp["organization_type"] = school.OrganizationType
		}
		resp["school_name"] = school.Name
		resp["school_short_name"] = school.ShortName
		resp["logo_url"] = school.LogoURL
		resp["primary_color"] = school.PrimaryColor
		resp["secondary_color"] = school.SecondaryColor
	}
	respondJSON(w, http.StatusOK, resp)
}

// ChangePassword handles password change
func (h *AuthHandler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	var req struct {
		OldPassword string `json:"old_password"`
		NewPassword string `json:"new_password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		respondError(w, http.StatusUnauthorized, "Not authenticated")
		return
	}

	// Validate new password (12+ chars, upper, lower, number, special, not common, not containing email)
	if err := validator.ValidatePassword(req.NewPassword, user.Email); err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	ipAddress := middleware.GetClientIP(r)

	if err := h.authService.ChangePassword(user.ID, req.OldPassword, req.NewPassword, ipAddress); err != nil {
		logging.FromContext(r.Context()).Warn("Password change failed",
			zap.Int("user_id", user.ID),
			zap.Error(err),
		)
		sentryutil.CaptureError(err, map[string]interface{}{
			"endpoint": r.URL.Path,
			"method":   r.Method,
			"ip":       ipAddress,
			"user_id":  user.ID,
		})
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	logging.FromContext(r.Context()).Info("Password changed successfully",
		zap.Int("user_id", user.ID),
	)
	respondJSON(w, http.StatusOK, map[string]string{"message": "Password changed successfully. Please login again."})
}

// CreateUser handles user creation (admin only)
func (h *AuthHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
		FullName string `json:"full_name"`
		Role     string `json:"role"`
		SchoolID *int   `json:"school_id,omitempty"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Validate
	if req.Email == "" || req.Password == "" || req.FullName == "" || req.Role == "" {
		respondError(w, http.StatusBadRequest, "All fields are required")
		return
	}

	// Validate password (12+ chars, upper, lower, number, special, not common, not containing email)
	if err := validator.ValidatePassword(req.Password, req.Email); err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	currentUser := middleware.GetUserFromContext(r.Context())
	if currentUser == nil {
		respondError(w, http.StatusUnauthorized, "Not authenticated")
		return
	}

	targetSchoolID := currentUser.SchoolID
	if currentUser.Role == "system_admin" && req.SchoolID != nil && *req.SchoolID > 0 {
		targetSchoolID = *req.SchoolID
	}
	if currentUser.Role != "system_admin" && req.SchoolID != nil && *req.SchoolID != currentUser.SchoolID {
		respondError(w, http.StatusForbidden, "cannot create users outside your school")
		return
	}
	if req.Role == "system_admin" && currentUser.Role != "system_admin" {
		respondError(w, http.StatusForbidden, "only platform admin can create system_admin users")
		return
	}

	ipAddress := middleware.GetClientIP(r)

	newUser, err := h.authService.CreateUser(req.Email, req.Password, req.FullName, req.Role, currentUser.ID, targetSchoolID, ipAddress)
	if err != nil {
		logging.FromContext(r.Context()).Error("User creation failed",
			zap.Error(err),
		)
		sentryutil.CaptureError(err, map[string]interface{}{
			"endpoint": r.URL.Path,
			"method":   r.Method,
			"ip":       ipAddress,
			"admin_id": currentUser.ID,
		})
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	logging.FromContext(r.Context()).Info("User created",
		zap.String("email", newUser.Email),
		zap.String("role", newUser.Role),
		zap.Int("admin_id", currentUser.ID),
	)
	respondJSON(w, http.StatusCreated, newUser)
}

// UpdateUser updates an existing user (system admin globally; admin within own school only)
func (h *AuthHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	currentUser := middleware.GetUserFromContext(r.Context())
	if currentUser == nil {
		respondError(w, http.StatusUnauthorized, "Not authenticated")
		return
	}

	vars := mux.Vars(r)
	userID, err := strconv.Atoi(vars["id"])
	if err != nil || userID <= 0 {
		respondError(w, http.StatusBadRequest, "invalid user id")
		return
	}

	existing, err := h.authService.GetUserByID(userID)
	if err != nil {
		respondError(w, http.StatusNotFound, "user not found")
		return
	}

	if currentUser.Role != "system_admin" && existing.SchoolID != currentUser.SchoolID {
		respondError(w, http.StatusForbidden, "cannot update users outside your school")
		return
	}

	var req struct {
		Email    string `json:"email"`
		FullName string `json:"full_name"`
		Role     string `json:"role"`
		IsActive *bool  `json:"is_active"`
		SchoolID *int   `json:"school_id,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	targetSchoolID := existing.SchoolID
	if req.SchoolID != nil {
		if currentUser.Role != "system_admin" {
			respondError(w, http.StatusForbidden, "only system_admin can change school_id")
			return
		}
		if *req.SchoolID <= 0 {
			respondError(w, http.StatusBadRequest, "invalid school_id")
			return
		}
		targetSchoolID = *req.SchoolID
	}

	targetRole := existing.Role
	if strings.TrimSpace(req.Role) != "" {
		targetRole = strings.TrimSpace(req.Role)
	}
	if targetRole == "system_admin" && currentUser.Role != "system_admin" {
		respondError(w, http.StatusForbidden, "only system_admin can assign system_admin role")
		return
	}

	targetEmail := existing.Email
	if strings.TrimSpace(req.Email) != "" {
		targetEmail = strings.TrimSpace(req.Email)
	}
	targetName := existing.FullName
	if strings.TrimSpace(req.FullName) != "" {
		targetName = strings.TrimSpace(req.FullName)
	}
	targetIsActive := existing.IsActive
	if req.IsActive != nil {
		targetIsActive = *req.IsActive
	}

	existing.Email = targetEmail
	existing.FullName = targetName
	existing.Role = targetRole
	existing.IsActive = targetIsActive
	existing.SchoolID = targetSchoolID

	ipAddress := middleware.GetClientIP(r)
	if err := h.authService.UpdateUser(existing, currentUser.ID, ipAddress); err != nil {
		logging.FromContext(r.Context()).Error("User update failed", zap.Error(err))
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, existing)
}

// ListUsers returns all users for the current user's school (admin only)
func (h *AuthHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		http.Error(w, `{"error":"Unauthorized"}`, http.StatusUnauthorized)
		return
	}

	if user.Role == "system_admin" {
		if schoolIDStr := r.URL.Query().Get("school_id"); schoolIDStr != "" {
			schoolID, err := strconv.Atoi(schoolIDStr)
			if err != nil || schoolID <= 0 {
				respondError(w, http.StatusBadRequest, "invalid school_id")
				return
			}
			users, err := h.authService.ListUsers(schoolID)
			if err != nil {
				logging.FromContext(r.Context()).Error("Failed to list users",
					zap.Error(err),
				)
				sentryutil.CaptureError(err, map[string]interface{}{
					"endpoint":  r.URL.Path,
					"method":    r.Method,
					"school_id": schoolID,
				})
				respondError(w, http.StatusInternalServerError, "Failed to retrieve users")
				return
			}
			respondJSON(w, http.StatusOK, users)
			return
		}

		users, err := h.authService.ListAllUsers()
		if err != nil {
			logging.FromContext(r.Context()).Error("Failed to list users",
				zap.Error(err),
			)
			sentryutil.CaptureError(err, map[string]interface{}{
				"endpoint": r.URL.Path,
				"method":   r.Method,
			})
			respondError(w, http.StatusInternalServerError, "Failed to retrieve users")
			return
		}
		respondJSON(w, http.StatusOK, users)
		return
	}

	if schoolIDStr := r.URL.Query().Get("school_id"); schoolIDStr != "" {
		schoolID, err := strconv.Atoi(schoolIDStr)
		if err != nil || schoolID <= 0 {
			respondError(w, http.StatusBadRequest, "invalid school_id")
			return
		}
		if schoolID != user.SchoolID {
			respondError(w, http.StatusForbidden, "cannot view users outside your school")
			return
		}
	}

	users, err := h.authService.ListUsers(user.SchoolID)
	if err != nil {
		logging.FromContext(r.Context()).Error("Failed to list users",
			zap.Error(err),
		)
		sentryutil.CaptureError(err, map[string]interface{}{
			"endpoint": r.URL.Path,
			"method":   r.Method,
		})
		respondError(w, http.StatusInternalServerError, "Failed to retrieve users")
		return
	}

	respondJSON(w, http.StatusOK, users)
}

// GetAuditLogs returns recent audit logs (admin only)
func (h *AuthHandler) GetAuditLogs(w http.ResponseWriter, r *http.Request) {
	logs, err := h.authService.GetAuditLogs(100) // Last 100 entries
	if err != nil {
		logging.FromContext(r.Context()).Error("Failed to get audit logs",
			zap.Error(err),
		)
		sentryutil.CaptureError(err, map[string]interface{}{
			"endpoint": r.URL.Path,
			"method":   r.Method,
		})
		respondError(w, http.StatusInternalServerError, "Failed to retrieve audit logs")
		return
	}

	respondJSON(w, http.StatusOK, logs)
}

// GetBlockedIPs returns list of currently blocked IPs (admin only)
func (h *AuthHandler) GetBlockedIPs(w http.ResponseWriter, r *http.Request) {
	blockedIPs := h.rateLimiter.GetBlockedIPs()

	var response []map[string]interface{}
	for _, ip := range blockedIPs {
		info := h.rateLimiter.GetAttemptInfo(ip)
		if info != nil {
			response = append(response, map[string]interface{}{
				"ip":            ip,
				"failed_count":  info.Count,
				"first_attempt": info.FirstAttempt,
				"blocked_until": info.BlockedUntil,
				"remaining":     time.Until(info.BlockedUntil).Round(time.Second).String(),
			})
		}
	}

	respondJSON(w, http.StatusOK, response)
}

// UnblockIP manually unblocks an IP address (admin only)
func (h *AuthHandler) UnblockIP(w http.ResponseWriter, r *http.Request) {
	var req struct {
		IP string `json:"ip"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.IP == "" {
		respondError(w, http.StatusBadRequest, "IP address is required")
		return
	}

	h.rateLimiter.UnblockIP(req.IP)

	admin := middleware.GetUserFromContext(r.Context())
	adminEmail := "unknown"
	if admin != nil {
		adminEmail = admin.Email
	}
	adminIP := middleware.GetClientIP(r)

	h.auditRepo.Log("ip_unblocked", adminEmail, adminIP, map[string]interface{}{
		"unblocked_ip": req.IP,
		"unblocked_by": adminEmail,
	})

	respondJSON(w, http.StatusOK, map[string]string{
		"message": "IP unblocked successfully",
		"ip":      req.IP,
	})
}
