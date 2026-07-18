package middleware

import (
	"github.com/gofiber/fiber/v3"
)

func User(c fiber.Ctx) AuthContext {
	return c.Locals(UserIDKey).(AuthContext)
}
