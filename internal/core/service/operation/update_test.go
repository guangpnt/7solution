package operationsvc

import (
	entities "7solution/internal/core/entities/db"
	db "7solution/internal/database"
	mock "7solution/internal/database/collection/mocks"
	"context"
	"testing"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

func TestUpdate(t *testing.T) {
	tests := []struct {
		name               string
		input              UpdateInput
		mockUserCollection mock.MockUserCollection
		wantErr            bool
	}{
		{
			name: "Success",
			input: UpdateInput{
				ID:    primitive.NewObjectID().Hex(),
				Name:  "Updated Name",
				Email: "updated@example.com",
			},
			mockUserCollection: mock.MockUserCollection{
				MockUpdate: func(ctx context.Context, user entities.User) error {
					return nil
				},
			},
			wantErr: false,
		},
		{
			name: "New object id error",
			input: UpdateInput{
				ID:    "xxx",
				Name:  "Updated Name",
				Email: "updated@example.com",
			},
			mockUserCollection: mock.MockUserCollection{
				MockUpdate: func(ctx context.Context, user entities.User) error {
					return nil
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
			err := s.Update(context.Background(), tt.input)

			if (err != nil) != tt.wantErr {
				t.Errorf("Update() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
