package pibcm

import "testing"

func TestComputeGPCLKDividerValid(t *testing.T) {
	const pll = int64(750_000_000)
	d, err := ComputeGPCLKDivider(pll, 169_650_000)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if d.Clamped {
		t.Fatal("expected unclamped divisor for 169.65 MHz")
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

func TestComputeGPCLKDividerClampsAboveHalfPLLD(t *testing.T) {
	const pll = int64(750_000_000)
	const carrier = int64(462_825_000)
	d, err := ComputeGPCLKDivider(pll, carrier)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !d.Clamped {
		t.Fatal("expected Clamped for carrier > PLLD/2")
	}
	if d.Div != 2 {
		t.Fatalf("div=%d want 2 (legacy clamp)", d.Div)
	}
	// Bit-identical to historical math: frac from unclamped ratio, div forced to 2.
	r := float64(pll) / float64(carrier)
	wantFrac := uint32(4096 * (r - float64(uint32(r))))
	if d.Frac != wantFrac {
		t.Fatalf("frac=%d want %d (legacy unclamped-ratio frac)", d.Frac, wantFrac)
	}
}

func TestComputeGPCLKDividerClampsTooLow(t *testing.T) {
	const pll = int64(750_000_000)
	d, err := ComputeGPCLKDivider(pll, 100) // far below pll/4095
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !d.Clamped || d.Div != 4095 || d.Frac != 0 {
		t.Fatalf("got div=%d frac=%d clamped=%v want div=4095 frac=0 clamped", d.Div, d.Frac, d.Clamped)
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

func TestValidateCarrierFSK(t *testing.T) {
	const pll = int64(750_000_000)
	if _, err := ValidateCarrierFSK(pll, 169_650_000, 4500); err != nil {
		t.Fatalf("valid FSK: %v", err)
	}
	d, err := ValidateCarrierFSK(pll, 462_825_000, 4500)
	if err != nil {
		t.Fatalf("UHF carrier must not error: %v", err)
	}
	if !d.Clamped {
		t.Fatal("expected clamp warning path for 462.825 MHz")
	}
	if _, err := ValidateCarrierFSK(pll, 169_650_000, -1); err == nil {
		t.Fatal("expected error for negative deviation")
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
