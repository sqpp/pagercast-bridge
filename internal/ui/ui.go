package ui

import (
	"context"

	"pagerbridge/internal/core"
	"pagerbridge/internal/socket"
)

type App interface {
	Run(ctx context.Context, statusCh <-chan socket.Status, messageCh <-chan core.Message)
}

func New() App {
	return &GTKApp{}
}
