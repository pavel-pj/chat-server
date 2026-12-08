package chat

import (
	"context"
	"errors"
	"log"

	desc "github.com/pavel-pj/go-chat/pkg/chat_v1"
	"google.golang.org/protobuf/types/known/emptypb"
)

func (i *Implementation) SendMessage(ctx context.Context, req *desc.SendMessageRequest) (*emptypb.Empty, error) {

	log.Println(i.channels)

	i.mxChannel.RLock()
	chatChan, ok := i.channels[req.GetChatId()]
	i.mxChannel.RUnlock()

	if !ok {
		return nil, errors.New("chat not found")
	}

	chatChan <- req.GetMessage()

	return &emptypb.Empty{}, nil

}
