package runner

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"slices"
	"sync"
	"time"

	"github.com/biohedge/proxychecker/internal/engine"
	"github.com/biohedge/proxychecker/internal/node"
	"github.com/biohedge/proxychecker/internal/speed"
	"golang.org/x/net/proxy"
)

const (
	StatusAlive       = "alive"
	StatusDead        = "dead"
	StatusUnsupported = "unsupported"

	DefaultTargetURL = "https://www.gstatic.com/generate_204"

	tcpPingTimeout = 3 * time.Second
)

type Result struct {
	Node      node.Node
	Status    string
	TCPPing   time.Duration
	Latency   time.Duration
	SpeedMbps float64
	Err       string
}

type Options struct {
	WaveSize      int
	Timeout       time.Duration
	SpeedBytes    int64
	TargetURL     string
	Speed         speed.Target
	SpeedSecond   *speed.Target
	Progress      func(phase string, done, total int)
	OnSpeedDetail func(nodeName string, doneBytes, totalBytes int64, mbps float64)
}

func DefaultOptions() Options {
	return Options{
		WaveSize:   25,
		Timeout:    8 * time.Second,
		SpeedBytes: 15 << 20,
		TargetURL:  DefaultTargetURL,
		Speed:      speed.Target{URL: fmt.Sprintf("https://speed.cloudflare.com/__down?bytes=%d", int64(15<<20)), Label: "cloudflare"},
	}
}

type probeFunc func(proxyAddr, targetURL string) (status int, latency time.Duration, err error)
type downloadResult struct {
	bytes       int64
	sampleBytes int64
	elapsed     time.Duration
}

type downloadFunc func(proxyAddr, url string, maxBytes int64, onBytes func(n int64)) (downloadResult, error)
type findFunc func(n node.Node) (engine.Engine, error)

type progressCounter struct {
	mu    sync.Mutex
	fn    func(phase string, done, total int)
	phase string
	total int
	done  int
}

func (p *progressCounter) start() {
	if p.fn == nil {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.fn(p.phase, p.done, p.total)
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
				n := nodes[j.idx]
				r := Result{Node: n}
				if ep := endpoint(n); ep != "" {
					r.TCPPing, _ = tcpPing(ep)
				}
				addr, stop, err := j.eng.Start(n)
				if err != nil {
					results[j.idx] = deadResult(nodes[j.idx], err)
					continue
				}
				status, latency, perr := probe(addr, opts.TargetURL)
				stop()
				r.Latency = latency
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
	pc.start()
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
	pc.start()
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
		hook := speedDetailHook(r.Node.Name, opts.SpeedBytes, opts.OnSpeedDetail)
		measurement, derr := measureSpeedWith(download, addr, opts, hook)
		stop()
		reportSpeedDetail(opts.OnSpeedDetail, r.Node.Name, measurement.bytes, opts.SpeedBytes, 0)
		sampleBytes := measurement.sampleBytes
		if sampleBytes == 0 {
			sampleBytes = measurement.bytes
		}
		if derr == nil && measurement.elapsed > 0 && sampleBytes > 0 {
			r.SpeedMbps = float64(sampleBytes) * 8 / measurement.elapsed.Seconds() / 1e6
		} else if derr != nil {
			r.Err = derr.Error()
		}
		pc.tick()
	}
}

func measureSpeed(download downloadFunc, addr string, opts Options) (downloadResult, error) {
	return measureSpeedWith(download, addr, opts, nil)
}

func measureSpeedWith(download downloadFunc, addr string, opts Options, onBytes func(n int64)) (downloadResult, error) {
	result, err := download(addr, opts.Speed.URL, opts.SpeedBytes, onBytes)
	if err != nil && result.bytes == 0 && opts.SpeedSecond != nil {
		result, err = download(addr, opts.SpeedSecond.URL, opts.SpeedBytes, onBytes)
	}
	if result.bytes > 0 {
		err = nil
	}
	return result, err
}

const (
	detailInterval  = 200 * time.Millisecond
	warmupByteLimit = int64(1 << 20)
)

