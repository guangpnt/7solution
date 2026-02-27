package operationsvc

import (
	entities "7solution/internal/core/entities/db"
	db "7solution/internal/database"
	mock "7solution/internal/database/collection/mocks"
	"context"
	"testing"
)

func TestGetAll(t *testing.T) {
	tests := []struct {
		name               string
		output             []GetAllOutput
		mockUserCollection mock.MockUserCollection
		wantErr            bool
	}{
		{
			name: "Success",
			output: []GetAllOutput{
				{
					Name:     "Alice",
					Email:    "alice@example.com",
					Password: "hashedpassword",
				},
			},
			mockUserCollection: mock.MockUserCollection{
				MockFindAll: func(ctx context.Context) []entities.User {
					return []entities.User{
						{
							Name:     "Alice",
							Email:    "alice@example.com",
							Password: "hashedpassword",
						},
					}
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewService(db.CoreDB{
				User: &tt.mockUserCollection,
			})
			got, err := s.GetAll(context.Background())

			// Check error handling
			if (err != nil) != tt.wantErr {
				t.Errorf("GetAll() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			// Check output correctness
			if len(got) != len(tt.output) {
				t.Errorf("GetAll() got = %v, want %v", len(got), len(tt.output))
			}
		})
	}
}
