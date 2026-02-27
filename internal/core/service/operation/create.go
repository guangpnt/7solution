package operationsvc

import (
	entities "7solution/internal/core/entities/db"
	"context"
	"time"
)

type (
	CreateInput struct {
		Name     string
		Email    string
		Password string
	}
)

func (s *operation) Create(ctx context.Context, input CreateInput) error {
	if _, err := s.CoreDB.User.Create(ctx, entities.User{
		Name:      input.Name,
		Email:     input.Email,
		Password:  input.Password,
		CreatedAt: time.Now(),
	}); err != nil {
		return err
	}

	return nil
}
