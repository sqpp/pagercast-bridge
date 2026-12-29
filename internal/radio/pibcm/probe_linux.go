//go:build linux && (arm || arm64)

package pibcm

import (
	"fmt"

	"golang.org/x/sys/unix"
)

// CarrierProbe holds live PLLD / GPCLK planning info for logging and validation.
type CarrierProbe struct {
	PLLDHz         int64
	CarrierHz      int64
	EffectiveHz    int64
	Div            uint32
	Frac           uint32
	DMAChannel     int
	PeripheralBase uint64
}

// ProbeCarrier reads PLLD from /dev/mem, validates carrierHz (±deviation), and
// returns the divisor that setupGP0Clock will program. Does not change hardware state.
func ProbeCarrier(carrierHz int64, deviationHz float64, dmaChannel int) (CarrierProbe, error) {
	base, err := PeripheralBase()
	if err != nil {
		return CarrierProbe{}, err
	}
	ch := dmaChannel
	if ch == 0 {
		ch = DefaultDMAChannel(base)
	}
	if err := ValidateDMAChannel(ch); err != nil {
		return CarrierProbe{}, err
	}

	clkRegs, clkRaw, clkf, err := MapPeripheralRange(base, OffCLK, OffCLKLen)
	if err != nil {
		return CarrierProbe{}, err
	}
	defer func() {
		_ = unix.Munmap(clkRaw)
		_ = clkf.Close()
	}()

	pllHz := readPLLDPeriphHz(clkRegs)
	d, err := ValidateCarrierFSK(pllHz, carrierHz, deviationHz)
	if err != nil {
		return CarrierProbe{}, err
	}
	return CarrierProbe{
		PLLDHz:         pllHz,
		CarrierHz:      carrierHz,
		EffectiveHz:    EffectiveCarrierHz(pllHz, d),
		Div:            d.Div,
		Frac:           d.Frac,
		DMAChannel:     ch,
		PeripheralBase: base,
	}, nil
}

// FormatProbe returns a one-line summary for startup logs.
func FormatProbe(p CarrierProbe) string {
	return fmt.Sprintf(
		"carrier %d Hz (effective %d Hz, GPCLK div=%d+%d/4096, PLLD=%d Hz, dma_ch=%d)",
		p.CarrierHz, p.EffectiveHz, p.Div, p.Frac, p.PLLDHz, p.DMAChannel,
	)
}
