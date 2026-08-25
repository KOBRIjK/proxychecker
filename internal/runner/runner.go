package runner

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"sync"
	"time"

	"github.com/biohedge/proxychecker/internal/engine"
	"github.com/biohedge/proxychecker/internal/node"
	"golang.org/x/net/proxy"
)

const (
	StatusAlive       = "alive"
	StatusDead        = "dead"
	StatusUnsupported = "unsupported"

	DefaultTargetURL     = "https://www.gstatic.com/generate_204"
	DefaultSpeedURL      = "https://speed.cloudflare.com/__down?bytes="
	DefaultSpeedFallback = "https://proof.ovh.net/files/10Mb.dat"
)

type Result struct {
	Node      node.Node
	Status    string
	Latency   time.Duration
	SpeedMbps float64
	Err       string
}

type Options struct {
	WaveSize         int
	Timeout          time.Duration
	SpeedBytes       int64
	TargetURL        string
	SpeedFallbackURL string
	Progress         func(phase string, done, total int)
}

func DefaultOptions() Options {
	return Options{
		WaveSize:         25,
		Timeout:          8 * time.Second,
		SpeedBytes:       15 << 20,
		TargetURL:        DefaultTargetURL,
		SpeedFallbackURL: DefaultSpeedFallback,
	}
}

type probeFunc func(proxyAddr, targetURL string) (status int, latency time.Duration, err error)
type downloadFunc func(proxyAddr, url string, maxBytes int64) (bytes int64, elapsed time.Duration, err error)
type findFunc func(n node.Node) (engine.Engine, error)

type progressCounter struct {
	mu    sync.Mutex
	fn    func(phase string, done, total int)
	phase string
	total int
	done  int
}

func (p *progressCounter) tick() {
	if p.fn == nil {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.done++
	p.fn(p.phase, p.done, p.total)
}

func Availability(nodes []node.Node, opts Options) []Result {
	return availabilityWith(nodes, opts, engine.Find, probeThroughSOCKS(opts.Timeout))
}

func SpeedPhase(results []Result, opts Options) {
	speedPhaseWith(results, opts, engine.Find, downloadThroughSOCKS(opts.Timeout))
}

func Run(nodes []node.Node, opts Options) []Result {
	results := Availability(nodes, opts)
	SpeedPhase(results, opts)
	return Rank(results)
}

func availabilityWith(nodes []node.Node, opts Options, find findFunc, probe probeFunc) []Result {
	results := make([]Result, len(nodes))
	type job struct {
		idx int
		eng engine.Engine
	}
	jobs := make(chan job)
	var wg sync.WaitGroup

	wave := opts.WaveSize
	if wave < 1 {
		wave = 1
	}
	for range wave {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				addr, stop, err := j.eng.Start(nodes[j.idx])
				if err != nil {
					results[j.idx] = deadResult(nodes[j.idx], err)
					continue
				}
				status, latency, perr := probe(addr, opts.TargetURL)
				stop()
				r := Result{Node: nodes[j.idx], Latency: latency}
				if perr != nil {
					r.Err = perr.Error()
				}
				if status >= 200 && status < 300 {
					r.Status = StatusAlive
				} else {
					r.Status = StatusDead
					if r.Err == "" && status != 0 {
						r.Err = fmt.Sprintf("unexpected status %d", status)
					}
				}
				results[j.idx] = r
			}
		}()
	}

	pc := &progressCounter{fn: opts.Progress, phase: "availability", total: len(nodes)}
	for i, n := range nodes {
		eng, err := find(n)
		if err != nil {
			results[i] = Result{Node: n, Status: StatusUnsupported, Err: err.Error()}
			pc.tick()
			continue
		}
		jobs <- job{idx: i, eng: eng}
		pc.tick()
	}
	close(jobs)
	wg.Wait()
	return results
}

func speedPhaseWith(results []Result, opts Options, find findFunc, download downloadFunc) {
	aliveCount := 0
	for _, r := range results {
		if r.Status == StatusAlive {
			aliveCount++
		}
	}
	if aliveCount == 0 {
		if opts.Progress != nil {
			opts.Progress("speed", 0, 0)
		}
		return
	}

	pc := &progressCounter{fn: opts.Progress, phase: "speed", total: aliveCount}
	for i := range results {
		r := &results[i]
		if r.Status != StatusAlive {
			continue
		}
		eng, err := find(r.Node)
		if err != nil {
			r.Err = err.Error()
			pc.tick()
			continue
		}
		addr, stop, err := eng.Start(r.Node)
		if err != nil {
			r.Err = err.Error()
			pc.tick()
			continue
		}
		n, elapsed, derr := measureSpeed(download, addr, opts)
		stop()
		if derr == nil && elapsed > 0 {
			r.SpeedMbps = float64(n) * 8 / elapsed.Seconds() / 1e6
		} else if derr != nil {
			r.Err = derr.Error()
		}
		pc.tick()
	}
}

