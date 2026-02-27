package operationsvc

import (
	"context"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type (
	GetByIdOutput struct {
		Name     string
		Email    string
		Password string
	}
)

func (s *operation) GetById(ctx context.Context, id string) (GetByIdOutput, error) {
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return GetByIdOutput{}, err
	}
	user, err := s.CoreDB.User.FindOne(ctx, objID)
	if err != nil {
		return GetByIdOutput{}, err
	}

	return GetByIdOutput{
		Name:     user.Name,
		Email:    user.Email,
		Password: user.Password,
	}, nil
}
