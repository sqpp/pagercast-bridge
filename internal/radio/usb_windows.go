//go:build windows

package radio

import (
	"context"
	"strconv"
	"strings"

	"go.bug.st/serial"
)

func (u USBTransmitter) Transmit(_ context.Context, payload []byte, _ int) error {
	if strings.TrimSpace(u.Device) == "" {
		return ErrUSBNotConfigured
	}
	baud := u.Baud
	if baud <= 0 {
		baud = 9600
	}
	mode := &serial.Mode{BaudRate: baud}
	p, err := serial.Open(windowsSerialPortName(strings.TrimSpace(u.Device)), mode)
	if err != nil {
		return err
	}
	defer p.Close()
	if _, err := p.Write(payload); err != nil {
		return err
	}
	return p.Drain()
}

func windowsSerialPortName(device string) string {
	s := strings.TrimSpace(device)
	if strings.HasPrefix(strings.ToUpper(s), `\\.\`) {
		return s
	}
	const prefix = "COM"
	if len(s) < len(prefix)+1 || !strings.EqualFold(s[:len(prefix)], prefix) {
		return s
	}
	n, err := strconv.Atoi(s[len(prefix):])
	if err != nil || n < 1 {
		return s
	}
	if n >= 10 {
		return `\\.\COM` + strconv.Itoa(n)
	}
	return s
}
