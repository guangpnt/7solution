package operationhdl

import (
	"net/http"

	operationsvc "7solution/internal/core/service/operation"
)

type OperationInterface interface {
	Create(http.ResponseWriter, *http.Request)
	DeleteById(http.ResponseWriter, *http.Request)
	GetAll(http.ResponseWriter, *http.Request)
	GetById(http.ResponseWriter, *http.Request)
	Update(http.ResponseWriter, *http.Request)
}

type operation struct {
	OperationService operationsvc.OperationInterface
}

func NewService(operationSvc operationsvc.OperationInterface) OperationInterface {
	return &operation{
		OperationService: operationSvc,
	}
}
