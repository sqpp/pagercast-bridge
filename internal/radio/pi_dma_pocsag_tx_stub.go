//go:build !linux || !(arm || arm64)

package radio

import (
	"context"
	"fmt"
	"runtime"
)

// ErrPiDMAUnsupportedPlatform is returned when Pi DMA POCSAG is not built for this GOOS/GOARCH.
var ErrPiDMAUnsupportedPlatform = fmt.Errorf("Pi DMA POCSAG: unsupported on %s/%s (need linux/arm or linux/arm64)", runtime.GOOS, runtime.GOARCH)

// PiDMAPOCSAGTransmitter uses SoC DMA to modulate GPCLK for on-air POCSAG (implemented on linux/arm*).
type PiDMAPOCSAGTransmitter struct {
	CarrierHz  int64
	Deviation  float64
	PLLHz      int64
	SampleMult int // samples per POCSAG bit (default in Transmit if 0)
	Repeat     int
	DMAChannel int // BCM DMA channel (0 → platform default)
}

func (PiDMAPOCSAGTransmitter) Transmit(context.Context, []byte, int) error {
	return ErrPiDMAUnsupportedPlatform
}
