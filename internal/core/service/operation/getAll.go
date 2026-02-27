package operationsvc

import (
	"context"
)

type (
	GetAllOutput struct {
		ID       string
		Name     string
		Email    string
		Password string
	}
)

func (s *operation) GetAll(ctx context.Context) ([]GetAllOutput, error) {
	var (
		output []GetAllOutput
	)

	users := s.CoreDB.User.FindAll(ctx)

	for _, user := range users {
		output = append(output, GetAllOutput{
			ID:       user.ID.Hex(),
			Name:     user.Name,
			Email:    user.Email,
			Password: user.Password,
		})
	}

	return output, nil
}
