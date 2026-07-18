package app

import (
	"github.com/Abhishek031-bit/go-chat-app/internal/auth"
	"github.com/Abhishek031-bit/go-chat-app/internal/config"
	"github.com/Abhishek031-bit/go-chat-app/internal/database"
)

type App struct {
	Config *config.Config

	DB *database.Database

	JWT *auth.JWTManager

	AuthService *auth.Service
	AuthHandler *auth.Handler
}

func New(cfg *config.Config) (*App, error) {
	if err := database.RunMigrations(cfg.DatabaseURL()); err != nil {
		return nil, err
	}
	db, err := database.New(cfg.DatabaseURL())
	if err != nil {
		return nil, err
	}
	jwtManager := auth.NewJWTManager(cfg.JWTSecret)
	authService := auth.NewService(db, jwtManager)
	authHandler := auth.NewHandler(authService)
	return &App{
		Config:      cfg,
		DB:          db,
		AuthService: authService,
		AuthHandler: authHandler,
	}, nil
}
