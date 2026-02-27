package operationhdl

import (
	operationsvc "7solution/internal/core/service/operation"
	"encoding/json"
	"fmt"
	"net/http"
)

func (s *operation) DeleteById(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	ctx := r.Context()
	if err := s.OperationService.DeleteById(ctx, operationsvc.DeleteByIdInput{
		ID: r.URL.Query().Get("id"),
	}); err != nil {
		http.Error(w, fmt.Sprintf("Failed to delete user: %v", err), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"message": "User deleted successfully"})
}
