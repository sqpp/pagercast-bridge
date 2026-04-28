package ui

import (
	"context"
	"fmt"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"pagerbridge/internal/core"
	"pagerbridge/internal/socket"
)

type statusMsg socket.Status

type inboundMsg core.Message

type quitFwd struct{}

const maxTeaMessages = 200

type bubbleModel struct {
	ansi   Ansi
	width  int
	height int
	st     socket.Status
	msgs   []core.Message
}

func (m *bubbleModel) Init() tea.Cmd {
	return nil
}

func (m *bubbleModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		if m.width < 32 {
			m.width = 32
		}
		if m.height < 4 {
			m.height = 24
		}
	case statusMsg:
		m.st = socket.Status(msg)
	case inboundMsg:
		m.msgs = append(m.msgs, core.Message(msg))
		if len(m.msgs) > maxTeaMessages {
			m.msgs = m.msgs[len(m.msgs)-maxTeaMessages:]
		}
	case quitFwd:
		return m, tea.Quit
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m *bubbleModel) View() string {
	w := m.width
	if w <= 0 {
		w = 78
	}
	h := m.height
	if h <= 0 {
		h = 24
	}
	// Match previous console margin for POCSAG banner wrap.
	contentW := w - 2
	if contentW < 32 {
		contentW = 32
	}

	var b strings.Builder
	b.WriteString(renderStatus(m.ansi, m.st))
	b.WriteByte('\n')
	b.WriteString(renderSeparator(m.ansi, w))
	b.WriteByte('\n')

	for _, msg := range m.msgs {
		pocsagBanner := msg.CliPocsagTag != "" && msg.CliPocsagBaud > 0
		if !pocsagBanner {
			b.WriteString(renderSeparator(m.ansi, w))
			b.WriteByte('\n')
		}
		b.WriteString(renderMessageBlock(m.ansi, msg, contentW))
		b.WriteByte('\n')
		b.WriteString(renderSeparator(m.ansi, w))
		b.WriteByte('\n')
	}
	b.WriteString(m.ansi.Dim("ctrl+c · q quit"))

	out := b.String()
	// Fit the view to the reported terminal height so the renderer can clear
	// any rows left over after a shrink (especially important with alt screen).
	return fitViewLines(out, h)
}

// fitViewLines clips from the top if there are too many lines, or pads with
// empty lines at the bottom so the frame always matches the terminal height.
func fitViewLines(out string, h int) string {
	if h <= 0 {
		return out
	}
	lines := strings.Split(out, "\n")
	if len(lines) > h {
		lines = lines[len(lines)-h:]
	}
	for len(lines) < h {
		lines = append(lines, "")
	}
	return strings.Join(lines, "\n")
}

func feedEvents(ctx context.Context, p *tea.Program, statusCh <-chan socket.Status, messageCh <-chan core.Message) {
	for {
		select {
		case <-ctx.Done():
			p.Send(quitFwd{})
			return
		case st := <-statusCh:
			p.Send(statusMsg(st))
		case msg := <-messageCh:
			p.Send(inboundMsg(msg))
		}
	}
}

// runBubbleTeaUI runs the console TUI (Bubble Tea). It takes over stdin/stdout like other TUIs.
func runBubbleTeaUI(ctx context.Context, statusCh <-chan socket.Status, messageCh <-chan core.Message) {
	m := &bubbleModel{
		ansi: NewAnsi(StdoutSupportsColor()),
	}
	// Alternate screen: redraws from a clean buffer on every frame so resize
	// does not smear prior output (common without alt screen over SSH).
	// Trade-off: scrollback in the main buffer is not updated while the UI runs.
	p := tea.NewProgram(m, tea.WithContext(ctx), tea.WithAltScreen())
	go feedEvents(ctx, p, statusCh, messageCh)
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "pagerbridge: terminal UI: %v\n", err)
	}
}
