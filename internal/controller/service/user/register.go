package userhdl

import (
	usersvc "7solution/internal/core/service/user"
	"encoding/json"
	"fmt"
	"net/http"
)

type (
	RegisterRequest struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	RegisterResponse struct {
		ID    string `json:"id"`
		Token string `json:"token"`
	}
)

func (s *user) Register(w http.ResponseWriter, r *http.Request) {
	var (
		req RegisterRequest
		res RegisterResponse
	)

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"Failed to decode request body"}`, http.StatusBadRequest)
		return
	}

	ctx := r.Context()
	out, err := s.UserService.Register(ctx, usersvc.RegisterInput{
		Name:     req.Name,
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		http.Error(w, fmt.Sprintf("Error registering user: %v", err), http.StatusInternalServerError)
		return
	}

	res.ID = out.ID
	res.Token = out.Token

	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "User registered successfully",
		"id":      out.ID,
		"token":   out.Token,
	})
}
