package ui

import (
	"fmt"
	"io"
	"text/tabwriter"

	"github.com/KOBRIjK/proxychecker/internal/node"
	"github.com/KOBRIjK/proxychecker/internal/runner"
)

func RenderPlain(w io.Writer, results []runner.Result) {
	tw := tabwriter.NewWriter(w, 0, 4, 3, ' ', 0)
	fmt.Fprintln(tw, "SERVER\tTCP\tPING\tSPEED\tSTATUS")
	for _, r := range results {
		tcp := "-"
		if r.TCPPing > 0 {
			tcp = fmt.Sprintf("%dms", r.TCPPing.Milliseconds())
		}
		ping := "-"
		if r.Latency > 0 {
			ping = fmt.Sprintf("%dms", r.Latency.Milliseconds())
		}
		speed := "-"
		if r.SpeedMbps > 0 {
			speed = fmt.Sprintf("%.1f Mbps", r.SpeedMbps)
		}
		status := "DEAD"
		switch r.Status {
		case runner.StatusAlive:
			status = "ALIVE"
		case runner.StatusUnsupported:
			status = "UNSUPPORTED"
		}
		detail := ""
		if r.Status != runner.StatusAlive && r.Err != "" {
			detail = fmt.Sprintf(" (%s)", truncate(node.Display(r.Err), 60))
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s%s\n", node.Display(r.Node.Name), tcp, ping, speed, status, detail)
	}
	tw.Flush()
}

func truncate(s string, n int) string {
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}
	return string(runes[:n-1]) + "…"
}
