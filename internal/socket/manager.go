package socket

import (
	"context"
	"errors"
	"sync"
	"time"

	"pagerbridge/internal/core"
)

type Status struct {
	State      core.SocketState
	ActiveEdge string
	Error      string
	// Phone / Ric are optional; filled by the app for the UI (RIC from login; server sources device state).
	Phone string
	Ric   string
}

type Manager struct {
	transportFactory func() Transport
	heartbeatEvery   time.Duration
	maxBackoff       time.Duration
}

func NewManager(factory func() Transport) *Manager {
	return &Manager{
		transportFactory: factory,
		heartbeatEvery:   6 * time.Second,
		maxBackoff:       30 * time.Second,
	}
}

func (m *Manager) Run(
	ctx context.Context,
	edges []core.CarrierEdge,
	session core.Session,
	statusCh chan<- Status,
	messageCh chan<- core.Message,
) error {
	if len(edges) == 0 {
		return errors.New("no edges configured")
	}

	backoff := 1 * time.Second
	for {
		for _, edge := range edges {
			if err := m.runEdge(ctx, edge, session.Token, statusCh, messageCh); err == nil {
				backoff = 1 * time.Second
				continue
			}
			statusCh <- Status{
				State:      core.SocketDegraded,
				ActiveEdge: edge.Name,
				Error:      "edge failed, trying next",
			}
		}

		statusCh <- Status{State: core.SocketOffline, Error: "all edges offline, retrying"}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(backoff):
		}
		backoff *= 2
		if backoff > m.maxBackoff {
			backoff = m.maxBackoff
		}
	}
}

func (m *Manager) runEdge(
	ctx context.Context,
	edge core.CarrierEdge,
	token string,
	statusCh chan<- Status,
	messageCh chan<- core.Message,
) error {
	transport := m.transportFactory()
	if err := transport.Connect(ctx, edge, token); err != nil {
		return err
	}
	defer transport.Close()

	statusCh <- Status{State: core.SocketOnline, ActiveEdge: edge.Name}

	hb := time.NewTicker(m.heartbeatEvery)
	defer hb.Stop()

	var wg sync.WaitGroup
	errCh := make(chan error, 2)

	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-ctx.Done():
				return
			case <-hb.C:
				if err := transport.Heartbeat(ctx); err != nil {
					errCh <- err
					return
				}
			}
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			messages, err := transport.ReadMessages(ctx)
			if err != nil {
				errCh <- err
				return
			}
			for _, item := range messages {
				item.EdgeName = edge.Name
				messageCh <- item
			}
		}
	}()

	select {
	case <-ctx.Done():
		wg.Wait()
		return ctx.Err()
	case err := <-errCh:
		wg.Wait()
		return err
	}
}
