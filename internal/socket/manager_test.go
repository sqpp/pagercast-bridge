package socket

import (
	"context"
	"testing"
	"time"

	"pagerbridge/internal/core"
)

func TestManagerReceivesMessagesFromMock(t *testing.T) {
	mgr := NewManager(func() Transport { return &MockTransport{} })
	statusCh := make(chan Status, 8)
	msgCh := make(chan core.Message, 8)

	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()

	edges := []core.CarrierEdge{{Name: "edge-a", URL: "http://localhost:3000", Priority: 1}}
	session := core.Session{Token: "token"}

	go func() {
		_ = mgr.Run(ctx, edges, session, statusCh, msgCh)
	}()

	select {
	case msg := <-msgCh:
		if msg.ID == "" {
			t.Fatalf("expected message id")
		}
	case <-ctx.Done():
		t.Fatalf("timed out waiting for message")
	}
}
