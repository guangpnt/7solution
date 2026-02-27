package mock

import (
	"context"

	usersvc "7solution/internal/core/service/user"
)

type MockUserService struct {
	MockRegister func(ctx context.Context, input usersvc.RegisterInput) (usersvc.RegisterOutput, error)
}

func (m *MockUserService) Register(ctx context.Context, input usersvc.RegisterInput) (usersvc.RegisterOutput, error) {
	return m.MockRegister(ctx, input)
}
