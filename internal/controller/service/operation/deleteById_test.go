package operationhdl

import (
	operationsvc "7solution/internal/core/service/operation"
	mock "7solution/internal/core/service/operation/mocks"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestDeleteById(t *testing.T) {
	tests := []struct {
		name                 string
		id                   string
		mockOperationService mock.MockOperationService
		expectedStatus       int
		shouldHaveMsg        bool
	}{
		{
			name: "Success",
			id:   "123",
			mockOperationService: mock.MockOperationService{
				MockDeleteById: func(ctx context.Context, input operationsvc.DeleteByIdInput) error {
					return nil
				},
			},
			expectedStatus: http.StatusOK,
			shouldHaveMsg:  true,
		},
		{
			name: "ServiceError",
			id:   "invalid",
			mockOperationService: mock.MockOperationService{
				MockDeleteById: func(ctx context.Context, input operationsvc.DeleteByIdInput) error {
					return errors.New("user not found")
				},
			},
			expectedStatus: http.StatusInternalServerError,
			shouldHaveMsg:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := &operation{OperationService: &tt.mockOperationService}

			q := url.Values{}
			q.Add("id", tt.id)
			req := httptest.NewRequest("DELETE", "/user?"+q.Encode(), nil)
			w := httptest.NewRecorder()

			handler.DeleteById(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("expected status %d, got %d", tt.expectedStatus, w.Code)
			}

			if tt.shouldHaveMsg {
				var response map[string]interface{}
				json.NewDecoder(w.Body).Decode(&response)
				if response["message"] != "User deleted successfully" {
					t.Errorf("unexpected message: %v", response["message"])
				}
			}
		})
	}
}
