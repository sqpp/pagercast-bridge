package ui

import (
	"os"
	"strings"

	"golang.org/x/term"
)

// StdoutSupportsColor is true when stdout is a terminal and NO_COLOR is unset.
func StdoutSupportsColor() bool {
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	return term.IsTerminal(int(os.Stdout.Fd()))
}

// Ansi provides optional ANSI styling for the console UI.
type Ansi struct {
	enabled bool
}

func NewAnsi(enabled bool) Ansi {
	return Ansi{enabled: enabled}
}

func (a Ansi) wrap(code, s string) string {
	if !a.enabled || s == "" {
		return s
	}
	return code + s + "\033[0m"
}

func (a Ansi) Bold(s string) string    { return a.wrap("\033[1m", s) }
func (a Ansi) Dim(s string) string     { return a.wrap("\033[2m", s) }
func (a Ansi) Green(s string) string   { return a.wrap("\033[32m", s) }
func (a Ansi) Yellow(s string) string  { return a.wrap("\033[33m", s) }
func (a Ansi) Red(s string) string     { return a.wrap("\033[31m", s) }
func (a Ansi) Cyan(s string) string    { return a.wrap("\033[36m", s) }
func (a Ansi) Blue(s string) string    { return a.wrap("\033[34m", s) }
func (a Ansi) Magenta(s string) string { return a.wrap("\033[35m", s) }
func (a Ansi) Gray(s string) string    { return a.wrap("\033[90m", s) }

// DimBlock wraps a multi-line string in dim styling (for radio detail).
func (a Ansi) DimBlock(s string) string {
	if !a.enabled || strings.TrimSpace(s) == "" {
		return s
	}
	return "\033[90m" + s + "\033[0m"
}
