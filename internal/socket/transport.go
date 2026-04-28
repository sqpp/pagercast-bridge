package socket

import (
	"context"

	"pagerbridge/internal/core"
)

type Transport interface {
	Connect(ctx context.Context, edge core.CarrierEdge, token string) error
	Heartbeat(ctx context.Context) error
	ReadMessages(ctx context.Context) ([]core.Message, error)
	Close() error
}
