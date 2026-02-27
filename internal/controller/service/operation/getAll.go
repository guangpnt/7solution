package operationhdl

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type (
	GetAllResponse struct {
		ID       string `json:"id"`
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}
)

func (s *operation) GetAll(w http.ResponseWriter, r *http.Request) {
	var (
		res []GetAllResponse
	)

	w.Header().Set("Content-Type", "application/json")

	ctx := r.Context()
	output, err := s.OperationService.GetAll(ctx)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to get users: %v", err), http.StatusInternalServerError)
		return
	}

	if output == nil {
		res = []GetAllResponse{}
	} else {
		for _, user := range output {
			res = append(res, GetAllResponse{
				ID:       user.ID,
				Name:     user.Name,
				Email:    user.Email,
				Password: user.Password,
			})
		}
	}

	json.NewEncoder(w).Encode(res)
}
