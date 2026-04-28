//go:build !linux

package radio

import "context"

func (g GPIO4Transmitter) Transmit(_ context.Context, _ []byte, _ int) error {
	if g.SkipNRZ {
		return ErrGPIOSkippedPiDMA
	}
	return ErrGPIOUnsupported
}
