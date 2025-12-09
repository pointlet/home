package services

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/example/hateoas-app/internal/database"
	"github.com/markbates/goth"
)

// AuthService handles user authentication and session management.
type AuthService struct {
	queries *database.Queries
}

// NewAuthService creates a new AuthService.
func NewAuthService(queries *database.Queries) *AuthService {
	return &AuthService{
		queries: queries,
	}
}

// FindOrCreateUser finds an existing user by GitHub ID or creates a new one.
// This is called after successful OAuth authentication.
func (s *AuthService) FindOrCreateUser(ctx context.Context, gothUser goth.User) (*database.User, error) {
	// Try to find existing user
	user, err := s.queries.GetUserByGitHubID(ctx, gothUser.UserID)
	if err == nil {
		// User exists - update their profile with latest data from GitHub
		user, err = s.queries.UpdateUser(ctx, database.UpdateUserParams{
			ID:        user.ID,
			Username:  gothUser.NickName,
			Email:     toNullString(gothUser.Email),
			AvatarURL: toNullString(gothUser.AvatarURL),
			Name:      toNullString(gothUser.Name),
		})
		if err != nil {
			return nil, fmt.Errorf("failed to update user: %w", err)
		}
		return &user, nil
	}

	// User doesn't exist - create new one
	user, err = s.queries.CreateUser(ctx, database.CreateUserParams{
		GithubID:  gothUser.UserID,
		Username:  gothUser.NickName,
		Email:     toNullString(gothUser.Email),
		AvatarURL: toNullString(gothUser.AvatarURL),
		Name:      toNullString(gothUser.Name),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return &user, nil
}

// GetUserByID retrieves a user by their database ID.
func (s *AuthService) GetUserByID(ctx context.Context, id int64) (*database.User, error) {
	user, err := s.queries.GetUserByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// toNullString converts a string to sql.NullString.
func toNullString(s string) sql.NullString {
	return sql.NullString{
		String: s,
		Valid:  s != "",
	}
}
