package middleware

import (
	"strings"

	"github.com/Abhishek031-bit/go-chat-app/internal/auth"
	"github.com/Abhishek031-bit/go-chat-app/internal/errs"
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

const UserIDKey = "userID"

func Auth(jwt *auth.JWTManager) fiber.Handler {
	return func(c fiber.Ctx) error {
		header := c.Get("Authorization")
		if header == "" {
			return errs.ErrUnauthorized
		}
		const prefix = "Bearer "
		if !strings.HasPrefix(header, prefix) {
			return errs.ErrUnauthorized
		}
		token := strings.TrimPrefix(header, prefix)
		claims, err := jwt.Parse(token)
		if err != nil {
			return errs.ErrUnauthorized
		}
		userID, err := uuid.Parse(claims.Subject)
		if err != nil {
			return errs.ErrUnauthorized
		}
		c.Locals(UserIDKey, AuthContext{
			UserID: userID,
		})
		return c.Next()
	}
}
