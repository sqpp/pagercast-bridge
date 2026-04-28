package pocsag

import "testing"

func TestValidCapcode_reservedLow(t *testing.T) {
	for _, n := range []uint32{0, 1, 7} {
		if ValidCapcode(n) {
			t.Fatalf("%d must be invalid", n)
		}
	}
	if !ValidCapcode(8) {
		t.Fatal("8 must be valid")
	}
}

func TestValidCapcode_reservedMid(t *testing.T) {
	if ValidCapcode(2007664) || ValidCapcode(2007671) {
		t.Fatal("2007664–2007671 must be invalid")
	}
	if !ValidCapcode(2007663) || !ValidCapcode(2007672) {
		t.Fatal("adjacent codes should be valid")
	}
}

func TestValidCapcode_high(t *testing.T) {
	if ValidCapcode(2097144) {
		t.Fatal("2097144+ must be invalid")
	}
	if !ValidCapcode(2097143) {
		t.Fatal("2097143 must be valid")
	}
}

func TestSanitizeCapcodeString(t *testing.T) {
	if SanitizeCapcodeString("  1234567  ") != "1234567" {
		t.Fatal("expected 1234567")
	}
	if SanitizeCapcodeString("1") != "" {
		t.Fatal("1 is in reserved block 0–7")
	}
	if SanitizeCapcodeString("12a34") != "" {
		t.Fatal("non-digits rejected")
	}
}
