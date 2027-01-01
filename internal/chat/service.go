package chat

import (
	"context"
	"fmt"
)

type store interface {
	FindPrivateByDirectKey(ctx context.Context, directKey string) (Chat, bool, error)
	CreatePrivateWithMembers(ctx context.Context, directKey string, userA, userB int64) (Chat, error)
}

type Service struct {
	store store
}

func NewService(store store) *Service {
	return &Service{store: store}
}

func (s *Service) GetOrCreatePrivate(ctx context.Context, currentUserID, targetUserID int64) (Chat, bool, error) {
	if currentUserID <= 0 || targetUserID <= 0 {
		return Chat{}, false, ErrInvalidUserID
	}
	if currentUserID == targetUserID {
		return Chat{}, false, ErrSelfChat
	}

	key := makeDirectKey(currentUserID, targetUserID)

	existing, found, err := s.store.FindPrivateByDirectKey(ctx, key)
	if err != nil {
		return Chat{}, false, err
	}
	if found {
		return existing, false, nil
	}

	created, err := s.store.CreatePrivateWithMembers(ctx, key, currentUserID, targetUserID)
	if err != nil {
		return Chat{}, false, err
	}

	return created, true, nil
}

func makeDirectKey(a, b int64) string {
	if a > b {
		a, b = b, a
	}
	return fmt.Sprintf("%d:%d", a, b)
}
