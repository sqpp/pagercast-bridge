package radio

import (
	"context"
)

type Service struct {
	gpio4 Transmitter
	usb   Transmitter
	piAir Transmitter // optional; nil disables Pi DMA air path
}

func NewService(gpio4, usb Transmitter, piAir Transmitter) *Service {
	return &Service{gpio4: gpio4, usb: usb, piAir: piAir}
}

// TransmitResult reports per-target errors from a transmit attempt (all configured paths are tried).
type TransmitResult struct {
	GPIO4Err  error
	USBErr    error
	PiAirErr  error
	PiAirUsed bool
}

// TransmitAll sends the same payload to GPIO4, USB, and Pi DMA (if configured).
// pocsagBaud is the over-the-air POCSAG rate (512/1200/2400); GPIO uses it for bit timing, USB ignores it.
func (s *Service) TransmitAll(ctx context.Context, payload []byte, pocsagBaud int) TransmitResult {
	r := TransmitResult{
		GPIO4Err: s.gpio4.Transmit(ctx, payload, pocsagBaud),
		USBErr:   s.usb.Transmit(ctx, payload, pocsagBaud),
	}
	if s.piAir != nil {
		r.PiAirUsed = true
		r.PiAirErr = s.piAir.Transmit(ctx, payload, pocsagBaud)
	}
	return r
}
