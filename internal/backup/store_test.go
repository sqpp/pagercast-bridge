package backup

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"pagerbridge/internal/core"
)

func TestAppendAndRotate(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "messages.jsonl")
	store := NewStore(path, 40)
	msg := core.Message{
		ID:         "id1",
		Text:       "hello-world-long-message",
		From:       "+1",
		ReceivedAt: time.Now().UTC(),
	}
	if err := store.Append(msg); err != nil {
		t.Fatalf("append1 error: %v", err)
	}
	if err := store.Append(msg); err != nil {
		t.Fatalf("append2 error: %v", err)
	}
	if _, err := os.Stat(path + ".1"); err != nil {
		t.Fatalf("expected rotated file: %v", err)
	}
}
