package mapper

import (
	"github.com/Abhishek031-bit/go-chat-app/internal/dto"
	"github.com/Abhishek031-bit/go-chat-app/sqlc"
)

func ToUserResponse(user sqlc.User) dto.UserResponse {
	return dto.UserResponse{
		ID:          user.ID,
		Username:    user.Username,
		Email:       user.Email,
		DisplayName: TextPtr(user.DisplayName),
		Bio:         TextPtr(user.Bio),
		AvatarURL:   TextPtr(user.AvatarUrl),
		IsOnline:    user.IsOnline,
		LastSeen:    TimePtr(user.LastSeen),
		CreatedAt:   TimePtr(user.CreatedAt),
		UpdatedAt:   TimePtr(user.UpdatedAt),
	}
}
