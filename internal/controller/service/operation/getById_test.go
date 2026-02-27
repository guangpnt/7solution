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

func TestGetById(t *testing.T) {
	tests := []struct {
		name                 string
		id                   string
		mockOperationService mock.MockOperationService
		expectedStatus       int
		expectedName         string
		expectedEmail        string
	}{
		{
			name: "Success",
			id:   "123",
			mockOperationService: mock.MockOperationService{
				MockGetById: func(ctx context.Context, id string) (operationsvc.GetByIdOutput, error) {
					return operationsvc.GetByIdOutput{
						Name:  "John Doe",
						Email: "john@example.com",
					}, nil
				},
			},
			expectedStatus: http.StatusOK,
			expectedName:   "John Doe",
			expectedEmail:  "john@example.com",
		},
		{
			name: "ServiceError",
			id:   "invalid",
			mockOperationService: mock.MockOperationService{
				MockGetById: func(ctx context.Context, id string) (operationsvc.GetByIdOutput, error) {
					return operationsvc.GetByIdOutput{}, errors.New("user not found")
				},
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := &operation{OperationService: &tt.mockOperationService}

			q := url.Values{}
			q.Add("id", tt.id)
			req := httptest.NewRequest("GET", "/user?"+q.Encode(), nil)
			w := httptest.NewRecorder()

			handler.GetById(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("expected status %d, got %d", tt.expectedStatus, w.Code)
			}

			if tt.expectedStatus == http.StatusOK {
				var response GetByIdResponse
				json.NewDecoder(w.Body).Decode(&response)
				if response.Name != tt.expectedName {
					t.Errorf("expected name '%s', got '%s'", tt.expectedName, response.Name)
				}
				if response.Email != tt.expectedEmail {
					t.Errorf("expected email '%s', got '%s'", tt.expectedEmail, response.Email)
				}
			}
		})
	}
}
