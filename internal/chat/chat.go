package chat

import "errors"

var (
	ErrChatNotFound       = errors.New("chat not found")
	ErrChatAlreadyCreated = errors.New("chat already created")
	ErrChatYourself       = errors.New("cannot chat yourself")
)
