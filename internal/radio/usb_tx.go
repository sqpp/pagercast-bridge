package radio

import "errors"

// ErrUSBNotConfigured is returned when usb_port is empty (USB serial disabled).
var ErrUSBNotConfigured = errors.New("USB serial not configured (empty usb_port)")

// USBTransmitter sends raw POCSAG frame bytes over a USB serial device (Linux: /dev/ttyUSB*, etc.; Windows: COMn).
// Transmit's pocsagBaud argument is ignored; serial line rate is Baud.
type USBTransmitter struct {
	Device string
	Baud   int // Serial bitrate (used on Linux and Windows).
}
