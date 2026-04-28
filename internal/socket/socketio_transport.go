package socket

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"pagerbridge/internal/core"
	"pagerbridge/internal/ua"

	sio "github.com/zishang520/socket.io/clients/socket/v3"
	"github.com/zishang520/socket.io/v3/pkg/types"
)

type SocketIOTransport struct {
	mu        sync.Mutex
	client    *sio.Socket
	token     string
	edge      core.CarrierEdge
	pending   []core.Message
	lastErr   error
	connected bool
	wake      chan struct{} // signals new pending messages (push events only)
	done      chan struct{} // closed when the transport is shut down
}

func NewSocketIOTransport() *SocketIOTransport {
	return &SocketIOTransport{
		pending: make([]core.Message, 0, 32),
		wake:    make(chan struct{}, 1),
		done:    make(chan struct{}),
	}
}

func (s *SocketIOTransport) notifyPending() {
	select {
	case s.wake <- struct{}{}:
	default:
	}
}

func (s *SocketIOTransport) Connect(ctx context.Context, edge core.CarrierEdge, token string) error {
	s.mu.Lock()
	s.token = token
	s.edge = edge
	s.mu.Unlock()

	opts := sio.DefaultOptions()
	opts.SetAutoConnect(false)
	opts.SetTransports(types.NewSet(sio.Polling, sio.WebSocket))
	opts.SetUpgrade(true)
	q := url.Values{}
	q.Set("sessionId", "pagerbridge")
	opts.SetQuery(q)
	// PagerCast resolves the subscriber from handshake auth["token"] (JWT) before falling back to headers.
	opts.SetAuth(map[string]any{"token": token})
	h := http.Header{}
	h.Set("User-Agent", ua.UserAgent())
	h.Set("Authorization", fmt.Sprintf("Bearer %s", token))
	opts.SetExtraHeaders(h)

	client, err := sio.Connect(edge.URL, opts)
	if err != nil {
		return err
	}

	connectCh := make(chan struct{}, 1)
	errCh := make(chan error, 1)

	client.On("connect", func(...any) {
		s.mu.Lock()
		s.connected = true
		s.mu.Unlock()
		select {
		case connectCh <- struct{}{}:
		default:
		}
	})
	client.On("disconnect", func(...any) {
		s.mu.Lock()
		s.connected = false
		s.mu.Unlock()
	})
	client.On("connect_error", func(args ...any) {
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
	client.On("new_message", func(args ...any) {
		if len(args) < 1 {
			return
		}
		msg := mapToMessage(args[0])
		s.mu.Lock()
		s.pending = append(s.pending, msg)
		s.mu.Unlock()
		s.notifyPending()
	})
	client.On("messages_history", func(args ...any) {
		if len(args) < 1 {
			return
		}
		messages := mapHistory(args[0])
		s.mu.Lock()
		s.pending = append(s.pending, messages...)
		s.mu.Unlock()
		s.notifyPending()
	})
	client.On("messages", func(args ...any) {
		if len(args) < 1 {
			return
		}
		messages := mapMessages(args[0])
		s.mu.Lock()
		s.pending = append(s.pending, messages...)
		s.mu.Unlock()
		s.notifyPending()
	})

	client.Connect()

	select {
	case <-ctx.Done():
		client.Close()
		return ctx.Err()
	case <-time.After(8 * time.Second):
		client.Close()
		return errors.New("socket connect timeout")
	case err := <-errCh:
		client.Close()
		return err
	case <-connectCh:
	}

	s.mu.Lock()
	s.client = client
	s.mu.Unlock()
	return nil
}

func (s *SocketIOTransport) Heartbeat(ctx context.Context) error {
	s.mu.Lock()
	client := s.client
	token := s.token
	s.mu.Unlock()
	if client == nil {
		return errors.New("socket not connected")
	}

	ack := make(chan struct{}, 1)
	errCh := make(chan error, 1)
	client.On("heartbeatAck", func(...any) {
		select {
		case ack <- struct{}{}:
		default:
		}
	})
	client.On("heartbeatError", func(args ...any) {
		select {
		case errCh <- fmt.Errorf("heartbeat error: %v", args):
		default:
		}
	})
	if err := client.Emit("heartbeat", token); err != nil {
		return err
	}

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(7 * time.Second):
		return errors.New("heartbeat timeout")
	case err := <-errCh:
		return err
	case <-ack:
		return nil
	}
}

func (s *SocketIOTransport) ReadMessages(ctx context.Context) ([]core.Message, error) {
	// Block until the server pushes data (new_message / messages / messages_history).
	// Do not poll get_messages — that replays history every tick and spams the UI/radio.
	s.mu.Lock()
	for len(s.pending) == 0 {
		client := s.client
		s.mu.Unlock()
		if client == nil {
			return nil, errors.New("socket not connected")
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-s.done:
			return nil, errors.New("socket closed")
		case <-s.wake:
		}
		s.mu.Lock()
	}

	out := make([]core.Message, len(s.pending))
	copy(out, s.pending)
	s.pending = s.pending[:0]
	var err error
	if s.lastErr != nil {
		err = s.lastErr
		s.lastErr = nil
	}
	s.mu.Unlock()
	return out, err
}

func (s *SocketIOTransport) Close() error {
	s.mu.Lock()
	if s.client != nil {
		s.client.Close()
		s.client = nil
	}
	s.connected = false
	s.mu.Unlock()
	select {
	case <-s.done:
	default:
		close(s.done)
	}
	return nil
}

func mapHistory(payload any) []core.Message {
	obj, ok := payload.(map[string]interface{})
	if !ok {
		if m, ok2 := payload.(map[string]any); ok2 {
			obj = make(map[string]interface{}, len(m))
			for k, v := range m {
				obj[k] = v
			}
		} else {
			return nil
		}
	}
	raw, ok := obj["messages"].([]interface{})
	if !ok {
		return nil
	}
	out := make([]core.Message, 0, len(raw))
	for _, item := range raw {
		out = append(out, mapToMessage(item))
	}
	return out
}

func mapMessages(payload any) []core.Message {
	raw, ok := payload.([]interface{})
	if !ok {
		return nil
	}
	out := make([]core.Message, 0, len(raw))
	for _, item := range raw {
		out = append(out, mapToMessage(item))
	}
	return out
}

// PagerCast emits new_message as { "message": { "id", "text", "from", ... } } (see serverv3 main.go).
func normalizeMessagePayload(payload any) map[string]interface{} {
	b, err := json.Marshal(payload)
	if err != nil {
		return map[string]interface{}{}
	}
	var raw map[string]interface{}
	if err := json.Unmarshal(b, &raw); err != nil || raw == nil {
		return map[string]interface{}{}
	}
	var inner map[string]interface{}
	if msgNode, ok := raw["message"]; ok {
		ib, err := json.Marshal(msgNode)
		if err == nil && json.Unmarshal(ib, &inner) == nil && len(inner) > 0 {
			return inner
		}
	}
	return raw
}

func mapToMessage(payload any) core.Message {
	msg := core.Message{
		ID:         "unknown",
		Text:       "",
		From:       "",
		ReceivedAt: time.Now().UTC(),
		Raw:        map[string]interface{}{},
	}
	msg.Raw = normalizeMessagePayload(payload)
	if len(msg.Raw) == 0 {
		return msg
	}
	msg.ID = fieldString(msg.Raw, "id", "message_id")
	if msg.ID == "" {
		if v, ok := msg.Raw["id"]; ok {
			msg.ID = strings.TrimSpace(fmt.Sprint(v))
		}
	}
	if msg.ID == "" || msg.ID == "0" {
		msg.ID = strconv.FormatInt(time.Now().UnixNano(), 10)
	}
	msg.Text = fieldString(msg.Raw, "text", "message", "body")
	msg.From = fieldString(msg.Raw, "from", "sender", "sender_e164")
	if ts := fieldString(msg.Raw, "received", "received_at"); ts != "" {
		if parsed, perr := parseMessageTime(ts); perr == nil {
			msg.ReceivedAt = parsed
		}
	} else if v, ok := msg.Raw["received"]; ok {
		if f, ok := v.(float64); ok {
			sec := int64(f)
			if f > 1e12 {
				msg.ReceivedAt = time.UnixMilli(sec).UTC()
			} else {
				msg.ReceivedAt = time.Unix(sec, 0).UTC()
			}
		}
	}
	return msg
}

func fieldString(m map[string]interface{}, keys ...string) string {
	for _, k := range keys {
		v, ok := m[k]
		if !ok || v == nil {
			continue
		}
		switch t := v.(type) {
		case string:
			if strings.TrimSpace(t) != "" {
				return t
			}
		case float64:
			return strconv.FormatInt(int64(t), 10)
		case int64:
			return strconv.FormatInt(t, 10)
		case int:
			return strconv.Itoa(t)
		}
	}
	return ""
}

func parseMessageTime(v string) (time.Time, error) {
	if unix, err := strconv.ParseInt(v, 10, 64); err == nil {
		if unix > 9999999999 {
			return time.UnixMilli(unix).UTC(), nil
		}
		return time.Unix(unix, 0).UTC(), nil
	}
	return time.Parse(time.RFC3339, v)
}
