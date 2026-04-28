package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"pagerbridge/internal/core"
)

type SocketAuthClient interface {
	Login(ctx context.Context, edge core.CarrierEdge, creds core.Credentials) (core.Session, error)
}

type Service struct {
	client SocketAuthClient
	store  *SessionStore
}

func NewService(client SocketAuthClient, store *SessionStore) *Service {
	return &Service{client: client, store: store}
}

func (s *Service) Bootstrap(ctx context.Context, edges []core.CarrierEdge, creds core.Credentials) (core.Session, error) {
	var errs []error
	for _, edge := range edges {
		session, err := s.client.Login(ctx, edge, creds)
		if err == nil {
			session.EdgeName = edge.Name
			session.CreatedAt = time.Now().UTC()
			_ = s.store.Save(session)
			return session, nil
		}
		errs = append(errs, fmt.Errorf("%s (%s): %w", edge.Name, edge.URL, err))
	}
	return core.Session{}, fmt.Errorf("failed to authenticate on all edges: %w", errors.Join(errs...))
}
