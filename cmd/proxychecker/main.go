package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/biohedge/proxychecker/internal/node"
	"github.com/biohedge/proxychecker/internal/runner"
	"github.com/biohedge/proxychecker/internal/subformat"
	"github.com/biohedge/proxychecker/internal/ui"
	tea "github.com/charmbracelet/bubbletea"
	"golang.org/x/term"
)

func main() {
	waveSize := flag.Int("wave-size", 25, "number of parallel availability checks")
	speedMB := flag.Int("speed-mb", 15, "speed test download size, MiB")
	timeout := flag.Duration("timeout", 8*time.Second, "per-check timeout")
	speedFallback := flag.String("speed-fallback-url", runner.DefaultSpeedFallback, "fallback speed test URL")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: proxychecker [flags] <subscription-url | vless://link> ...\n\nflags:")
		flag.PrintDefaults()
	}
	flag.Parse()

	args := flag.Args()
	if len(args) == 0 {
		flag.Usage()
		os.Exit(2)
	}

	nodes, err := subformat.Resolve(args)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	opts := runner.DefaultOptions()
	opts.WaveSize = *waveSize
	opts.SpeedBytes = int64(*speedMB) << 20
	opts.Timeout = *timeout
	opts.SpeedFallbackURL = *speedFallback

	if term.IsTerminal(int(os.Stdout.Fd())) {
		results, err := runTUI(nodes, opts)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
		fmt.Println(ui.FinalTable(results))
		return
	}

	ui.RenderPlain(os.Stdout, runner.Run(nodes, opts))
}

func runTUI(nodes []node.Node, opts runner.Options) ([]runner.Result, error) {
	m, _ := ui.New(nodes, opts)
	p := tea.NewProgram(m, tea.WithAltScreen())
	final, err := p.Run()
	if err != nil {
		return nil, err
	}
	tm, ok := final.(ui.Model)
	if !ok {
		return nil, fmt.Errorf("unexpected model type %T", final)
	}
	return tm.Results(), nil
}
