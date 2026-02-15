package validator

import "errors"

var (
	ErrPasswordTooShort      = errors.New("Password must be at least 12 characters")
	ErrPasswordNoUppercase   = errors.New("Password must contain at least one uppercase letter")
	ErrPasswordNoLowercase   = errors.New("Password must contain at least one lowercase letter")
	ErrPasswordNoNumber      = errors.New("Password must contain at least one number")
	ErrPasswordNoSpecial     = errors.New("Password must contain at least one special character (!@#$%^&* etc.)")
	ErrPasswordCommon        = errors.New("Password is too common. Choose a stronger, unique password")
	ErrPasswordContainsEmail = errors.New("Password cannot contain your email address")
)
