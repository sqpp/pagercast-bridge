package radio

import (
	"encoding/binary"
	"errors"
	"testing"
)

func TestForEachPocsagGPIOBit_orderAndInvert(t *testing.T) {
	payload := make([]byte, 4)
	binary.BigEndian.PutUint32(payload, 0x80000000)
	var got []int
	err := forEachPocsagGPIOBit(payload, func(bit int) error {
		got = append(got, bit)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 32 {
		t.Fatalf("want 32 bits, got %d", len(got))
	}
	inv := ^uint32(0x80000000)
	for i := 0; i < 32; i++ {
		want := int((inv >> (31 - i)) & 1)
		if got[i] != want {
			t.Fatalf("bit %d: want %d got %d", i, want, got[i])
		}
	}
}

func TestForEachPocsagGPIOBit_badLength(t *testing.T) {
	err := forEachPocsagGPIOBit([]byte{1, 2, 3}, func(int) error { return nil })
	if !errors.Is(err, ErrGPIOPacketLength) {
		t.Fatalf("expected ErrGPIOPacketLength, got %v", err)
	}
}
