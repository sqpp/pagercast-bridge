package pibcm

import "testing"

func TestComputeGPCLKDividerValid(t *testing.T) {
	const pll = int64(750_000_000)
	d, err := ComputeGPCLKDivider(pll, 169_650_000)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if d.Div < MinGPCLKDiv || d.Div > MaxGPCLKDiv {
		t.Fatalf("div=%d out of range", d.Div)
	}
	eff := EffectiveCarrierHz(pll, d)
	// 12-bit FRAC quantizes the divisor; ~10 kHz absolute error is normal at VHF.
	if abs64(eff-169_650_000) > 15_000 {
		t.Fatalf("effective=%d want ~169650000 (div=%d frac=%d)", eff, d.Div, d.Frac)
	}
}

func TestComputeGPCLKDividerRejectsAboveHalfPLLD(t *testing.T) {
	const pll = int64(750_000_000)
	// Live-config-style UHF carrier that previously clamped to div=2.
	_, err := ComputeGPCLKDivider(pll, 462_825_000)
	if err == nil {
		t.Fatal("expected error for carrier > PLLD/2")
	}
}

func TestComputeGPCLKDividerRejectsNonPositive(t *testing.T) {
	if _, err := ComputeGPCLKDivider(750_000_000, 0); err == nil {
		t.Fatal("expected error for carrier 0")
	}
	if _, err := ComputeGPCLKDivider(750_000_000, -1); err == nil {
		t.Fatal("expected error for negative carrier")
	}
	if _, err := ComputeGPCLKDivider(0, 100_000_000); err == nil {
		t.Fatal("expected error for pll 0")
	}
}

func TestComputeGPCLKDividerRejectsTooLow(t *testing.T) {
	const pll = int64(750_000_000)
	_, err := ComputeGPCLKDivider(pll, 100) // far below pll/4095
	if err == nil {
		t.Fatal("expected error for too-low carrier")
	}
}

func TestValidateCarrierFSK(t *testing.T) {
	const pll = int64(750_000_000)
	if _, err := ValidateCarrierFSK(pll, 169_650_000, 4500); err != nil {
		t.Fatalf("valid FSK: %v", err)
	}
	// Near PLLD/2: center must be valid; ±deviation is via PLLD_FRAC, not a new GPCLK div.
	maxCarrier := pll / int64(MinGPCLKDiv)
	if _, err := ValidateCarrierFSK(pll, maxCarrier, 4500); err != nil {
		t.Fatalf("carrier at PLLD/2 with deviation: %v", err)
	}
	if _, err := ValidateCarrierFSK(pll, 169_650_000, -1); err == nil {
		t.Fatal("expected error for negative deviation")
	}
	if _, err := ValidateCarrierFSK(pll, 5_000, 6_000); err == nil {
		t.Fatal("expected error when deviation >= carrier")
	}
}

func TestDefaultDMAChannel(t *testing.T) {
	if ch := DefaultDMAChannel(0xFE000000); ch != 7 {
		t.Fatalf("Pi4 default=%d want 7", ch)
	}
	if ch := DefaultDMAChannel(0x3F000000); ch != 14 {
		t.Fatalf("Pi3 default=%d want 14", ch)
	}
}

func TestValidateDMAChannel(t *testing.T) {
	if err := ValidateDMAChannel(0); err != nil {
		t.Fatal(err)
	}
	if err := ValidateDMAChannel(14); err != nil {
		t.Fatal(err)
	}
	if err := ValidateDMAChannel(15); err == nil {
		t.Fatal("expected error for channel 15")
	}
	if err := ValidateDMAChannel(-1); err == nil {
		t.Fatal("expected error for channel -1")
	}
}

func abs64(v int64) int64 {
	if v < 0 {
		return -v
	}
	return v
}
