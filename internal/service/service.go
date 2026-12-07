package service

import (
	"context"

	"github.com/pavel-pj/go-chat/internal/model"
)

type ChatService interface {
	//Store(ctx context.Context, users *desc.ChatInfo) (int64, error)
	//Delete(ctx context.Context, id int64) error
	Get(ctx context.Context, id int64) (model.Chat, error)
}
