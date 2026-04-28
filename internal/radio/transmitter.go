package radio

import "context"

// Transmitter sends a raw POCSAG frame (preamble + 32-bit BE codewords from packet_base64).
// pocsagBaud is 512, 1200, or 2400; implementations that do not modulate (e.g. USB raw bytes) may ignore it.
type Transmitter interface {
	Transmit(ctx context.Context, payload []byte, pocsagBaud int) error
}
