package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"pagerbridge/internal/core"
)

type Config struct {
	Edges      []core.CarrierEdge `json:"edges"`
	Creds      core.Credentials   `json:"credentials"`
	BackupPath string             `json:"backup_path"`
	Radio      RadioConfig        `json:"radio"`
}

type RadioConfig struct {
	GPIO4Pin int    `json:"gpio4_pin"`
	USBPort  string `json:"usb_port"`
	USBBaud  int    `json:"usb_baud"`

	// PiDMAPOCSAG enables in-process BCM DMA → GPCLK FSK (linux/arm* only). Requires root; legal RF only.
	PiDMAPOCSAG   bool    `json:"pi_dma_pocsag"`
	PiCarrierHz   int64   `json:"pi_carrier_hz"`
	PiDeviationHz float64 `json:"pi_deviation_hz"` // 0 → driver default (~4.5 kHz)
	// PiDMAChannel selects the BCM DMA engine channel. 0 → platform default (7 on Pi 4, 14 on earlier).
	// Prefer a channel outside the kernel dmaengine pool; see README.
	PiDMAChannel int `json:"pi_dma_channel"`

	PocsagFreq    float64 `json:"pocsag_freq"`
	PocsagBaud    int     `json:"pocsag_baud"`
	PocsagCapcode string  `json:"pocsag_capcode"`
	PocsagRepeat  int     `json:"pocsag_repeat"`
}

func DefaultPath() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "pagerbridge", "config.json"), nil
}

// ResolvePath picks the first existing config.json in this order:
// 1. next to the running executable
// 2. current working directory
// 3. user config directory (DefaultPath)
// If none exist, it returns DefaultPath() so a new file is created there.
func ResolvePath() (string, error) {
	appPath, err := DefaultPath()
	if err != nil {
		return "", err
	}
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	exeDir := filepath.Dir(exe)
	cwd, err := os.Getwd()
	if err != nil {
		cwd = ""
	}
	candidates := []string{
		filepath.Join(exeDir, "config.json"),
		filepath.Join(cwd, "config.json"),
		appPath,
	}
	for _, p := range candidates {
		if p == "" {
			continue
		}
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
	}
	return appPath, nil
}

// SessionPath returns the session store path under the user config directory.
func SessionPath() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "pagerbridge", "session.json"), nil
}

// SessionPathForConfig returns session.json beside the given config file path.
func SessionPathForConfig(configPath string) string {
	return filepath.Join(filepath.Dir(configPath), "session.json")
}

func Load(path string) (Config, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}

	var cfg Config
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return Config{}, err
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (c Config) Validate() error {
	if len(c.Edges) == 0 {
		return errors.New("at least one carrier edge is required")
	}
	for _, edge := range c.Edges {
		if edge.Name == "" || edge.URL == "" {
			return fmt.Errorf("edge name/url are required")
		}
	}
	if c.Creds.Email == "" || c.Creds.Password == "" {
		return errors.New("credentials are required")
	}
	if c.Radio.PiDMAPOCSAG {
		carrier := ResolvePiCarrierHz(c.Radio)
		if carrier <= 0 {
			return errors.New("radio.pi_carrier_hz or radio.pocsag_freq must be > 0 when radio.pi_dma_pocsag is true")
		}
		if c.Radio.PiDeviationHz < 0 {
			return errors.New("radio.pi_deviation_hz must be >= 0")
		}
		if c.Radio.PiDMAChannel < 0 || c.Radio.PiDMAChannel > 14 {
			return errors.New("radio.pi_dma_channel must be 0 (platform default) or in [1,14]")
		}
	}
	return nil
}

// ResolvePiCarrierHz returns the effective Pi DMA carrier in Hz from pocsag_freq / pi_carrier_hz.
// pocsag_freq values below 1e6 are treated as MHz (e.g. 462.825 → 462825000).
func ResolvePiCarrierHz(r RadioConfig) int64 {
	carrier := int64(r.PocsagFreq)
	if r.PocsagFreq > 0 && r.PocsagFreq < 1_000_000 {
		carrier = int64(r.PocsagFreq * 1_000_000)
	}
	if carrier <= 0 {
		carrier = r.PiCarrierHz
	}
	return carrier
}

func (c Config) SortedEdges() []core.CarrierEdge {
	out := make([]core.CarrierEdge, len(c.Edges))
	copy(out, c.Edges)
	sort.Slice(out, func(i, j int) bool {
		return out[i].Priority < out[j].Priority
	})
	return out
}
