package radio

import (
	"encoding/binary"
	"errors"
	"fmt"
)

// ErrGPIOPacketLength means the decoded frame is not a sequence of 32-bit big-endian codewords.
var ErrGPIOPacketLength = errors.New("pocsag frame length must be a multiple of 4 bytes")

// clampPocsagBaud returns a valid POCSAG air rate; unknown values default to 1200.
func clampPocsagBaud(b int) int {
	switch b {
	case 512, 1200, 2400:
		return b
	default:
		return 1200
	}
}

// forEachPocsagGPIOBit walks the frame for NRZ POCSAG: each 32-bit word is big-endian
// (as from github.com/sqpp/pocsag-golang CreatePOCSAGBurst), MSB (bit 31) first,
// each word bitwise-inverted before emission (common fixed-polarity POCSAG NRZ order).
func forEachPocsagGPIOBit(payload []byte, fn func(bit int) error) error {
	if len(payload)%4 != 0 {
		return fmt.Errorf("%w (got %d bytes)", ErrGPIOPacketLength, len(payload))
	}
	for off := 0; off < len(payload); off += 4 {
		w := binary.BigEndian.Uint32(payload[off : off+4])
		w = ^w
		for b := 31; b >= 0; b-- {
			if err := fn(int((w >> uint(b)) & 1)); err != nil {
				return err
			}
		}
	}
	return nil
}
