package operationsvc

import (
	entities "7solution/internal/core/entities/db"
	"context"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type (
	UpdateInput struct {
		ID       string
		Name     string
		Email    string
		Password string
	}
)

func (s *operation) Update(ctx context.Context, input UpdateInput) error {
	objID, err := primitive.ObjectIDFromHex(input.ID)
	if err != nil {
		return err
	}

	return s.CoreDB.User.Update(ctx, entities.User{
		ID:       objID,
		Name:     input.Name,
		Email:    input.Email,
		Password: input.Password,
	})
}
