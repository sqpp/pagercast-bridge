package auth

import (
	"encoding/json"
	"os"
	"path/filepath"

	"pagerbridge/internal/core"
)

type SessionStore struct {
	path string
}

func NewSessionStore(path string) *SessionStore {
	return &SessionStore{path: path}
}

func (s *SessionStore) Save(session core.Session) error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(session, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path, data, 0o600)
}

func (s *SessionStore) Load() (core.Session, error) {
	data, err := os.ReadFile(s.path)
	if err != nil {
		return core.Session{}, err
	}
	var session core.Session
	if err := json.Unmarshal(data, &session); err != nil {
		return core.Session{}, err
	}
	return session, nil
}
