package operationhdl

import (
	operationsvc "7solution/internal/core/service/operation"
	mock "7solution/internal/core/service/operation/mocks"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCreate(t *testing.T) {
	tests := []struct {
		name                 string
		payload              interface{}
		mockOperationService mock.MockOperationService
		expectedStatus       int
		shouldHaveMsg        bool
	}{
		{
			name: "Success",
			payload: CreateRequest{
				Name:     "John Doe",
				Email:    "john@example.com",
				Password: "password123",
			},
			mockOperationService: mock.MockOperationService{
				MockCreate: func(ctx context.Context, input operationsvc.CreateInput) error {
					return nil
				},
			},
			expectedStatus: http.StatusOK,
			shouldHaveMsg:  true,
		},
		{
			name:                 "InvalidJSON",
			payload:              "invalid json",
			mockOperationService: mock.MockOperationService{},
			expectedStatus:       http.StatusBadRequest,
			shouldHaveMsg:        false,
		},
		{
			name: "ServiceError",
			payload: CreateRequest{
				Name:     "John Doe",
				Email:    "john@example.com",
				Password: "password123",
			},
			mockOperationService: mock.MockOperationService{
				MockCreate: func(ctx context.Context, input operationsvc.CreateInput) error {
					return errors.New("database error")
				},
			},
			expectedStatus: http.StatusInternalServerError,
			shouldHaveMsg:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := &operation{OperationService: &tt.mockOperationService}

			var body []byte
			if str, ok := tt.payload.(string); ok {
				body = []byte(str)
			} else {
				body, _ = json.Marshal(tt.payload)
			}

			req := httptest.NewRequest("POST", "/create", bytes.NewReader(body))
			w := httptest.NewRecorder()

			handler.Create(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("expected status %d, got %d", tt.expectedStatus, w.Code)
			}

			if tt.shouldHaveMsg {
				var response map[string]interface{}
				json.NewDecoder(w.Body).Decode(&response)
				if response["message"] != "User created successfully" {
					t.Errorf("unexpected message: %v", response["message"])
				}
			}
		})
	}
}
