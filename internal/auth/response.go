package auth

import "github.com/Abhishek031-bit/go-chat-app/sqlc"

type AuthResponse struct {
	Token string    `json:"token"`
	User  sqlc.User `json:"user"`
}
