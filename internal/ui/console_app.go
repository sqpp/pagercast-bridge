package ui

import (
	"context"

	"pagerbridge/internal/core"
	"pagerbridge/internal/socket"
)

// ConsoleApp is a portable fallback UI (Bubble Tea TUI).
type ConsoleApp struct{}

func (c *ConsoleApp) Run(ctx context.Context, statusCh <-chan socket.Status, messageCh <-chan core.Message) {
	runBubbleTeaUI(ctx, statusCh, messageCh)
}
