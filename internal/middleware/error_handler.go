package middleware

import (
	"errors"

	"github.com/Abhishek031-bit/go-chat-app/internal/errs"
	"github.com/Abhishek031-bit/go-chat-app/internal/response"
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/gofiber/fiber/v3"
)

func ErrorHandler(c fiber.Ctx, err error) error {
	if fiberErr, ok := errors.AsType[*fiber.Error](err); ok {
		return c.Status(fiberErr.Code).JSON(response.ErrorResponse{
			Error: response.Error{
				Code:    "BAD_REQUEST",
				Message: fiberErr.Message,
			},
		})
	}

	if validationErr, ok := errors.AsType[validation.Errors](err); ok {
		return c.Status(fiber.StatusBadRequest).JSON(response.ErrorResponse{
			Error: response.Error{
				Code:    "VALIDATION_ERROR",
				Message: validationErr.Error(),
			},
		})
	}

	if appErr, ok := errors.AsType[*errs.AppError](err); ok {
		return c.Status(appErr.Status).JSON(response.ErrorResponse{Error: response.Error{Code: appErr.Code, Message: appErr.Message}})
	}

	return c.Status(fiber.StatusInternalServerError).JSON(response.ErrorResponse{
		Error: response.Error{
			Code:    "INTERNAL_SERVER_ERROR",
			Message: "internal server error",
		},
	})
}
