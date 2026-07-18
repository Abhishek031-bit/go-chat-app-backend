package middleware

import "github.com/google/uuid"

type AuthContext struct {
	UserID uuid.UUID
}
