package app

import (
	"github.com/Abhishek031-bit/go-chat-app/internal/auth"
	"github.com/Abhishek031-bit/go-chat-app/internal/config"
	"github.com/Abhishek031-bit/go-chat-app/internal/database"
	"github.com/Abhishek031-bit/go-chat-app/internal/users"
)

type App struct {
	Config *config.Config

	DB *database.Database

	JWT *auth.JWTManager

	AuthService *auth.Service
	AuthHandler *auth.Handler

	UserSerivce *users.Service
	UserHandler *users.Handler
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

	userService := users.NewService(db)
	userHandler := users.NewHandler(userService)

	return &App{
		Config: cfg,
		DB:     db,
		JWT:    jwtManager,

		AuthService: authService,
		AuthHandler: authHandler,

		UserSerivce: userService,
		UserHandler: userHandler,
	}, nil
}
