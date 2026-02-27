package usersvc

import (
	entities "7solution/internal/core/entities/db"
	"7solution/internal/core/service/util"
	"context"
	"time"
)

type (
	RegisterInput struct {
		Name     string
		Email    string
		Password string
	}

	RegisterOutput struct {
		ID    string
		Token string
	}
)

func (s *user) Register(ctx context.Context, input RegisterInput) (RegisterOutput, error) {
	id, err := s.CoreDB.User.Create(ctx, entities.User{
		Name:      input.Name,
		Email:     input.Email,
		Password:  input.Password,
		CreatedAt: time.Now(),
	})
	if err != nil {
		return RegisterOutput{}, err
	}

	token, err := util.GenerateToken(id, 1) // Generate a token valid for 24 hours
	if err != nil {
		return RegisterOutput{}, err
	}

	return RegisterOutput{ID: id, Token: token}, nil
}
