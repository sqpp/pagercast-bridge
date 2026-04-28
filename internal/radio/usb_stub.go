//go:build !linux && !windows

package radio

import (
	"context"
	"fmt"
	"runtime"
)

func (USBTransmitter) Transmit(_ context.Context, _ []byte, _ int) error {
	return fmt.Errorf("usb radio not supported on %s", runtime.GOOS)
}
