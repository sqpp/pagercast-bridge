package pibcm

import "fmt"

// GPCLK integer divisor limits for MASH=1 (librpitx / BCM clock manager).
const (
	MinGPCLKDiv = 2
	MaxGPCLKDiv = 4095
)

// FrequencyError is returned only for non-positive carrier/PLLD or negative deviation.
type FrequencyError struct {
	Msg string
}

func (e *FrequencyError) Error() string { return e.Msg }

func freqErrorf(format string, args ...any) error {
	return &FrequencyError{Msg: fmt.Sprintf(format, args...)}
}

// GPCLKDivider is the CM_GP0DIV integer + 12-bit fractional split for a carrier.
type GPCLKDivider struct {
	Div     uint32
	Frac    uint32 // 12-bit fractional part (0..4095)
	Ratio   float64
	Clamped bool // true when div was forced into [2,4095] (legacy librpitx-style clamp)
}

// ComputeGPCLKDivider returns the GPCLK0 divisor for carrierHz given a PLLD peripheral
// frequency, using the historical clamp: div forced into [2,4095] (and frac cleared when
// clamping high). Callers that need a warning can check Clamped.
func ComputeGPCLKDivider(pllHz, carrierHz int64) (GPCLKDivider, error) {
	if carrierHz <= 0 {
		return GPCLKDivider{}, freqErrorf("pibcm: carrier frequency %d Hz is out of range (must be > 0)", carrierHz)
	}
	if pllHz <= 0 {
		return GPCLKDivider{}, freqErrorf("pibcm: PLLD frequency %d Hz is invalid (must be > 0)", pllHz)
	}

	r := float64(pllHz) / float64(carrierHz)
	div := uint32(r)
	frac := uint32(4096 * (r - float64(div)))
	clamped := false
	if div < 2 {
		div = 2
		clamped = true
		// frac retained from the unclamped ratio (matches prior setupGP0Clock / FillPLLDFracWords).
	}
	if div > 4095 {
		div = 4095
		frac = 0
		clamped = true
	}
	return GPCLKDivider{Div: div, Frac: frac, Ratio: r, Clamped: clamped}, nil
}

// EffectiveCarrierHz returns the GPCLK0 output for pllHz with the given divisor.
func EffectiveCarrierHz(pllHz int64, d GPCLKDivider) int64 {
	den := float64(d.Div) + float64(d.Frac)/4096.0
	if den <= 0 {
		return 0
	}
	return int64(float64(pllHz) / den)
}

// ValidateCarrierFSK checks carrier/deviation basics and returns the (possibly clamped) divider.
// Out-of-range carriers are not rejected; only carrier<=0, pll<=0, or deviation<0 error.
func ValidateCarrierFSK(pllHz, carrierHz int64, deviationHz float64) (GPCLKDivider, error) {
	if deviationHz < 0 {
		return GPCLKDivider{}, freqErrorf("pibcm: deviation %.0f Hz is out of range (must be >= 0)", deviationHz)
	}
	return ComputeGPCLKDivider(pllHz, carrierHz)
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
