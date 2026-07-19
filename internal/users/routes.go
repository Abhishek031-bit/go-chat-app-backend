package users

import (
	"github.com/Abhishek031-bit/go-chat-app/internal/auth"
	"github.com/Abhishek031-bit/go-chat-app/internal/middleware"
	"github.com/gofiber/fiber/v3"
)

func RegisterRoutes(app fiber.Router, handler *Handler, jwt *auth.JWTManager) {
	users := app.Group("/users")

	users.Use(middleware.Auth(jwt))
	users.Get("/me", handler.Me)
}
