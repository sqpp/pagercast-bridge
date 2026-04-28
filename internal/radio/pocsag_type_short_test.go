package radio

import "testing"

func TestPocsagTypeShort(t *testing.T) {
	tests := []struct {
		sum  PocsagSummary
		want string
	}{
		{PocsagSummary{}, ""},
		{PocsagSummary{HasPocsagBlock: true, Function: 1, FunctionName: "numeric"}, "1"},
		{PocsagSummary{HasPocsagBlock: true, Function: 3, FunctionName: "alphanumeric"}, "A1"},
		{PocsagSummary{HasPocsagBlock: true, Function: 1}, "1"},
		{PocsagSummary{HasPocsagBlock: true, Function: 3}, "A1"},
		{PocsagSummary{HasPocsagBlock: true, Function: 0}, "?"},
		{PocsagSummary{HasPocsagBlock: true, Function: 2, FunctionName: "tone"}, "T"},
	}
	for _, tc := range tests {
		if got := PocsagTypeShort(tc.sum); got != tc.want {
			t.Errorf("PocsagTypeShort(%+v) = %q, want %q", tc.sum, got, tc.want)
		}
	}
}
