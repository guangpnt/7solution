package operationhdl

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type (
	GetByIdResponse struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}
)

func (s *operation) GetById(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	ctx := r.Context()
	output, err := s.OperationService.GetById(ctx, r.URL.Query().Get("id"))
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to get user: %v", err), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(GetByIdResponse{
		Name:     output.Name,
		Email:    output.Email,
		Password: output.Password,
	})
}
