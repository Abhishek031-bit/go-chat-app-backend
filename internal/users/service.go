package users

import "github.com/Abhishek031-bit/go-chat-app/internal/database"

type Service struct {
	db *database.Database
}

func NewService(db *database.Database) *Service {
	return &Service{db: db}
}
