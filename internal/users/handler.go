package users

import (
	"github.com/Abhishek031-bit/go-chat-app/internal/middleware"
	"github.com/Abhishek031-bit/go-chat-app/internal/response"
	"github.com/gofiber/fiber/v3"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) Me(c fiber.Ctx) error {
	auth := middleware.User(c)

	user, err := h.service.Me(c.Context(), auth.UserID)
	if err != nil {
		return err
	}
	return c.JSON(response.Success(user))
}
