package mock

import (
	operationsvc "7solution/internal/core/service/operation"
	"context"
)

type MockOperationService struct {
	MockCreate     func(ctx context.Context, input operationsvc.CreateInput) error
	MockDeleteById func(ctx context.Context, input operationsvc.DeleteByIdInput) error
	MockGetAll     func(ctx context.Context) ([]operationsvc.GetAllOutput, error)
	MockGetById    func(ctx context.Context, id string) (operationsvc.GetByIdOutput, error)
	MockUpdate     func(ctx context.Context, input operationsvc.UpdateInput) error
}

func (m *MockOperationService) Create(ctx context.Context, input operationsvc.CreateInput) error {
	return m.MockCreate(ctx, input)
}

func (m *MockOperationService) DeleteById(ctx context.Context, input operationsvc.DeleteByIdInput) error {
	return m.MockDeleteById(ctx, input)
}

func (m *MockOperationService) GetAll(ctx context.Context) ([]operationsvc.GetAllOutput, error) {
	return m.MockGetAll(ctx)
}

func (m *MockOperationService) GetById(ctx context.Context, id string) (operationsvc.GetByIdOutput, error) {
	return m.MockGetById(ctx, id)
}

func (m *MockOperationService) Update(ctx context.Context, input operationsvc.UpdateInput) error {
	return m.MockUpdate(ctx, input)
}
