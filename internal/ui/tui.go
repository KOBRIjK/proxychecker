package ui

import (
	"fmt"
	"strings"

	"github.com/biohedge/proxychecker/internal/node"
	"github.com/biohedge/proxychecker/internal/runner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type phaseMsg struct {
	phase string
	done  int
	total int
}

type doneMsg struct {
	results []runner.Result
	err     error
}

type Model struct {
	ch    chan tea.Msg
	opts  runner.Options
	count int

	width      int
	phase      string
	availDone  int
	availTotal int
	speedDone  int
	speedTotal int
	results    []runner.Result
	runErr     error
	quitting   bool
}

var (
	titleStyle    = lipgloss.NewStyle().Bold(true)
	barFill       = lipgloss.NewStyle().Foreground(lipgloss.Color("46"))
	barEmpty      = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	dimStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
	okStyle       = lipgloss.NewStyle().Foreground(lipgloss.Color("46"))
	speedColStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("51"))
	italStyle     = lipgloss.NewStyle().Italic(true)
)

func New(nodes []node.Node, opts runner.Options) (Model, tea.Cmd) {
	ch := make(chan tea.Msg, 256)
	go func() {
		optsCopy := opts
		progress := func(phase string, done, total int) {
			defer func() { _ = recover() }()
			ch <- phaseMsg{phase: phase, done: done, total: total}
		}
		optsCopy.Progress = progress
		res := runner.Run(nodes, optsCopy)
		defer func() { _ = recover() }()
		ch <- doneMsg{results: res}
		close(ch)
	}()
	m := Model{ch: ch, opts: opts, count: len(nodes)}
	return m, listenCmd(ch)
}

func listenCmd(ch <-chan tea.Msg) tea.Cmd {
	return func() tea.Msg {
		msg, ok := <-ch
		if !ok {
			return doneMsg{}
		}
		return msg
	}
}

func (m Model) Init() tea.Cmd { return listenCmd(m.ch) }

func (m Model) Results() []runner.Result { return m.results }

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if msg.String() == "q" || msg.String() == "ctrl+c" {
			m.quitting = true
			return m, tea.Quit
		}
	case tea.WindowSizeMsg:
		m.width = msg.Width
	case phaseMsg:
		switch msg.phase {
		case "availability":
			m.availDone, m.availTotal = msg.done, msg.total
		case "speed":
			m.phase = "speed"
			m.speedDone, m.speedTotal = msg.done, msg.total
		default:
			m.availDone, m.availTotal = msg.done, msg.total
		}
		if m.phase == "" {
			m.phase = msg.phase
		}
		return m, listenCmd(m.ch)
	case doneMsg:
		m.results = msg.results
		m.runErr = msg.err
		return m, tea.Quit
	}
	return m, nil
}

func (m Model) View() string {
	if m.quitting {
		return "\nInterrupted.\n"
	}
	var b strings.Builder
	b.WriteString(titleStyle.Render("proxychecker") + fmt.Sprintf("  %d servers\n\n", m.count))

	if m.availTotal > 0 {
		b.WriteString(m.line("Availability", m.availDone, m.availTotal))
	}
	if m.speedTotal > 0 || m.phase == "speed" {
		b.WriteString("\n")
		b.WriteString(m.line("Speed", m.speedDone, m.speedTotal))
	}
	if m.phase == "" && m.availTotal == 0 {
		b.WriteString(dimStyle.Render("\nStarting...\n"))
	}
	b.WriteString(dimStyle.Render("\nq — quit"))
	return b.String()
}

func (m Model) line(label string, done, total int) string {
	const w = 30
	filled := 0
	if total > 0 {
		filled = done * w / total
	}
	bar := barFill.Render(strings.Repeat("█", filled)) + barEmpty.Render(strings.Repeat("░", w-filled))
	tail := ""
	if total > 0 && done >= total {
		tail = okStyle.Render(" ✓")
	}
	return fmt.Sprintf("%-14s%s %d/%d%s", label, bar, done, total, tail)
}

func FinalTable(results []runner.Result) string {
	nameW := len("SERVER")
	for _, r := range results {
		if len(r.Node.Name) > nameW {
			nameW = len(r.Node.Name)
		}
	}
	head := fmt.Sprintf("  %-*s  %6s  %10s  %s", nameW, "SERVER", "PING", "SPEED", "STATUS")
	var b strings.Builder
	b.WriteString(titleStyle.Render(head) + "\n")
	b.WriteString(dimStyle.Render(strings.Repeat("─", len(head)-2)) + "\n")
	for _, r := range results {
		ping := "-"
		if r.Latency > 0 {
			ping = fmt.Sprintf("%dms", r.Latency.Milliseconds())
		}
		speed := "-"
		if r.SpeedMbps > 0 {
			speed = fmt.Sprintf("%.1f Mbps", r.SpeedMbps)
		}
		row := fmt.Sprintf("  %-*s  %6s  %10s", nameW, r.Node.Name, ping, speed)
		switch r.Status {
		case runner.StatusAlive:
			b.WriteString(row +
				fmt.Sprintf("  %s", okStyle.Render("ALIVE")) + "\n")
		case runner.StatusDead:
			detail := ""
			if r.Err != "" {
				detail = dimStyle.Render(fmt.Sprintf(" (%s)", truncate(r.Err, 50)))
			}
			b.WriteString(dimStyle.Render(row+"  DEAD") + detail + "\n")
		default:
			b.WriteString(dimStyle.Render(row+"  ") + italStyle.Render("UNSUPPORTED") + "\n")
		}
	}
	return b.String()
}
