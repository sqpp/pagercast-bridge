package socket

import (
	"context"
	"errors"
	"sync"
	"time"

	"pagerbridge/internal/core"
)

type MockTransport struct {
	mu        sync.Mutex
	connected bool
	sentOnce  bool
}

func (m *MockTransport) Connect(_ context.Context, edge core.CarrierEdge, token string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if edge.URL == "" || token == "" {
		return errors.New("missing edge or token")
	}
	m.connected = true
	m.sentOnce = false
	return nil
}

func (m *MockTransport) Heartbeat(_ context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.connected {
		return errors.New("not connected")
	}
	return nil
}

func (m *MockTransport) ReadMessages(ctx context.Context) ([]core.Message, error) {
	m.mu.Lock()
	if !m.connected {
		m.mu.Unlock()
		return nil, errors.New("not connected")
	}
	if !m.sentOnce {
		m.sentOnce = true
		m.mu.Unlock()
		return []core.Message{
			{
				ID:         "mock-1",
				Text:       "Mock PagerCast payload",
				From:       "+1000000000",
				ReceivedAt: time.Now().UTC(),
				Raw:        map[string]interface{}{"source": "mock"},
			},
		}, nil
	}
	m.mu.Unlock()
	<-ctx.Done()
	return nil, ctx.Err()
}

func (m *MockTransport) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.connected = false
	return nil
}