func warmupBytes(maxBytes int64) int64 {
	if maxBytes <= 0 {
		return 0
	}
	return min(warmupByteLimit, maxBytes/10)
}

func speedDetailHook(name string, total int64, fn func(string, int64, int64, float64)) func(n int64) {
	var mu sync.Mutex
	var lastSent int64
	var last time.Time
	return func(n int64) {
		if fn == nil {
			return
		}
		mu.Lock()
		defer mu.Unlock()
		now := time.Now()
		mbps := 0.0
		if !last.IsZero() {
			if dt := now.Sub(last).Seconds(); dt > 0 {
				mbps = float64(n-lastSent) * 8 / dt / 1e6
			}
		}
		last, lastSent = now, n
		fn(name, n, total, mbps)
	}
}

func reportSpeedDetail(fn func(string, int64, int64, float64), name string, done, total int64, mbps float64) {
	if fn != nil {
		fn(name, done, total, mbps)
	}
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

func endpoint(n node.Node) string {
	host, port := n.Params["address"], n.Params["port"]
	if host == "" || port == "" {
		return ""
	}
	return net.JoinHostPort(host, port)
}

func tcpPing(addr string) (time.Duration, error) {
	start := time.Now()
	conn, err := net.DialTimeout("tcp", addr, tcpPingTimeout)
	if err != nil {
		return 0, err
	}
	conn.Close()
	return time.Since(start), nil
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
	return func(proxyAddr, url string, maxBytes int64, onBytes func(n int64)) (downloadResult, error) {
		budget := timeout + time.Duration(maxBytes/(1<<20))*time.Second
		client, cleanup, err := socksClientBudget(proxyAddr, timeout, budget)
		if err != nil {
			return downloadResult{}, err
		}
		defer cleanup()

		ctx, cancel := context.WithTimeout(context.Background(), budget)
		defer cancel()
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return downloadResult{}, err
		}
		resp, err := client.Do(req)
		if err != nil {
			return downloadResult{}, err
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return downloadResult{}, fmt.Errorf("speed test returned status %d", resp.StatusCode)
		}
		result, err := readDownloadBody(resp.Body, maxBytes, onBytes)
		if result.bytes > 0 {
			return result, nil
		}
		if err != nil && !errors.Is(err, io.EOF) {
			return result, err
		}
		return result, nil
	}
}

func readDownloadBody(body io.Reader, maxBytes int64, onBytes func(n int64)) (downloadResult, error) {
	bodyStart := time.Now()
	reader := &progressReader{r: io.LimitReader(body, maxBytes), fn: onBytes}
	warmup := warmupBytes(maxBytes)
	warmupN, err := io.Copy(io.Discard, io.LimitReader(reader, warmup))
	if err != nil {
		return downloadResult{bytes: reader.total, elapsed: time.Since(bodyStart)}, err
	}
	if warmupN < warmup {
		return downloadResult{bytes: reader.total, elapsed: time.Since(bodyStart)}, nil
	}

	sampleStart := time.Now()
	sampleN, err := io.Copy(io.Discard, io.LimitReader(reader, maxBytes-warmup))
	result := downloadResult{
		bytes:       reader.total,
		sampleBytes: sampleN,
		elapsed:     time.Since(sampleStart),
	}
	if sampleN == 0 {
		result.elapsed = time.Since(bodyStart)
	}
	if err != nil && !errors.Is(err, io.EOF) {
		return result, err
	}
	return result, nil
}

type progressReader struct {
	r        io.Reader
	fn       func(n int64)
	total    int64
	lastEmit time.Time
}

func (p *progressReader) Read(b []byte) (int, error) {
	n, err := p.r.Read(b)
	p.total += int64(n)
	if p.fn != nil && n > 0 {
		now := time.Now()
		if p.lastEmit.IsZero() || now.Sub(p.lastEmit) >= detailInterval {
			p.lastEmit = now
			p.fn(p.total)
		}
	}
	return n, err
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
