package mock

import (
	entities "7solution/internal/core/entities/db"
	"context"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type MockUserCollection struct {
	MockCreate    func(ctx context.Context, user entities.User) (string, error)
	MockFindOne   func(ctx context.Context, objID primitive.ObjectID) (entities.User, error)
	MockFindAll   func(ctx context.Context) []entities.User
	MockDeleteOne func(ctx context.Context, id string) error
	MockUpdate    func(ctx context.Context, user entities.User) error
	MockCount     func(ctx context.Context) (int64, error)
}

func (m *MockUserCollection) Create(ctx context.Context, user entities.User) (string, error) {
	return m.MockCreate(ctx, user)
}

func (m *MockUserCollection) FindOne(ctx context.Context, objID primitive.ObjectID) (entities.User, error) {
	return m.MockFindOne(ctx, objID)
}

func (m *MockUserCollection) FindAll(ctx context.Context) []entities.User {
	return m.MockFindAll(ctx)
}

func (m *MockUserCollection) DeleteOne(ctx context.Context, id string) error {
	return m.MockDeleteOne(ctx, id)
}

func (m *MockUserCollection) Update(ctx context.Context, user entities.User) error {
	return m.MockUpdate(ctx, user)
}

func (m *MockUserCollection) Count(ctx context.Context) (int64, error) {
	return m.MockCount(ctx)
}
