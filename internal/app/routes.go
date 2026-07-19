package app

import (
	"github.com/Abhishek031-bit/go-chat-app/internal/auth"
	"github.com/Abhishek031-bit/go-chat-app/internal/users"
	"github.com/gofiber/fiber/v3"
)

func (a *App) RegisterRoutes(app *fiber.App) {
	api := app.Group("/api")
	v1 := api.Group("/v1")
	auth.RegisterRoutes(v1, a.AuthHandler)
	users.RegisterRoutes(v1, a.UserHandler, a.JWT)
}
