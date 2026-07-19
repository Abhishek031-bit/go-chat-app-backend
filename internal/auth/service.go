package auth

import (
	"context"
	"errors"

	"github.com/Abhishek031-bit/go-chat-app/internal/database"
	"github.com/Abhishek031-bit/go-chat-app/internal/errs"
	"github.com/Abhishek031-bit/go-chat-app/sqlc"
	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type Service struct {
	db  *database.Database
	jwt *JWTManager
}

func NewService(db *database.Database, jwt *JWTManager) *Service {
	return &Service{
		db:  db,
		jwt: jwt,
	}
}

func (s *Service) Register(ctx context.Context, req RegisterRequest) (*AuthResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}

	hashedPassword, err := HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	user, err := s.db.Queries.CreateUser(ctx, sqlc.CreateUserParams{Username: req.Username, Email: req.Email, PasswordHash: hashedPassword})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == pgerrcode.UniqueViolation {
			switch pgErr.ConstraintName {
			case "users_username_key":
				return nil, errs.ErrUsernameTaken
			case "users_email_key":
				return nil, errs.ErrEmailTaken
			}
		}
		return nil, err
	}

	token, err := s.jwt.Generate(user.ID)
	if err != nil {
		return nil, err
	}

	return &AuthResponse{Token: token, User: user}, nil
}

func (s *Service) Login(ctx context.Context, req LoginRequest) (*AuthResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}

	user, err := s.db.Queries.GetUserByEmail(ctx, req.Email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.ErrInvalidCredentials
		}
		return nil, err
	}

	if err := ComparePassword(user.PasswordHash, req.Password); err != nil {
		return nil, errs.ErrInvalidCredentials
	}
	token, err := s.jwt.Generate(user.ID)
	if err != nil {
		return nil, err
	}

	return &AuthResponse{Token: token, User: user}, nil
}
