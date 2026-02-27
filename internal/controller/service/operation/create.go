package operationhdl

import (
	operationsvc "7solution/internal/core/service/operation"
	"encoding/json"
	"fmt"
	"net/http"
)

type (
	CreateRequest struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}
)

func (s *operation) Create(w http.ResponseWriter, r *http.Request) {
	var (
		req CreateRequest
	)

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"Failed to decode request body"}`, http.StatusBadRequest)
		return
	}

	ctx := r.Context()
	if err := s.OperationService.Create(ctx, operationsvc.CreateInput{
		Name:     req.Name,
		Email:    req.Email,
		Password: req.Password,
	}); err != nil {
		http.Error(w, fmt.Sprintf("Failed to create user: %v", err), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"message": "User created successfully"})
}
