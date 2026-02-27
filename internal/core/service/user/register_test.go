package usersvc

import (
	entities "7solution/internal/core/entities/db"
	db "7solution/internal/database"
	mock "7solution/internal/database/collection/mocks"
	"context"
	"fmt"
	"testing"
)

func TestRegister(t *testing.T) {
	tests := []struct {
		name               string
		input              RegisterInput
		output             RegisterOutput
		mockUserCollection mock.MockUserCollection
		wantErr            bool
	}{
		{
			name: "Successful registration",
			input: RegisterInput{
				Name:     "John Doe",
				Email:    "john.doe@example.com",
				Password: "securepassword",
			},
			output: RegisterOutput{
				ID: "mocked_user_id",
			},
			mockUserCollection: mock.MockUserCollection{
				MockCreate: func(ctx context.Context, user entities.User) (string, error) {
					return "mocked_user_id", nil
				},
			},
		},
		{
			name: "Error registration",
			input: RegisterInput{
				Name:     "John Doe",
				Email:    "john.doe@example.com",
				Password: "securepassword",
			},
			output: RegisterOutput{},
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
			got, err := s.Register(context.Background(), tt.input)

			// Check error handling
			if (err != nil) != tt.wantErr {
				t.Errorf("Register() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			// Check output correctness
			if got.ID != tt.output.ID {
				t.Errorf("Register() got = %v, want %v", got.ID, tt.output.ID)
			}
		})
	}
}
