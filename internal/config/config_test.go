package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConfigValidate(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	backupPath, err := json.Marshal(filepath.Join(dir, "messages.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	payload := `{
		"edges":[{"name":"edge-a","url":"http://localhost:3000","priority":1}],
		"credentials":{"email":"test@example.com","password":"secret"},
		"backup_path":` + string(backupPath) + `,
		"radio":{"gpio4_pin":4,"usb_port":"/dev/ttyUSB0","usb_baud":9600}
	}`
	if err := os.WriteFile(path, []byte(payload), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if len(cfg.Edges) != 1 {
		t.Fatalf("expected 1 edge, got %d", len(cfg.Edges))
	}
}
