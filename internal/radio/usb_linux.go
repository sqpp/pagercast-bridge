//go:build linux

package radio

import (
	"context"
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
	p, err := serial.Open(strings.TrimSpace(u.Device), mode)
	if err != nil {
		return err
	}
	defer p.Close()
	if _, err := p.Write(payload); err != nil {
		return err
	}
	return p.Drain()
}
