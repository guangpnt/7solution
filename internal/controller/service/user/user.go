package userhdl

import (
	usersvc "7solution/internal/core/service/user"
	"net/http"
)

type UserInterface interface {
	Register(http.ResponseWriter, *http.Request)
}

type user struct {
	UserService usersvc.UserInterface
}

func NewService(userSvc usersvc.UserInterface) UserInterface {
	return &user{
		UserService: userSvc,
	}
}
