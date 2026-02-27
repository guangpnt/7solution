package operationsvc

import (
	entities "7solution/internal/core/entities/db"
	db "7solution/internal/database"
	mock "7solution/internal/database/collection/mocks"
	"context"
	"fmt"
	"testing"
)

func TestCreate(t *testing.T) {
	tests := []struct {
		name               string
		input              CreateInput
		mockUserCollection mock.MockUserCollection
		wantErr            bool
	}{
		{
			name: "Success",
			input: CreateInput{
				Name:  "Alice",
				Email: "alice@example.com",
			},
			mockUserCollection: mock.MockUserCollection{
				MockCreate: func(ctx context.Context, user entities.User) (string, error) {
					return "user-id", nil
				},
			},
		},
		{
			name: "Error",
			input: CreateInput{
				Name:  "Alice",
				Email: "alice@example.com",
			},
			mockUserCollection: mock.MockUserCollection{
				MockCreate: func(ctx context.Context, user entities.User) (string, error) {
					return "", fmt.Errorf("mock error")
				},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewService(db.CoreDB{
				User: &tt.mockUserCollection,
			})
			err := s.Create(context.Background(), tt.input)

			if (err != nil) != tt.wantErr {
				t.Errorf("Create() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
