package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"pagerbridge/internal/core"
	"pagerbridge/internal/pocsag"
	"pagerbridge/internal/ua"

	sio "github.com/zishang520/socket.io/clients/socket/v3"
	"github.com/zishang520/socket.io/v3/pkg/types"
)

type SocketIOClient struct{}

func (SocketIOClient) Login(ctx context.Context, edge core.CarrierEdge, creds core.Credentials) (core.Session, error) {
	opts := sio.DefaultOptions()
	opts.SetAutoConnect(false)
	opts.SetTransports(types.NewSet(sio.Polling, sio.WebSocket))
	opts.SetUpgrade(true)
	q := url.Values{}
	q.Set("sessionId", "pagerbridge")
	opts.SetQuery(q)
	h := http.Header{}
	h.Set("User-Agent", ua.UserAgent())
	opts.SetExtraHeaders(h)

	sock, err := sio.Connect(edge.URL, opts)
	if err != nil {
		return core.Session{}, err
	}
	defer sock.Close()

	connectCh := make(chan struct{}, 1)
	respCh := make(chan map[string]interface{}, 1)
	errCh := make(chan error, 1)

	sock.On("connect", func(...any) {
		select {
		case connectCh <- struct{}{}:
		default:
		}
	})
	sock.On("connect_error", func(args ...any) {
		if len(args) > 0 {
			if e, ok := args[0].(error); ok {
				select {
				case errCh <- e:
				default:
				}
				return
			}
		}
		select {
		case errCh <- fmt.Errorf("connect_error: %v", args):
		default:
		}
	})
	sock.On("loginResponse", func(args ...any) {
		if len(args) < 1 {
			select {
			case errCh <- errors.New("empty loginResponse"):
			default:
			}
			return
		}
		m, convErr := decodeSocketMap(args[0])
		if convErr != nil {
			select {
			case errCh <- convErr:
			default:
			}
			return
		}
		select {
		case respCh <- m:
		default:
		}
	})

	sock.Connect()

	select {
	case <-ctx.Done():
		return core.Session{}, ctx.Err()
	case <-time.After(8 * time.Second):
		return core.Session{}, errors.New("login connect timeout")
	case err := <-errCh:
		return core.Session{}, err
	case <-connectCh:
	}

	if err := sock.Emit("login", map[string]any{
		"email":      creds.Email,
		"password":   creds.Password,
		"rememberMe": true,
	}); err != nil {
		return core.Session{}, err
	}

	select {
	case <-ctx.Done():
		return core.Session{}, ctx.Err()
	case <-time.After(10 * time.Second):
		return core.Session{}, errors.New("login response timeout")
	case err := <-errCh:
		return core.Session{}, err
	case resp := <-respCh:
		if ok, _ := resp["success"].(bool); !ok {
			return core.Session{}, fmt.Errorf("login failed: %v", resp["error"])
		}
		return core.Session{
			Token:      asString(resp["token"]),
			UserID:     asInt(resp["userId"]),
			Phone:      asString(resp["phoneNumber"]),
			Ric:        loginRIC(resp),
			EdgeName:   edge.Name,
			RememberMe: true,
		}, nil
	}
}

func decodeSocketMap(v any) (map[string]interface{}, error) {
	if m, ok := v.(map[string]interface{}); ok {
		return m, nil
	}
	if m, ok := v.(map[string]any); ok {
		out := make(map[string]interface{}, len(m))
		for k, val := range m {
			out[k] = val
		}
		return out, nil
	}
	b, err := json.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("login response: %w", err)
	}
	var out map[string]interface{}
	if err := json.Unmarshal(b, &out); err != nil {
		return nil, fmt.Errorf("login response: %w", err)
	}
	return out, nil
}

func asString(v interface{}) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

func asInt(v interface{}) int {
	switch t := v.(type) {
	case int:
		return t
	case float64:
		return int(t)
	default:
		return 0
	}
}

// loginRIC reads RIC from login (POCSAG capcode). Never substitute userId.
// Accepts legacy key "bic" if an older edge still emits it.
// Values are validated against reserved POCSAG capcode ranges (Advisor / industry notes).
func loginRIC(resp map[string]interface{}) string {
	if s := pocsag.SanitizeCapcodeString(ricFromLoginValue(resp["ric"])); s != "" {
		return s
	}
	return pocsag.SanitizeCapcodeString(ricFromLoginValue(resp["bic"]))
}

func ricFromLoginValue(v interface{}) string {
	if v == nil {
		return ""
	}
	switch t := v.(type) {
	case string:
		return strings.TrimSpace(t)
	case float64:
		if t == 0 {
			return ""
		}
		return strconv.FormatInt(int64(t), 10)
	case int:
		if t == 0 {
			return ""
		}
		return strconv.Itoa(t)
	default:
		return strings.TrimSpace(fmt.Sprint(t))
	}
}
