package operationsvc

import "context"

type (
	DeleteByIdInput struct {
		ID string
	}
)

func (s *operation) DeleteById(ctx context.Context, input DeleteByIdInput) error {
	if err := s.CoreDB.User.DeleteOne(ctx, input.ID); err != nil {
		return err
	}

	return nil
}
