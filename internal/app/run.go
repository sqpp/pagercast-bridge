package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/sqpp/pocsag-golang/v2"
	"pagerbridge/internal/auth"
	"pagerbridge/internal/backup"
	"pagerbridge/internal/config"
	"pagerbridge/internal/core"
	"pagerbridge/internal/radio"
	"pagerbridge/internal/radio/pibcm"
	"pagerbridge/internal/socket"
	"pagerbridge/internal/ui"
)

func Run(ctx context.Context) error {
	logPagerbridgeBuild()
	configPath, err := config.ResolvePath()
	if err != nil {
		return err
	}
	cfg, err := loadOrCreateConfig(configPath)
	if err != nil {
		return err
	}

	sessionPath := config.SessionPathForConfig(configPath)
	authSvc := auth.NewService(auth.SocketIOClient{}, auth.NewSessionStore(sessionPath))

	session, err := authSvc.Bootstrap(ctx, cfg.SortedEdges(), cfg.Creds)
	if err != nil {
		return err
	}
	log.Printf("PagerBridge: signed in as %s (edge=%s subscriber_id=%d phone=%s)",
		strings.TrimSpace(cfg.Creds.Email),
		session.EdgeName,
		session.UserID,
		strings.TrimSpace(session.Phone),
	)

	bkp := backup.NewStore(cfg.BackupPath, 5*1024*1024)
	carrier := config.ResolvePiCarrierHz(cfg.Radio)
	piOn := cfg.Radio.PiDMAPOCSAG && carrier > 0
	var piAir radio.Transmitter
	if cfg.Radio.PiDMAPOCSAG && carrier <= 0 {
		log.Printf("PagerBridge: warning – no pocsag_freq or pi_carrier_hz set; Pi DMA transmitter disabled")
	}
	if piOn {
		dev := cfg.Radio.PiDeviationHz
		if dev <= 0 {
			dev = 4500
		}
		probe, probeErr := pibcm.ProbeCarrier(carrier, dev, cfg.Radio.PiDMAChannel)
		if probeErr != nil {
			var freqErr *pibcm.FrequencyError
			var dmaErr *pibcm.DMAChannelError
			// FrequencyError is only for carrier<=0 / negative deviation; DMA channel bounds.
			if errors.As(probeErr, &freqErr) || errors.As(probeErr, &dmaErr) {
				return fmt.Errorf("Pi DMA config: %w", probeErr)
			}
			// Not on a Pi / no /dev/mem: still wire the transmitter; OpenFMSession programs clocks on TX.
			log.Printf("PagerBridge: Pi DMA probe skipped (%v); will program clocks on first transmit", probeErr)
			log.Printf("PagerBridge: Pi DMA configured carrier %d Hz deviation %.0f Hz dma_channel=%d (0=platform default)",
				carrier, dev, cfg.Radio.PiDMAChannel)
		} else {
			log.Printf("PagerBridge: Pi DMA %s", pibcm.FormatProbe(probe))
			if probe.Clamped {
				log.Printf("PagerBridge: %s", pibcm.FormatClampWarning(probe))
			}
		}
		piAir = radio.PiDMAPOCSAGTransmitter{
			CarrierHz:  carrier,
			Deviation:  cfg.Radio.PiDeviationHz,
			Repeat:     cfg.Radio.PocsagRepeat,
			DMAChannel: cfg.Radio.PiDMAChannel,
		}
	}
	radioSvc := radio.NewService(
		radio.GPIO4Transmitter{Pin: cfg.Radio.GPIO4Pin, SkipNRZ: piOn},
		radio.USBTransmitter{Device: cfg.Radio.USBPort, Baud: cfg.Radio.USBBaud},
		piAir,
	)

	statusCh := make(chan socket.Status, 16)
	messageCh := make(chan core.Message, 64)
	uiStatusCh := make(chan socket.Status, 16)
	uiMessageCh := make(chan core.Message, 64)

	manager := socket.NewManager(func() socket.Transport { return socket.NewSocketIOTransport() })
	go func() {
		_ = manager.Run(ctx, cfg.SortedEdges(), session, statusCh, messageCh)
	}()

	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case st := <-statusCh:
				st = statusWithIdentity(st, session)
				select {
				case uiStatusCh <- st:
				default:
				}
			case msg := <-messageCh:
				if strings.TrimSpace(msg.Text) == "" && strings.TrimSpace(msg.From) == "" {
					continue
				}
				_ = bkp.Append(msg)
				sum := radio.PocsagSummaryFromMessage(msg)
				frame, frameErr := radio.RadioFrameFromMessage(msg)

				baud := cfg.Radio.PocsagBaud
				if baud <= 0 {
					baud = sum.Baud
				}
				if baud <= 0 {
					baud = 1200
				}

				var ric uint32
				if cfg.Radio.PocsagCapcode != "" {
					if parsed, err := strconv.ParseUint(cfg.Radio.PocsagCapcode, 10, 32); err == nil {
						ric = uint32(parsed)
					}
				}
				if ric == 0 {
					ric = sum.RIC
				}
				if ric == 0 && session.Ric != "" {
					if parsed, err := strconv.ParseUint(session.Ric, 10, 32); err == nil {
						ric = uint32(parsed)
					}
				}

				if len(frame) == 0 || cfg.Radio.PocsagCapcode != "" {
					if ric > 0 && strings.TrimSpace(msg.Text) != "" {
						funcCode := uint8(pocsag.FuncAlphanumeric)
						if sum.HasPocsagBlock {
							funcCode = uint8(sum.Function)
						}
						frame = pocsag.CreatePOCSAGPacketWithBaudRate(ric, msg.Text, funcCode, baud)
						frameErr = nil

						sum.HasPocsagBlock = true
						sum.RIC = ric
						sum.Baud = baud
						sum.Function = int(funcCode)
						if funcCode == uint8(pocsag.FuncAlphanumeric) {
							sum.FunctionName = "alphanumeric"
						} else if funcCode == uint8(pocsag.FuncNumeric) {
							sum.FunctionName = "numeric"
						}
					}
				}

				txSkipped := frameErr != nil || len(frame) == 0
				var tx radio.TransmitResult
				if !txSkipped {
					tx = radioSvc.TransmitAll(ctx, frame, baud)
				}
				if frameErr != nil && !errors.Is(frameErr, radio.ErrNoPOCSAGPacket) {
					log.Printf("PagerBridge: radio frame: %v", frameErr)
				}
				if sum.HasPocsagBlock {
					msg.CliPocsagBaud = baud
					msg.CliPocsagTag = radio.PocsagTypeShort(sum)
				}
				msg.CliExtra = radio.FormatMessageRadioCLI(sum, len(frame), frameErr, txSkipped, tx, cfg.Radio.GPIO4Pin, cfg.Radio.USBPort, cfg.Radio.USBBaud, radio.CLIDisplayOpts{
					Verbose:         ui.Debug,
					PiAirCarrierHz:  carrier,
					PiAirConfigured: piOn,
					PocsagBanner:    sum.HasPocsagBlock,
				})
				select {
				case uiMessageCh <- msg:
				default:
				}
			}
		}
	}()

	ui.New().Run(ctx, uiStatusCh, uiMessageCh)
	return nil
}

