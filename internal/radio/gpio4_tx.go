package radio

import "errors"

// ErrGPIOUnsupported is returned by GPIO4Transmitter on platforms without sysfs GPIO (e.g. Windows).
var ErrGPIOUnsupported = errors.New("GPIO not supported on this platform")

// ErrGPIOSysfsNotAvailable is returned on Linux when /sys/class/gpio is missing (common on newer
// Pi OS / kernels; use radio.usb_port or a gpiochip-based tool instead of this sysfs toy driver).
var ErrGPIOSysfsNotAvailable = errors.New("sysfs GPIO not available (kernel has no /sys/class/gpio)")

// ErrGPIOSkippedPiDMA is returned when GPIO NRZ is disabled because Pi DMA→GPCLK owns the RF path.
var ErrGPIOSkippedPiDMA = errors.New("GPIO NRZ skipped (Pi DMA POCSAG enabled)")

// GPIO4Transmitter drives Linux GPIO (sysfs or gpiochip) with NRZ timing at pocsagBaud
// (BE codewords, MSB first, per-word invert — common POCSAG NRZ emitter ordering).
// When SkipNRZ is true (radio.pi_dma_pocsag), Transmit returns ErrGPIOSkippedPiDMA.
type GPIO4Transmitter struct {
	Pin     int
	SkipNRZ bool
}
