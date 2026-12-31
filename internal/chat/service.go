package chat

import (
	"context"
	"errors"
	"fmt"
)

type store interface {
	CreatePrivate(ctx context.Context, key string, userID, otherUserID int64) (int64, error)
	FindPrivate(ctx context.Context, key string) (int64, error)
}

type Service struct {
	store store
}

func NewService(store store) *Service {
	return &Service{
		store: store,
	}
}

func directKey(a, b int64) string {
	if a > b {
		a, b = b, a
	}
	return fmt.Sprintf("%d:%d", a, b)
}

func (s *Service) OpenPrivate(ctx context.Context, userID, otherUserID int64) (chatID int64, created bool, err error) {
	if userID == otherUserID {
		return 0, false, ErrChatYourself
	}
	key := directKey(userID, otherUserID)
	chatID, err = s.store.FindPrivate(ctx, key)
	if err == nil {
		return chatID, false, nil
	} else if errors.Is(err, ErrChatNotFound) {
		chatID, err = s.store.CreatePrivate(ctx, key, userID, otherUserID)
		if errors.Is(err, ErrChatAlreadyCreated) {
			chatID, err = s.store.FindPrivate(ctx, key)
			if err == nil {
				return chatID, false, nil
			}
		}
		if err != nil {
			return 0, false, fmt.Errorf("create chat: %w", err)
		}
		return chatID, true, nil
	}
	return 0, false, fmt.Errorf("create chat: %w", err)
}
