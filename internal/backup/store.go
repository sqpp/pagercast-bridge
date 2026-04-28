package backup

import (
	"encoding/json"
	"os"
	"path/filepath"

	"pagerbridge/internal/core"
)

type Store struct {
	path         string
	maxSizeBytes int64
}

func NewStore(path string, maxSizeBytes int64) *Store {
	return &Store{path: path, maxSizeBytes: maxSizeBytes}
}

func (s *Store) Append(msg core.Message) error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	if err := s.rotateIfNeeded(); err != nil {
		return err
	}
	f, err := os.OpenFile(s.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()

	data, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	_, err = f.Write(append(data, '\n'))
	return err
}

func (s *Store) rotateIfNeeded() error {
	st, err := os.Stat(s.path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if st.Size() < s.maxSizeBytes {
		return nil
	}
	rotated := s.path + ".1"
	_ = os.Remove(rotated)
	return os.Rename(s.path, rotated)
}
