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

func TestResolvePiCarrierHz(t *testing.T) {
	if got := ResolvePiCarrierHz(RadioConfig{PocsagFreq: 169.65}); got != 169_650_000 {
		t.Fatalf("MHz form: got %d", got)
	}
	if got := ResolvePiCarrierHz(RadioConfig{PocsagFreq: 169_650_000}); got != 169_650_000 {
		t.Fatalf("Hz form: got %d", got)
	}
	if got := ResolvePiCarrierHz(RadioConfig{PiCarrierHz: 144_800_000}); got != 144_800_000 {
		t.Fatalf("pi_carrier_hz: got %d", got)
	}
	if got := ResolvePiCarrierHz(RadioConfig{PocsagFreq: 169.65, PiCarrierHz: 144_800_000}); got != 169_650_000 {
		t.Fatalf("pocsag_freq should win: got %d", got)
	}
}

func TestValidatePiDMARequiresCarrier(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	payload := `{
		"edges":[{"name":"edge-a","url":"http://localhost:3000","priority":1}],
		"credentials":{"email":"test@example.com","password":"secret"},
		"backup_path":"/tmp/m.jsonl",
		"radio":{"pi_dma_pocsag":true,"pi_carrier_hz":0,"pocsag_freq":0}
	}`
	if err := os.WriteFile(path, []byte(payload), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Fatal("expected error when pi_dma_pocsag without carrier")
	}
}

func TestValidatePiDMAChannel(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	payload := `{
		"edges":[{"name":"edge-a","url":"http://localhost:3000","priority":1}],
		"credentials":{"email":"test@example.com","password":"secret"},
		"backup_path":"/tmp/m.jsonl",
		"radio":{"pi_dma_pocsag":true,"pi_carrier_hz":169650000,"pi_dma_channel":99}
	}`
	if err := os.WriteFile(path, []byte(payload), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Fatal("expected error for pi_dma_channel 99")
	}
}

func TestValidatePiDMAOK(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	payload := `{
		"edges":[{"name":"edge-a","url":"http://localhost:3000","priority":1}],
		"credentials":{"email":"test@example.com","password":"secret"},
		"backup_path":"/tmp/m.jsonl",
		"radio":{"pi_dma_pocsag":true,"pocsag_freq":169.65,"pi_dma_channel":14}
	}`
	if err := os.WriteFile(path, []byte(payload), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Radio.PiDMAChannel != 14 {
		t.Fatalf("PiDMAChannel=%d", cfg.Radio.PiDMAChannel)
	}
}
