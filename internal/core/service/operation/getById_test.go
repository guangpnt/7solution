package operationsvc

import (
	entities "7solution/internal/core/entities/db"
	db "7solution/internal/database"
	mock "7solution/internal/database/collection/mocks"
	"context"
	"fmt"
	"testing"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

func TestGetById(t *testing.T) {
	tests := []struct {
		name               string
		id                 string
		output             GetByIdOutput
		mockUserCollection mock.MockUserCollection
		wantErr            bool
	}{
		{
			name: "Success",
			id:   primitive.NewObjectID().Hex(),
			output: GetByIdOutput{
				Name:     "John Doe",
				Email:    "john.doe@example.com",
				Password: "hashed_password",
			},
			mockUserCollection: mock.MockUserCollection{
				MockFindOne: func(ctx context.Context, objID primitive.ObjectID) (entities.User, error) {
					return entities.User{
						Name:     "John Doe",
						Email:    "john.doe@example.com",
						Password: "hashed_password",
					}, nil
				},
			},
			wantErr: false,
		},
		{
			name:    "New object id error",
			id:      "xxx",
			output:  GetByIdOutput{},
			wantErr: true,
		},
		{
			name:   "FindOne error",
			id:     primitive.NewObjectID().Hex(),
			output: GetByIdOutput{},
			mockUserCollection: mock.MockUserCollection{
				MockFindOne: func(ctx context.Context, objID primitive.ObjectID) (entities.User, error) {
					return entities.User{}, fmt.Errorf("mock error")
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
			got, err := s.GetById(context.Background(), tt.id)

			if (err != nil) != tt.wantErr {
				t.Errorf("GetById() error = %v, wantErr %v", err, tt.wantErr)
			}

			if !tt.wantErr && got != tt.output {
				t.Errorf("GetById() got = %v, want %v", got, tt.output)
			}
		})
	}
}
