package auth

import (
	"context"
	"fmt"

	"pagerbridge/internal/core"
)

type MockClient struct{}

func (MockClient) Login(_ context.Context, edge core.CarrierEdge, creds core.Credentials) (core.Session, error) {
	if creds.Email == "" || creds.Password == "" {
		return core.Session{}, fmt.Errorf("missing credentials")
	}
	return core.Session{
		Token:  "mock-jwt-token",
		UserID: 1,
		Phone:  "+10000000001",
		// RIC (POCSAG capcode), not userId; valid demo value matching server fallback.
		Ric:        "1234567",
		EdgeName:   edge.Name,
		RememberMe: true,
	}, nil
}
