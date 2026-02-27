package operationhdl

import (
	operationsvc "7solution/internal/core/service/operation"
	"encoding/json"
	"fmt"
	"net/http"
)

type (
	UpdateRequest struct {
		ID       string
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}
)

func (s *operation) Update(w http.ResponseWriter, r *http.Request) {
	var (
		req UpdateRequest
	)

	w.Header().Set("Content-Type", "application/json")

	req.ID = r.URL.Query().Get("id")
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"Failed to decode request body"}`, http.StatusBadRequest)
		return
	}

	ctx := r.Context()
	if err := s.OperationService.Update(ctx, operationsvc.UpdateInput{
		ID:       req.ID,
		Name:     req.Name,
		Email:    req.Email,
		Password: req.Password,
	}); err != nil {
		http.Error(w, fmt.Sprintf("Failed to update user: %v", err), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"message": "User updated successfully"})
}
