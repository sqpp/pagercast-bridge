//go:build !linux || !(arm || arm64)

package pibcm

import "fmt"

// CarrierProbe is a placeholder on non-Pi builds.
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

// ProbeCarrier reports that the BCM path is unavailable on this platform.
func ProbeCarrier(carrierHz int64, deviationHz float64, dmaChannel int) (CarrierProbe, error) {
	return CarrierProbe{}, fmt.Errorf("pibcm: ProbeCarrier requires linux/arm or linux/arm64")
}

// FormatProbe returns a one-line summary for startup logs.
func FormatProbe(p CarrierProbe) string {
	return fmt.Sprintf("carrier %d Hz (dma_ch=%d)", p.CarrierHz, p.DMAChannel)
}

// FormatClampWarning returns the startup WARNING when the legacy GPCLK divisor clamp applies.
func FormatClampWarning(p CarrierProbe) string {
	return fmt.Sprintf(
		"warning – GPCLK divisor clamped for requested carrier %d Hz (PLLD=%d Hz, unclamped ratio=%.4f, effective div=%d+%d/4096)",
		p.CarrierHz, p.PLLDHz, p.Ratio, p.Div, p.Frac,
	)
}
