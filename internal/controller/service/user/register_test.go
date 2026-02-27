package userhdl

import (
	usersvc "7solution/internal/core/service/user"
	mock "7solution/internal/core/service/user/mocks"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRegister(t *testing.T) {
	tests := []struct {
		name            string
		payload         interface{}
		mockUserService mock.MockUserService
		expectedStatus  int
		expectedID      string
		expectedToken   string
		shouldHaveID    bool
		shouldHaveMsg   bool
	}{
		{
			name: "Success",
			payload: RegisterRequest{
				Name:     "John Doe",
				Email:    "john@example.com",
				Password: "password123",
			},
			mockUserService: mock.MockUserService{
				MockRegister: func(ctx context.Context, input usersvc.RegisterInput) (usersvc.RegisterOutput, error) {
					return usersvc.RegisterOutput{
						ID:    "123",
						Token: "token123",
					}, nil
				},
			},
			expectedStatus: http.StatusOK,
			expectedID:     "123",
			expectedToken:  "token123",
			shouldHaveID:   true,
			shouldHaveMsg:  true,
		},
		{
			name:            "InvalidJSON",
			payload:         "invalid json",
			mockUserService: mock.MockUserService{},
			expectedStatus:  http.StatusBadRequest,
			shouldHaveID:    false,
			shouldHaveMsg:   false,
		},
		{
			name: "ServiceError",
			payload: RegisterRequest{
				Name:     "John Doe",
				Email:    "john@example.com",
				Password: "password123",
			},
			mockUserService: mock.MockUserService{
				MockRegister: func(ctx context.Context, input usersvc.RegisterInput) (usersvc.RegisterOutput, error) {
					return usersvc.RegisterOutput{}, errors.New("database error")
				},
			},
			expectedStatus: http.StatusInternalServerError,
			shouldHaveID:   false,
			shouldHaveMsg:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := &user{UserService: &tt.mockUserService}

			var body []byte
			if str, ok := tt.payload.(string); ok {
				body = []byte(str)
			} else {
				body, _ = json.Marshal(tt.payload)
			}

			req := httptest.NewRequest("POST", "/register", bytes.NewReader(body))
			w := httptest.NewRecorder()

			handler.Register(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("expected status %d, got %d", tt.expectedStatus, w.Code)
			}

			if tt.shouldHaveID || tt.shouldHaveMsg {
				var response map[string]interface{}
				json.NewDecoder(w.Body).Decode(&response)

				if tt.shouldHaveMsg && response["message"] != "User registered successfully" {
					t.Errorf("unexpected message: %v", response["message"])
				}
				if tt.shouldHaveID && response["id"] != tt.expectedID {
					t.Errorf("expected id '%s', got %v", tt.expectedID, response["id"])
				}
				if tt.shouldHaveID && response["token"] != tt.expectedToken {
					t.Errorf("expected token '%s', got %v", tt.expectedToken, response["token"])
				}
			}
		})
	}
}
