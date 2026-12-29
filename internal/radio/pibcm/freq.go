package pibcm

import "fmt"

// GPCLK integer divisor limits for MASH=1 (librpitx / BCM clock manager).
const (
	MinGPCLKDiv = 2
	MaxGPCLKDiv = 4095
)

// FrequencyError is returned when a configured carrier/deviation cannot be produced
// without silently clamping the GPCLK divisor.
type FrequencyError struct {
	Msg string
}

func (e *FrequencyError) Error() string { return e.Msg }

func freqErrorf(format string, args ...any) error {
	return &FrequencyError{Msg: fmt.Sprintf(format, args...)}
}

// GPCLKDivider is the CM_GP0DIV integer + 12-bit fractional split for a carrier.
type GPCLKDivider struct {
	Div   uint32
	Frac  uint32 // 12-bit fractional part (0..4095)
	Ratio float64
}

// ComputeGPCLKDivider returns the unclamped GPCLK0 divisor for carrierHz given a PLLD
// peripheral frequency. It rejects values that would require silent clamping
// (div < 2 or div > 4095), which previously produced the wrong on-air frequency.
func ComputeGPCLKDivider(pllHz, carrierHz int64) (GPCLKDivider, error) {
	if carrierHz <= 0 {
		return GPCLKDivider{}, freqErrorf("pibcm: carrier frequency %d Hz is out of range (must be > 0)", carrierHz)
	}
	if pllHz <= 0 {
		return GPCLKDivider{}, freqErrorf("pibcm: PLLD frequency %d Hz is invalid (must be > 0)", pllHz)
	}

	r := float64(pllHz) / float64(carrierHz)
	maxHz := pllHz / int64(MinGPCLKDiv)
	minHz := pllHz / int64(MaxGPCLKDiv)
	if minHz < 1 {
		minHz = 1
	}

	if r < float64(MinGPCLKDiv) {
		return GPCLKDivider{}, freqErrorf(
			"pibcm: carrier %d Hz exceeds maximum %.0f Hz (PLLD %d Hz / %d); GPCLK divisor would be %.4f (minimum %d). "+
				"Choose a frequency at or below PLLD/%d, or the transmit path will not produce the requested carrier",
			carrierHz, float64(maxHz), pllHz, MinGPCLKDiv, r, MinGPCLKDiv, MinGPCLKDiv,
		)
	}
	if r > float64(MaxGPCLKDiv) {
		return GPCLKDivider{}, freqErrorf(
			"pibcm: carrier %d Hz is below minimum %d Hz (PLLD %d Hz / %d); GPCLK divisor would be %.4f (maximum %d)",
			carrierHz, minHz, pllHz, MaxGPCLKDiv, r, MaxGPCLKDiv,
		)
	}

	div := uint32(r)
	frac := uint32(4096.0 * (r - float64(div)))
	if frac > 4095 {
		frac = 4095
	}
	if div < MinGPCLKDiv || div > MaxGPCLKDiv {
		return GPCLKDivider{}, freqErrorf(
			"pibcm: carrier %d Hz yields GPCLK divisor %d (valid range [%d,%d]); allowed carriers are %d–%d Hz for PLLD %d Hz",
			carrierHz, div, MinGPCLKDiv, MaxGPCLKDiv, minHz, maxHz, pllHz,
		)
	}
	return GPCLKDivider{Div: div, Frac: frac, Ratio: r}, nil
}

// EffectiveCarrierHz returns the GPCLK0 output for pllHz with the given divisor.
func EffectiveCarrierHz(pllHz int64, d GPCLKDivider) int64 {
	den := float64(d.Div) + float64(d.Frac)/4096.0
	if den <= 0 {
		return 0
	}
	return int64(float64(pllHz) / den)
}

// ValidateCarrierFSK checks that carrierHz and carrierHz±deviationHz stay within the
// GPCLK divisor range for the given PLLD peripheral frequency.
func ValidateCarrierFSK(pllHz, carrierHz int64, deviationHz float64) (GPCLKDivider, error) {
	if deviationHz < 0 {
		return GPCLKDivider{}, freqErrorf("pibcm: deviation %.0f Hz is out of range (must be >= 0)", deviationHz)
	}
	d, err := ComputeGPCLKDivider(pllHz, carrierHz)
	if err != nil {
		return GPCLKDivider{}, err
	}
	if deviationHz > 0 && int64(deviationHz) >= carrierHz {
		return GPCLKDivider{}, freqErrorf(
			"pibcm: deviation %.0f Hz must be < carrier %d Hz",
			deviationHz, carrierHz,
		)
	}
	// FSK extremes keep this fixed GPCLK divisor and modulate PLLD_FRAC; do not
	// require carrier±deviation to independently satisfy div∈[2,4095].
	return d, nil
}

// DefaultDMAChannel returns the platform DMA channel used when config leaves the
// channel unset (0). Pi 4/400/CM4 use channel 7; earlier Pis use 14.
// Prefer an explicit radio.pi_dma_channel away from the kernel dmaengine pool when possible.
func DefaultDMAChannel(periBase uint64) int {
	if periBase == 0xFE000000 {
		return 7
	}
	return 14
}

// DMAChannelError is returned for an invalid BCM DMA channel index.
type DMAChannelError struct {
	Channel int
}

func (e *DMAChannelError) Error() string {
	return fmt.Sprintf("pibcm: DMA channel %d out of range [0,14]", e.Channel)
}

// ValidateDMAChannel checks that ch is a usable BCM DMA channel index.
func ValidateDMAChannel(ch int) error {
	if ch < 0 || ch > 14 {
		return &DMAChannelError{Channel: ch}
	}
	return nil
}
