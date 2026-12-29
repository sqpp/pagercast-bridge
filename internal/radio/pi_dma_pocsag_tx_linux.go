//go:build linux && (arm || arm64)

package radio

import (
	"context"
	"fmt"
	"time"

	"pagerbridge/internal/radio/pibcm"
)

// PiDMAPOCSAGTransmitter drives GPCLK via the BCM DMA engine (librpitx-style fmdmasync path).
// Requires root (or sufficient capability) for /dev/mem and /dev/vcio.
type PiDMAPOCSAGTransmitter struct {
	CarrierHz  int64   // RF center frequency in Hz (e.g. 144800000)
	Deviation  float64 // FSK peak deviation in Hz (0 → default 4500)
	PLLHz      int64   // PLL reference used for divisor math (0 → default 1e9)
	SampleMult int     // DMA samples per POCSAG bit (0 → auto from baud)
	Repeat     int     // Number of times to repeat transmission (0 → default 4)
	DMAChannel int     // BCM DMA channel (0 → platform default via pibcm.DefaultDMAChannel)
}

// Transmit emits the POCSAG frame as FSK on the carrier using a DMA-fed GPCLK0 divisor stream.
func (t PiDMAPOCSAGTransmitter) Transmit(ctx context.Context, payload []byte, pocsagBaud int) error {
	if t.CarrierHz <= 0 {
		return fmt.Errorf("pi dma pocsag: CarrierHz must be > 0")
	}
	dev := t.Deviation
	if dev <= 0 {
		dev = 4500
	}
	baud := clampPocsagBaud(pocsagBaud)
	if len(payload)%4 != 0 {
		return fmt.Errorf("pi dma pocsag: %w", ErrGPIOPacketLength)
	}
	repeat := t.Repeat
	if repeat <= 0 {
		repeat = 4
	}
	bitCount := len(payload) * 8 // NRZ: 32 bits per 4-byte codeword
	spb := t.SampleMult
	if spb <= 0 {
		spb = 1
		if baud >= 1200 {
			spb = 6
		}
		if baud >= 2400 {
			spb = 4
		}
		if baud <= 512 {
			spb = 12
		}
	}
	for bitCount*repeat*spb > pibcm.MaxFMDMASamples {
		if spb > 1 {
			spb--
		} else if repeat > 1 {
			repeat--
		} else {
			break
		}
	}
	if bitCount*repeat*spb > pibcm.MaxFMDMASamples {
		return fmt.Errorf("pi dma pocsag: frame too long even at 1 sample/bit and 1 repeat (%d bits, max %d samples)",
			bitCount, pibcm.MaxFMDMASamples)
	}

	var bits []float64
	for r := 0; r < repeat; r++ {
		err := forEachPocsagGPIOBit(payload, func(bit int) error {
			v := -1.0
			if bit != 0 {
				v = 1.0
			}
			for i := 0; i < spb; i++ {
				bits = append(bits, v)
			}
			return nil
		})
		if err != nil {
			return err
		}
	}
	n := len(bits)
	if n == 0 {
		return fmt.Errorf("pi dma pocsag: no bits")
	}
	if n > pibcm.MaxFMDMASamples {
		return fmt.Errorf("pi dma pocsag: frame too long for dma buffer (%d samples, max %d)", n, pibcm.MaxFMDMASamples)
	}

	paceHz := baud * spb
	sess, err := pibcm.OpenFMSession(n, paceHz, t.CarrierHz, t.DMAChannel)
	if err != nil {
		return fmt.Errorf("pi dma pocsag: %w", err)
	}
	defer sess.Close()

	sess.FillPLLDFracWords(t.CarrierHz, dev, bits)

	// Duration guard: a bit longer than air time.
	air := time.Duration(float64(time.Second) * float64(n) / float64(baud*spb))
	timeout := air + 2*time.Second
	if timeout < 3*time.Second {
		timeout = 3 * time.Second
	}
	if err := sess.Run(ctx, timeout); err != nil {
		return fmt.Errorf("pi dma pocsag: %w", err)
	}
	return nil
}
