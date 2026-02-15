package validator

import (
	"regexp"
	"strings"
)

// MinLength is the minimum password length required
const MinLength = 12

// ValidatePassword validates password complexity and returns user-friendly error messages.
// email is used to reject passwords containing the user's email (e.g., CreateUser, ChangePassword).
func ValidatePassword(password, email string) error {
	if len(password) < MinLength {
		return ErrPasswordTooShort
	}

	if !hasUppercase(password) {
		return ErrPasswordNoUppercase
	}

	if !hasLowercase(password) {
		return ErrPasswordNoLowercase
	}

	if !hasNumber(password) {
		return ErrPasswordNoNumber
	}

	if !hasSpecialChar(password) {
		return ErrPasswordNoSpecial
	}

	if IsCommonPassword(password) {
		return ErrPasswordCommon
	}

	if email != "" && containsEmail(password, email) {
		return ErrPasswordContainsEmail
	}

	return nil
}

func hasUppercase(s string) bool {
	return regexp.MustCompile(`[A-Z]`).MatchString(s)
}

func hasLowercase(s string) bool {
	return regexp.MustCompile(`[a-z]`).MatchString(s)
}

func hasNumber(s string) bool {
	return regexp.MustCompile(`[0-9]`).MatchString(s)
}

func hasSpecialChar(s string) bool {
	return regexp.MustCompile(`[!@#$%^&*()_+\-=\[\]{};':"\\|,.<>/?~]`).MatchString(s)
}

func containsEmail(password, email string) bool {
	passLower := strings.ToLower(password)
	emailLower := strings.ToLower(email)
	// Reject if password contains full email
	if strings.Contains(passLower, emailLower) {
		return true
	}
	// Reject if password contains local part (before @)
	if idx := strings.Index(emailLower, "@"); idx > 0 {
		localPart := emailLower[:idx]
		if len(localPart) >= 4 && strings.Contains(passLower, localPart) {
			return true
		}
	}
	return false
}
