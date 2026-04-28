package pocsag

import (
	"strconv"
	"strings"
)

// ValidCapcode reports whether n is a valid POCSAG capcode (21-bit address space).
// Reserved / invalid blocks per common paging references (e.g. Motorola Advisor
// programming notes — invalid codes include 0000000–0000007, 2007664–2007671,
// 2045056–2045063, and 2097144+).
func ValidCapcode(n uint32) bool {
	if n <= 7 {
		return false
	}
	if n >= 2007664 && n <= 2007671 {
		return false
	}
	if n >= 2045056 && n <= 2045063 {
		return false
	}
	if n >= 2097144 {
		return false
	}
	return true
}

// ParseCapcode parses a base-10 decimal capcode string. ok is false if empty,
// non-digit, out of range, or in a reserved invalid block.
func ParseCapcode(s string) (n uint32, ok bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return 0, false
		}
	}
	u, err := strconv.ParseUint(s, 10, 32)
	if err != nil {
		return 0, false
	}
	n = uint32(u)
	if !ValidCapcode(n) {
		return 0, false
	}
	return n, true
}

// SanitizeCapcodeString returns canonical decimal text if s is a valid capcode, else "".
func SanitizeCapcodeString(s string) string {
	n, ok := ParseCapcode(s)
	if !ok {
		return ""
	}
	return strconv.FormatUint(uint64(n), 10)
}
