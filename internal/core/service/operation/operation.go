package operationsvc

import (
	db "7solution/internal/database"
	"context"
)

type OperationInterface interface {
	Create(ctx context.Context, input CreateInput) error
	DeleteById(ctx context.Context, input DeleteByIdInput) error
	GetAll(ctx context.Context) ([]GetAllOutput, error)
	GetById(ctx context.Context, id string) (GetByIdOutput, error)
	Update(ctx context.Context, input UpdateInput) error
}

type operation struct {
	CoreDB db.CoreDB
}

func NewService(coreDB db.CoreDB) OperationInterface {
	return &operation{
		CoreDB: coreDB,
	}
}
