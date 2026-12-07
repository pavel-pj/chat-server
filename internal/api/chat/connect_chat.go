package chat

import (
	"errors"

	desc "github.com/pavel-pj/go-chat/pkg/chat_v1"
)

func (i *Implementation) ConnectChat(req *desc.ConnectChatRequest, stream desc.ChatV1_ConnectChatServer) error {

	i.mxChannel.RLock()
	chatChan, ok := i.channels[req.GetChatId()]
	i.mxChannel.RUnlock()

	if !ok {
		return errors.New("chat not found")
	}

	i.mxChat.RLock()
	if _, chatOK := i.chats[req.GetChatId()]; !chatOK {
		i.chats[req.GetChatId()] = &Chat{
			streams: make(map[string]desc.ChatV1_ConnectChatServer),
		}
	}
	i.mxChat.Unlock()

	i.chats[req.ChatId].m.Lock()
	i.chats[req.ChatId].streams[req.GetUsername()] = stream
	i.chats[req.ChatId].m.Unlock()

	for {
		select {
		case msg, chOK := <-chatChan:
			if !chOK {
				return nil
			}

			for _, st := range i.chats[req.GetChatId()].streams {

				if err := st.Send(msg); err != nil {
					return err
				}

			}

		case <-stream.Context().Done():
			i.chats[req.GetChatId()].m.Lock()
			delete(i.chats[req.GetChatId()].streams, req.GetUsername())
			i.chats[req.GetChatId()].m.Unlock()
			return nil
		}
	}

}
