package users

import "github.com/Abhishek031-bit/go-chat-app/sqlc"

func toResponse(user sqlc.User) UserResponse {
	return UserResponse{
		ID:          user.ID,
		Username:    user.Username,
		DisplayName: &user.DisplayName.String,
		IsOnline:    user.IsOnline,
		Bio:         &user.Bio.String,
		AvatarURL:   &user.AvatarUrl.String,
		LastSeen:    &user.LastSeen.Time,
	}
}
