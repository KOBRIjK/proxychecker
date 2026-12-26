package runner

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"slices"
	"time"

	"github.com/KOBRIjK/proxychecker/internal/engine"
)

func sampleAvailability(r *Result, tunnel engine.Tunnel, opts Options, probe probeFunc) {
	targets := opts.Targets
	if len(targets) == 0 {
		targets = []string{opts.TargetURL}
	}
	r.Attempts = max(1, min(opts.Attempts, 5))
	times := make([]time.Duration, 0, r.Attempts)
	var variation time.Duration
	for i := range r.Attempts {
		code, elapsed, err := probe(tunnel, targets[i%len(targets)])
		if err != nil {
			r.Err = probeFailure(err)
		} else if code < 200 || code >= 300 {
			r.Err = fmt.Sprintf("unexpected status %d", code)
		} else {
			elapsed = max(elapsed, time.Nanosecond)
			if len(times) > 0 {
				diff := elapsed - times[len(times)-1]
				if diff < 0 {
					diff = -diff
				}
				variation += diff
			}
			times = append(times, elapsed)
		}
	}
	r.Successes = len(times)
	if r.Successes == 0 {
		r.Status = StatusDead
		return
	}
	if r.Successes == r.Attempts {
		r.Status, r.Err = StatusAlive, ""
	} else {
		r.Status = StatusUnstable
	}
	if len(times) > 1 {
		r.Jitter = variation / time.Duration(len(times)-1)
	}
	slices.Sort(times)
	m := len(times) / 2
	r.Latency = times[m]
	if len(times)%2 == 0 {
		r.Latency = times[m-1] + (times[m]-times[m-1])/2
	}
}

func probeFailure(err error) string {
	var cert *tls.CertificateVerificationError
	var ne net.Error
	switch {
	case errors.Is(err, context.DeadlineExceeded), errors.As(err, &ne) && ne.Timeout():
		return "HTTPS timeout"
	case errors.As(err, &cert):
		return "HTTPS certificate rejected"
	default:
		return "HTTPS connection failed"
	}
}

func (r Result) SuccessRate() int {
	if r.Attempts == 0 {
		return 0
	}
	return 100 * r.Successes / r.Attempts
}
