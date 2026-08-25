package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/biohedge/proxychecker/internal/node"
	"github.com/biohedge/proxychecker/internal/runner"
	"github.com/biohedge/proxychecker/internal/speed"
	"github.com/biohedge/proxychecker/internal/subformat"
	"github.com/biohedge/proxychecker/internal/ui"
	tea "github.com/charmbracelet/bubbletea"
	"golang.org/x/term"
)

var version = "dev"

func main() {
	waveSize := flag.Int("wave-size", 25, "number of parallel availability checks")
	speedMB := flag.Int("speed-mb", 15, "speed test download size, MiB")
	timeout := flag.Duration("timeout", 8*time.Second, "per-check timeout")
	speedProvider := flag.String("speed-provider", "cloudflare", "speed test provider: cloudflare | speedtest | url")
	speedRegion := flag.String("speed-region", "", "speedtest region filter: country code/name, city or sponsor substring")
	speedServer := flag.String("speed-server", "", "pin a specific speedtest server id")
	speedURL := flag.String("speed-url", "", "direct URL to download from (implies the url provider)")
	speedFallback := flag.String("speed-fallback-url", speed.OVHSecondaryURL, "secondary target used when the primary yields zero bytes")
	showVersion := flag.Bool("version", false, "print version and exit")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "proxychecker %s\n\nusage: proxychecker [flags] <subscription-url | vless://link> ...\n\nflags:\n", version)
		flag.PrintDefaults()
	}
	flag.Parse()

	if *showVersion {
		fmt.Println(version)
		return
	}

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
	opts.Timeout = *timeout

	provName := *speedProvider
	if provName == "cloudflare" && *speedURL != "" && !flagPassed("speed-provider") {
		provName = "url"
	}
	prov, err := speed.Find(provName)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(2)
	}

	req := speed.Request{
		Region:   *speedRegion,
		ServerID: *speedServer,
		URL:      *speedURL,
		Bytes:    int64(*speedMB) << 20,
	}
	if cap := prov.Cap(); cap > 0 && req.Bytes > cap {
		fmt.Fprintf(os.Stderr, "note: %s provider caps payload at %d MiB; using %d MiB instead of %d\n",
			prov.Name(), cap>>20, cap>>20, req.Bytes>>20)
		req.Bytes = cap
	}
	target, err := func() (speed.Target, error) {
		if provName != "cloudflare" {
			fmt.Fprintf(os.Stderr, "resolving %s target (region=%q server=%q)...\n", provName, *speedRegion, *speedServer)
		}
		return prov.Resolve(req)
	}()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	opts.SpeedBytes = req.Bytes
	opts.Speed = target
	if sec, ok := prov.Secondary(req); ok {
		opts.SpeedSecond = &sec
	}
	if flagPassed("speed-fallback-url") {
		opts.SpeedSecond = &speed.Target{URL: *speedFallback, Label: "fallback"}
	}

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

func flagPassed(name string) bool {
	found := false
	flag.Visit(func(f *flag.Flag) {
		if f.Name == name {
			found = true
		}
	})
	return found
}
