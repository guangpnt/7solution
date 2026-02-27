package operationsvc

import (
	db "7solution/internal/database"
	mock "7solution/internal/database/collection/mocks"
	"context"
	"fmt"
	"testing"
)

func TestDeleteById(t *testing.T) {
	tests := []struct {
		name               string
		input              DeleteByIdInput
		mockUserCollection mock.MockUserCollection
		wantErr            bool
	}{
		{
			name: "Success",
			input: DeleteByIdInput{
				ID: "user-id",
			},
			mockUserCollection: mock.MockUserCollection{
				MockDeleteOne: func(ctx context.Context, id string) error {
					return nil
				},
			},
			wantErr: false,
		},
		{
			name: "Error",
			input: DeleteByIdInput{
				ID: "user-id",
			},
			mockUserCollection: mock.MockUserCollection{
				MockDeleteOne: func(ctx context.Context, id string) error {
					return fmt.Errorf("mock error")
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
			err := s.DeleteById(context.Background(), tt.input)

			if (err != nil) != tt.wantErr {
				t.Errorf("Delete() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
