package ui

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"pagerbridge/internal/core"
	"pagerbridge/internal/socket"
)

// ansiOpenBaudBand picks a background for the baud segment (PagerCast-style: 512 blue, 1200 green, 2400 red).
func ansiOpenBaudBand(baud int) string {
	switch baud {
	case 512:
		return "\033[44m\033[97m\033[1m" // blue
	case 2400:
		return "\033[41m\033[97m\033[1m" // red
	case 1200:
		return "\033[42m\033[97m\033[1m" // green
	default:
		return "\033[42m\033[97m\033[1m" // default green
	}
}

// ansiOpenBrightGreyBar is a light grey / near-white background for the IN / timestamp segment.
const ansiOpenBrightGreyBar = "\033[107m\033[30m"

func truncateRunes(s string, max int) string {
	if max < 1 {
		return ""
	}
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	var b strings.Builder
	n := 0
	for _, r := range s {
		if n >= max-1 {
			break
		}
		b.WriteRune(r)
		n++
	}
	b.WriteRune('…')
	return b.String()
}

func buildPocsagRightSegment(rightMax int, from, tsLong, tsShort string) string {
	try := func(fromDisp, ts string) (string, bool) {
		fd := strings.TrimSpace(fromDisp)
		if fd == "" {
			fd = "—"
		}
		prefix := fmt.Sprintf(" IN: %s ", fd)
		need := utf8.RuneCountInString(prefix) + utf8.RuneCountInString(ts)
		if need > rightMax {
			return "", false
		}
		pad := rightMax - need
		return prefix + strings.Repeat(" ", pad) + ts, true
	}

	midBody := strings.TrimSpace(from)
	if s, ok := try(midBody, tsLong); ok {
		return s
	}
	if s, ok := try(midBody, tsShort); ok {
		return s
	}
	maxFrom := utf8.RuneCountInString(midBody)
	for maxFrom >= 1 {
		body := truncateRunes(midBody, maxFrom)
		if s, ok := try(body, tsShort); ok {
			return s
		}
		maxFrom--
	}
	ts := tsShort
	if utf8.RuneCountInString(ts) > rightMax {
		ts = truncateRunes(ts, rightMax)
	}
	pad := rightMax - utf8.RuneCountInString(ts)
	if pad < 0 {
		pad = 0
	}
	return strings.Repeat(" ", pad) + ts
}

// renderPocsagBannerLine returns one logical line (no newline). width is display columns (already margin-adjusted if desired).
func renderPocsagBannerLine(a Ansi, msg core.Message, width int) string {
	if width < 32 {
		width = 32
	}
	baud := msg.CliPocsagBaud
	tag := msg.CliPocsagTag
	from := strings.TrimSpace(msg.From)
	if from == "" {
		from = "—"
	}
	left := fmt.Sprintf(" %d %s ", baud, tag)
	vLeft := utf8.RuneCountInString(left)
	if vLeft >= width {
		left = truncateRunes(left, width-2) + " "
		vLeft = utf8.RuneCountInString(left)
	}
	tsLong := "—"
	tsShort := "—"
	if !msg.ReceivedAt.IsZero() {
		tsLong = msg.ReceivedAt.Format("2006.01.02 15:04:05")
		tsShort = msg.ReceivedAt.Format("15:04:05")
	}
	rightMax := width - vLeft
	if rightMax < 1 {
		rightMax = 1
	}
	right := buildPocsagRightSegment(rightMax, from, tsLong, tsShort)
	if !a.enabled {
		return left + right
	}
	openLeft := ansiOpenBaudBand(baud)
	return openLeft + left + "\033[0m" + ansiOpenBrightGreyBar + right + "\033[0m"
}

// renderSeparator returns a horizontal rule of exactly width runes (dim when color enabled).
func renderSeparator(a Ansi, width int) string {
	if width < 8 {
		width = 8
	}
	const runeBar = '─'
	if !a.enabled {
		return strings.Repeat("-", width)
	}
	s := strings.Repeat(string(runeBar), width)
	return a.Dim(s)
}

