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
	"net/url"
	"testing"
)

func TestUpdate(t *testing.T) {
	tests := []struct {
		name                 string
		id                   string
		payload              interface{}
		mockOperationService mock.MockOperationService
		expectedStatus       int
		shouldHaveMsg        bool
	}{
		{
			name: "Success",
			id:   "123",
			payload: UpdateRequest{
				Name:  "Jane Doe",
				Email: "jane@example.com",
			},
			mockOperationService: mock.MockOperationService{
				MockUpdate: func(ctx context.Context, input operationsvc.UpdateInput) error {
					return nil
				},
			},
			expectedStatus: http.StatusOK,
			shouldHaveMsg:  true,
		},
		{
			name:                 "InvalidJSON",
			id:                   "123",
			payload:              "invalid json",
			mockOperationService: mock.MockOperationService{},
			expectedStatus:       http.StatusBadRequest,
			shouldHaveMsg:        false,
		},
		{
			name: "ServiceError",
			id:   "123",
			payload: UpdateRequest{
				Name:  "Jane Doe",
				Email: "jane@example.com",
			},
			mockOperationService: mock.MockOperationService{
				MockUpdate: func(ctx context.Context, input operationsvc.UpdateInput) error {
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

			q := url.Values{}
			q.Add("id", tt.id)
			req := httptest.NewRequest("PUT", "/user?"+q.Encode(), bytes.NewReader(body))
			w := httptest.NewRecorder()

			handler.Update(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("expected status %d, got %d", tt.expectedStatus, w.Code)
			}

			if tt.shouldHaveMsg {
				var response map[string]interface{}
				json.NewDecoder(w.Body).Decode(&response)
				if response["message"] != "User updated successfully" {
					t.Errorf("unexpected message: %v", response["message"])
				}
			}
		})
	}
}
