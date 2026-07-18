package errs

import (
	"github.com/gofiber/fiber/v3"
)

var (
	ErrEmailTaken         = &AppError{Code: "EMAIL_TAKEN", Message: "Email is already registered", Status: fiber.StatusConflict}
	ErrUsernameTaken      = &AppError{Code: "USERNAME_TAKEN", Message: "Username is already taken", Status: fiber.StatusConflict}
	ErrInvalidCredentials = &AppError{Code: "INVALID_CREDENTIALS", Message: "Invalid email or password", Status: fiber.StatusUnauthorized}
	ErrUnauthorized       = &AppError{Code: "UNAUTHORIZED", Message: "Unauthorized", Status: fiber.StatusUnauthorized}
	ErrForbidden          = &AppError{Code: "FORBIDDEN", Message: "Forbidden", Status: fiber.StatusForbidden}
	ErrNotFound           = &AppError{Code: "NOT_FOUND", Message: "Not found", Status: fiber.StatusNotFound}
)
