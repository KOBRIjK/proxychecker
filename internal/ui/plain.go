package ui

import (
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/KOBRIjK/proxychecker/internal/node"
	"github.com/KOBRIjK/proxychecker/internal/runner"
)

func duration(d time.Duration, measured bool) string {
	if !measured {
		return "-"
	}
	return fmt.Sprintf("%dms", d.Milliseconds())
}

func fields(r runner.Result) (tcp, ping, jitter, success, speed, status string) {
	tcp = duration(r.TCPPing, r.TCPPing > 0)
	ping = duration(r.Latency, r.Latency > 0)
	jitter = duration(r.Jitter, r.Successes >= 2)
	success, speed = "-", "-"
	if r.Attempts > 0 {
		success = fmt.Sprintf("%d%% (%d/%d)", r.SuccessRate(), r.Successes, r.Attempts)
	}
	if r.SpeedMbps > 0 {
		speed = fmt.Sprintf("%.1f Mbps", r.SpeedMbps)
	}
	status = strings.ToUpper(r.Status)
	if r.Err != "" {
		status += " (" + node.Display(r.Err) + ")"
	}
	return
}

func RenderPlain(w io.Writer, results []runner.Result) {
	tw := tabwriter.NewWriter(w, 0, 4, 3, ' ', 0)
	fmt.Fprintln(tw, "SERVER\tTCP\tMEDIAN\tJITTER\tSUCCESS\tSPEED\tSTATUS")
	for _, r := range results {
		tcp, ping, jitter, success, speed, status := fields(r)
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%s\t%s\n", node.Display(r.Node.Name), tcp, ping, jitter, success, speed, status)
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
