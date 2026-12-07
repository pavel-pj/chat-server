package chat

import (
	"context"

	desc "github.com/pavel-pj/go-chat/pkg/chat_v1"
	"google.golang.org/protobuf/types/known/emptypb"
)

func (i *Implementation) IndexChat(ctx context.Context, _ *emptypb.Empty) (*desc.IndexChatResponse, error) {
	var chats []string

	for key, _ := range i.channels {
		chats = append(chats, key)
	}

	return &desc.IndexChatResponse{
		Chats: chats,
	}, nil
}