// renderStatus returns the socket status block (no trailing newline).
func renderStatus(a Ansi, st socket.Status) string {
	state := string(st.State)
	var painted string
	switch st.State {
	case core.SocketOnline:
		painted = a.Green(state)
	case core.SocketDegraded:
		painted = a.Yellow(state)
	case core.SocketOffline:
		painted = a.Red(state)
	case core.SocketConnecting:
		painted = a.Cyan(state)
	default:
		painted = a.Bold(state)
	}
	edge := strings.TrimSpace(st.ActiveEdge)
	if edge == "" {
		edge = "—"
	}
	err := strings.TrimSpace(st.Error)
	var b strings.Builder
	b.WriteString(a.Dim("socket"))
	b.WriteString("  ")
	b.WriteString(painted)
	b.WriteString("  ")
	b.WriteString(a.Dim("edge"))
	b.WriteString(" ")
	b.WriteString(a.Bold(edge))

	phone := strings.TrimSpace(st.Phone)
	ric := strings.TrimSpace(st.Ric)
	if phone != "" || ric != "" {
		b.WriteString("  ")
		if phone != "" {
			b.WriteString(a.Blue(phone))
		}
		if phone != "" && ric != "" {
			b.WriteString(" ")
			b.WriteString(a.Dim("+"))
			b.WriteString(" ")
		}
		if ric != "" {
			b.WriteString(a.Dim("ric"))
			b.WriteString(" ")
			b.WriteString(a.Bold(ric))
		}
	}

	if err != "" || Debug {
		b.WriteByte('\n')
		b.WriteString(a.Dim("detail"))
		b.WriteString(" ")
		if err != "" {
			b.WriteString(a.Red(err))
		} else if Debug {
			b.WriteString(a.Dim("(none)"))
		}
	}
	return b.String()
}

// renderMessageBlock returns lines for one message (no trailing separator). width drives POCSAG banner layout.
func renderMessageBlock(a Ansi, msg core.Message, width int) string {
	var lines []string
	add := func(s string) {
		if strings.TrimSpace(s) != "" {
			lines = append(lines, s)
		}
	}

	if msg.CliPocsagTag != "" && msg.CliPocsagBaud > 0 {
		add(renderPocsagBannerLine(a, msg, width))
	} else {
		ts := msg.ReceivedAt.Format("15:04:05")
		if msg.ReceivedAt.IsZero() {
			ts = "—"
		}
		edge := strings.TrimSpace(msg.EdgeName)
		if edge == "" {
			edge = "—"
		}
		add(fmt.Sprintf("%s  %s  %s",
			a.Magenta("message"),
			a.Dim(ts),
			a.Cyan(edge),
		))
	}

	from := strings.TrimSpace(msg.From)
	text := strings.TrimSpace(msg.Text)
	if msg.CliPocsagTag == "" || msg.CliPocsagBaud <= 0 {
		if from != "" {
			add(fmt.Sprintf("%s %s", a.Dim("from"), a.Bold(from)))
		} else if Debug {
			add(fmt.Sprintf("%s %s", a.Dim("from"), a.Dim("(empty)")))
		}
	}
	if text != "" {
		if a.enabled && msg.CliPocsagTag != "" {
			add(fmt.Sprintf(" %s %s %s", a.Gray("→"), a.Yellow(text), a.Gray("←")))
		} else {
			add(fmt.Sprintf("%s %s", a.Dim("text"), text))
		}
	} else if Debug {
		add(fmt.Sprintf("%s %s", a.Dim("text"), a.Dim("(empty)")))
	}
	if extra := strings.TrimRight(msg.CliExtra, "\n"); extra != "" {
		add(a.DimBlock(strings.TrimSuffix(extra, "\n")))
	}
	return strings.Join(lines, "\n")
}
