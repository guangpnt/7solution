package operationhdl

import (
	operationsvc "7solution/internal/core/service/operation"
	mock "7solution/internal/core/service/operation/mocks"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetAll(t *testing.T) {
	tests := []struct {
		name                 string
		mockOperationService mock.MockOperationService
		expectedStatus       int
		expectedLen          int
	}{
		{
			name: "Success with data",
			mockOperationService: mock.MockOperationService{
				MockGetAll: func(ctx context.Context) ([]operationsvc.GetAllOutput, error) {
					return []operationsvc.GetAllOutput{
						{ID: "1", Name: "John", Email: "john@example.com"},
						{ID: "2", Name: "Jane", Email: "jane@example.com"},
					}, nil
				},
			},
			expectedStatus: http.StatusOK,
			expectedLen:    2,
		},
		{
			name: "Success with empty data",
			mockOperationService: mock.MockOperationService{
				MockGetAll: func(ctx context.Context) ([]operationsvc.GetAllOutput, error) {
					return nil, nil
				},
			},
			expectedStatus: http.StatusOK,
			expectedLen:    0,
		},
		{
			name: "ServiceError",
			mockOperationService: mock.MockOperationService{
				MockGetAll: func(ctx context.Context) ([]operationsvc.GetAllOutput, error) {
					return nil, errors.New("database error")
				},
			},
			expectedStatus: http.StatusInternalServerError,
			expectedLen:    0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := &operation{OperationService: &tt.mockOperationService}

			req := httptest.NewRequest("GET", "/list", nil)
			w := httptest.NewRecorder()

			handler.GetAll(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("expected status %d, got %d", tt.expectedStatus, w.Code)
			}

			if tt.expectedStatus == http.StatusOK {
				var response []map[string]interface{}
				json.NewDecoder(w.Body).Decode(&response)
				if len(response) != tt.expectedLen {
					t.Errorf("expected %d items, got %d", tt.expectedLen, len(response))
				}
			}
		})
	}
}
