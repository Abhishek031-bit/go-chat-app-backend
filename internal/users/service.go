package users

import (
	"context"

	"github.com/Abhishek031-bit/go-chat-app/internal/database"
	"github.com/Abhishek031-bit/go-chat-app/internal/dto"
	"github.com/Abhishek031-bit/go-chat-app/internal/mapper"
	"github.com/google/uuid"
)

type Service struct {
	db *database.Database
}

func NewService(db *database.Database) *Service {
	return &Service{db: db}
}

func (s *Service) Me(ctx context.Context, userID uuid.UUID) (*dto.UserResponse, error) {
	user, err := s.db.Queries.GetUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	resp := mapper.ToUserResponse(user)
	return &resp, nil
}
