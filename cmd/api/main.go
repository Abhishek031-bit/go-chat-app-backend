package main

import (
	"log"

	"github.com/Abhishek031-bit/go-chat-app/internal/app"
	"github.com/Abhishek031-bit/go-chat-app/internal/config"
	"github.com/Abhishek031-bit/go-chat-app/internal/middleware"
	"github.com/bytedance/sonic"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/logger"
	"github.com/joho/godotenv"
)

func init() {
	godotenv.Load()
}

func main() {
	cfg := config.Load()

	application, err := app.New(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer application.DB.Close()
	fiberApp := fiber.New(fiber.Config{
		JSONEncoder:  sonic.Marshal,
		JSONDecoder:  sonic.Unmarshal,
		ErrorHandler: middleware.ErrorHandler,
	})
	fiberApp.Use(logger.New())
	application.RegisterRoutes(fiberApp)
	log.Fatal(fiberApp.Listen(":" + cfg.AppPort))
}