func measureSpeed(download downloadFunc, addr string, opts Options) (int64, time.Duration, error) {
	url := fmt.Sprintf("%s%d", DefaultSpeedURL, opts.SpeedBytes)
	n, elapsed, err := download(addr, url, opts.SpeedBytes)
	if err != nil && n == 0 {
		n, elapsed, err = download(addr, opts.SpeedFallbackURL, opts.SpeedBytes)
	}
	if n > 0 {
		err = nil
	}
	return n, elapsed, err
}

func Rank(results []Result) []Result {
	out := make([]Result, len(results))
	copy(out, results)
	sorted := make([]Result, 0, len(out))
	for _, s := range []string{StatusAlive, StatusDead, StatusUnsupported} {
		group := make([]Result, 0)
		for _, r := range out {
			if r.Status == s {
				group = append(group, r)
			}
		}
		sortGroup(group)
		sorted = append(sorted, group...)
	}
	return sorted
}

func sortGroup(group []Result) {
	slices.SortStableFunc(group, func(a, b Result) int {
		return cmp.Compare(b.SpeedMbps, a.SpeedMbps)
	})
}

func deadResult(n node.Node, err error) Result {
	return Result{Node: n, Status: StatusDead, Err: err.Error()}
}

func probeThroughSOCKS(timeout time.Duration) probeFunc {
	return func(proxyAddr, targetURL string) (int, time.Duration, error) {
		client, cleanup, err := socksClient(proxyAddr, timeout)
		if err != nil {
			return 0, 0, err
		}
		defer cleanup()

		start := time.Now()
		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		defer cancel()
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
		if err != nil {
			return 0, 0, err
		}
		resp, err := client.Do(req)
		latency := time.Since(start)
		if err != nil {
			return 0, latency, err
		}
		defer resp.Body.Close()
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<20))
		return resp.StatusCode, latency, nil
	}
}

func downloadThroughSOCKS(timeout time.Duration) downloadFunc {
	return func(proxyAddr, url string, maxBytes int64) (int64, time.Duration, error) {
		budget := timeout + time.Duration(maxBytes/(1<<20))*time.Second
		client, cleanup, err := socksClientBudget(proxyAddr, timeout, budget)
		if err != nil {
			return 0, 0, err
		}
		defer cleanup()

		ctx, cancel := context.WithTimeout(context.Background(), budget)
		defer cancel()
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return 0, 0, err
		}
		resp, err := client.Do(req)
		if err != nil {
			return 0, 0, err
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return 0, 0, fmt.Errorf("speed test returned status %d", resp.StatusCode)
		}
		start := time.Now()
		n, err := io.Copy(io.Discard, io.LimitReader(resp.Body, maxBytes))
		elapsed := time.Since(start)
		if n > 0 {
			return n, elapsed, nil
		}
		if err != nil && !errors.Is(err, io.EOF) {
			return n, elapsed, err
		}
		return n, elapsed, nil
	}
}

func socksClient(proxyAddr string, timeout time.Duration) (*http.Client, func(), error) {
	return socksClientBudget(proxyAddr, timeout, timeout)
}

func socksClientBudget(proxyAddr string, headerTimeout, total time.Duration) (*http.Client, func(), error) {
	dialer, err := proxy.SOCKS5("tcp", proxyAddr, nil, proxy.Direct)
	if err != nil {
		return nil, nil, err
	}
	ctxDialer, ok := dialer.(proxy.ContextDialer)
	if !ok {
		return nil, nil, errors.New("socks dialer does not support context")
	}
	client := &http.Client{
		Transport: &http.Transport{
			DialContext:           ctxDialer.DialContext,
			DisableKeepAlives:     true,
			TLSHandshakeTimeout:   headerTimeout,
			ResponseHeaderTimeout: headerTimeout,
		},
		Timeout: total,
	}
	return client, func() { client.CloseIdleConnections() }, nil
}
