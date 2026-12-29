//go:build linux && (arm || arm64)

package pibcm

import (
	"fmt"

	"golang.org/x/sys/unix"
)

// CarrierProbe holds live PLLD / GPCLK planning info for logging.
type CarrierProbe struct {
	PLLDHz         int64
	CarrierHz      int64
	EffectiveHz    int64
	Div            uint32
	Frac           uint32
	Ratio          float64
	Clamped        bool
	DMAChannel     int
	PeripheralBase uint64
}

// ProbeCarrier reads PLLD from /dev/mem and returns the divisor setupGP0Clock will program
// (including legacy clamp). Does not change hardware state.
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
		Ratio:          d.Ratio,
		Clamped:        d.Clamped,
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

// FormatClampWarning returns the startup WARNING when the legacy GPCLK divisor clamp applies.
func FormatClampWarning(p CarrierProbe) string {
	return fmt.Sprintf(
		"warning – GPCLK divisor clamped for requested carrier %d Hz (PLLD=%d Hz, unclamped ratio=%.4f, effective div=%d+%d/4096)",
		p.CarrierHz, p.PLLDHz, p.Ratio, p.Div, p.Frac,
	)
}
