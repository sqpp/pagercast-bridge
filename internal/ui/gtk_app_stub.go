//go:build !gtk

package ui

import (
	"context"
	"fmt"

	"pagerbridge/internal/core"
	"pagerbridge/internal/socket"
)

// GTKApp fallback when built without -tags gtk.
type GTKApp struct{}

func (g *GTKApp) Run(ctx context.Context, statusCh <-chan socket.Status, messageCh <-chan core.Message) {
	if Debug {
		fmt.Println("GTK UI build tag not enabled. Rebuild with: go run -tags gtk ./cmd/pagerbridge")
	}
	(&ConsoleApp{}).Run(ctx, statusCh, messageCh)
}