func statusWithIdentity(st socket.Status, session core.Session) socket.Status {
	st.Phone = strings.TrimSpace(session.Phone)
	st.Ric = strings.TrimSpace(session.Ric)
	return st
}

func loadOrCreateConfig(path string) (config.Config, error) {
	cfg, err := config.Load(path)
	if err == nil {
		return cfg, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return config.Config{}, err
	}
	defaultRadio := config.RadioConfig{
		GPIO4Pin:      4,
		USBPort:       "",
		USBBaud:       9600,
		PiDMAPOCSAG:   false,
		PiCarrierHz:   169650000,
		PiDeviationHz: 4500,
		PocsagFreq:    0,
		PocsagBaud:    0,
		PocsagCapcode: "",
	}
	defaultCfg := config.Config{
		Edges: []core.CarrierEdge{
			{Name: "de-node01", URL: "https://de-node01.pagercast.com", Priority: 1},
		},
		Creds:      core.Credentials{Email: "user@example.com", Password: "change-me"},
		BackupPath: filepath.Join(filepath.Dir(path), "messages.jsonl"),
		Radio:      defaultRadio,
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return config.Config{}, err
	}
	data, err := json.MarshalIndent(defaultCfg, "", "  ")
	if err != nil {
		return config.Config{}, err
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return config.Config{}, err
	}
	return defaultCfg, nil
}
