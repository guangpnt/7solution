package usersvc

import (
	db "7solution/internal/database"
	"context"
)

type UserInterface interface {
	Register(ctx context.Context, input RegisterInput) (RegisterOutput, error)
}

type user struct {
	CoreDB db.CoreDB
}

func NewService(coreDB db.CoreDB) UserInterface {
	return &user{
		CoreDB: coreDB,
	}
}
