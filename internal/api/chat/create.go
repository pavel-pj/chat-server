package chat

import (
	"context"

	"github.com/google/uuid"

	desc "github.com/pavel-pj/go-chat/pkg/chat_v1"
	"google.golang.org/protobuf/types/known/emptypb"
)

func (i *Implementation) CreateChat(ctx context.Context, _ *emptypb.Empty) (*desc.CreateChatResponse, error) {

	chatID, err := uuid.NewUUID()
	if err != nil {
		return &desc.CreateChatResponse{}, nil
	}

	i.channels[chatID.String()] = make(chan *desc.Message, 100)

	return &desc.CreateChatResponse{
		ChatId: chatID.String(),
	}, nil

}
