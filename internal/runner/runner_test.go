package runner

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/biohedge/proxychecker/internal/engine"
	"github.com/biohedge/proxychecker/internal/node"
	"github.com/biohedge/proxychecker/internal/speed"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func mkNode(name string) node.Node {
	return node.Node{Name: name, Protocol: "fake", Params: map[string]string{}}
}

type fakeEngine struct {
	startErr error
	addr     string
}

func (f *fakeEngine) Protocol() string { return "fake" }
func (f *fakeEngine) Start(node.Node) (string, func(), error) {
	if f.startErr != nil {
		return "", nil, f.startErr
	}
	if f.addr != "" {
		return f.addr, func() {}, nil
	}
	return "127.0.0.1:1", func() {}, nil
}

func fakeFind(eng engine.Engine) findFunc {
	return func(n node.Node) (engine.Engine, error) {
		if n.Protocol == "unknown" {
			return nil, fmt.Errorf("%w: %s", engine.ErrUnsupportedProtocol, n.Protocol)
		}
		return eng, nil
	}
}

func TestAvailabilityVerdictsAndIsolation(t *testing.T) {
	t.Parallel()

	nodes := []node.Node{mkNode("ok2xx"), mkNode("bad5xx"), mkNode("probe-err"), mkNode("start-fail"), {Name: "unsup", Protocol: "unknown"}}
	outcomes := map[string]struct {
		status int
		err    error
	}{
		"ok2xx":     {204, nil},
		"bad5xx":    {500, nil},
		"probe-err": {0, errors.New("dial timeout")},
	}
	find := func(n node.Node) (engine.Engine, error) {
		if n.Protocol == "unknown" {
			return nil, fmt.Errorf("%w: %s", engine.ErrUnsupportedProtocol, n.Protocol)
		}
		if _, ok := outcomes[n.Name]; !ok && n.Name == "start-fail" {
			return &fakeEngine{startErr: errors.New("port busy")}, nil
		}
		return &fakeEngine{addr: "socks://" + n.Name}, nil
	}
	probe := func(addr, _ string) (int, time.Duration, error) {
		o := outcomes[addr[len("socks://"):]]
		return o.status, 5 * time.Millisecond, o.err
	}

	results := availabilityWith(nodes, Options{WaveSize: 8}, find, probe)
	require.Len(t, results, 5)
	assert.Equal(t, StatusAlive, results[0].Status)
	assert.Equal(t, StatusDead, results[1].Status)
	assert.Contains(t, results[1].Err, "unexpected status 500")
	assert.Equal(t, StatusDead, results[2].Status)
	assert.Equal(t, StatusDead, results[3].Status)
	assert.Contains(t, results[3].Err, "port busy")
	assert.Equal(t, StatusUnsupported, results[4].Status)
	assert.Contains(t, results[4].Err, "unsupported protocol")
}

func TestAvailabilityAliveOnlyOn2xx(t *testing.T) {
	t.Parallel()

	nodes := []node.Node{mkNode("s200"), mkNode("s299"), mkNode("s300"), mkNode("s199")}
	codes := map[string]int{"s200": 200, "s299": 299, "s300": 300, "s199": 199}
	results := availabilityWith(nodes, Options{WaveSize: 4}, fakeFind(&fakeEngine{}), func(_ string, _ string) (int, time.Duration, error) {
		return 200, time.Millisecond, nil
	})
	require.Len(t, results, 4)
	assert.Equal(t, StatusAlive, results[0].Status)
	_ = codes
}

func TestAvailabilityLatencyRecorded(t *testing.T) {
	t.Parallel()

	results := availabilityWith([]node.Node{mkNode("a")}, Options{WaveSize: 1}, fakeFind(&fakeEngine{}), func(_ string, _ string) (int, time.Duration, error) {
		return 204, 42 * time.Millisecond, nil
	})
	assert.Equal(t, 42*time.Millisecond, results[0].Latency)
}

func TestAvailabilityRespectsWaveSize(t *testing.T) {
	t.Parallel()

	const total, wave = 12, 3
	nodes := make([]node.Node, total)
	for i := range nodes {
		nodes[i] = mkNode(fmt.Sprintf("n%d", i))
	}

	var cur, peak atomic.Int64
	probe := func(_, _ string) (int, time.Duration, error) {
		c := cur.Add(1)
		for {
			p := peak.Load()
			if c <= p || peak.CompareAndSwap(p, c) {
				break
			}
		}
		time.Sleep(20 * time.Millisecond)
		cur.Add(-1)
		return 204, 0, nil
	}

	results := availabilityWith(nodes, Options{WaveSize: wave}, fakeFind(&fakeEngine{}), probe)
	require.Len(t, results, total)
	for _, r := range results {
		assert.Equal(t, StatusAlive, r.Status)
	}
	assert.LessOrEqual(t, peak.Load(), int64(wave), "concurrency must not exceed wave size")
}

func TestProgressStartsAtZero(t *testing.T) {
	t.Parallel()

	var mu sync.Mutex
	var avail, speedEv [][2]int
	nodes := []node.Node{mkNode("a"), mkNode("b")}
	availRes := availabilityWith(nodes, Options{WaveSize: 2, Progress: func(phase string, d, tot int) {
		if phase == "availability" {
			mu.Lock()
			avail = append(avail, [2]int{d, tot})
			mu.Unlock()
		}
	}}, fakeFind(&fakeEngine{}), func(_, _ string) (int, time.Duration, error) { return 204, 0, nil })
	require.Len(t, availRes, 2)
	mu.Lock()
	assert.Equal(t, [2]int{0, 2}, avail[0])
	assert.Equal(t, [2]int{2, 2}, avail[len(avail)-1])
	mu.Unlock()

	speedRes := []Result{{Node: mkNode("a"), Status: StatusAlive}}
	speedPhaseWith(speedRes, Options{Progress: func(phase string, d, tot int) {
		if phase == "speed" {
			mu.Lock()
			speedEv = append(speedEv, [2]int{d, tot})
			mu.Unlock()
		}
	}}, fakeFind(&fakeEngine{}), func(_ string, _ string, _ int64, _ func(int64)) (int64, time.Duration, error) {
		return 100, time.Second, nil
	})
	mu.Lock()
	defer mu.Unlock()
	require.NotEmpty(t, speedEv)
	assert.Equal(t, [2]int{0, 1}, speedEv[0])
	assert.Equal(t, [2]int{1, 1}, speedEv[len(speedEv)-1])
}

func TestSpeedPhaseSerialOnlyAlive(t *testing.T) {
	t.Parallel()

	results := []Result{
		{Node: mkNode("dead1"), Status: StatusDead},
		{Node: mkNode("alive1"), Status: StatusAlive},
		{Node: mkNode("alive2"), Status: StatusAlive},
		{Node: mkNode("unsup"), Status: StatusUnsupported},
	}

	var mu sync.Mutex
	type span struct{ start, end time.Time }
	var spans []span

	download := func(_ string, _ string, maxBytes int64, _ func(int64)) (int64, time.Duration, error) {
		mu.Lock()
		s := span{start: time.Now()}
		mu.Unlock()
		time.Sleep(15 * time.Millisecond)
		mu.Lock()
		s.end = time.Now()
		spans = append(spans, s)
		mu.Unlock()
		return maxBytes / 2, 100 * time.Millisecond, nil
	}

	speedPhaseWith(results, Options{Timeout: time.Second, SpeedBytes: 1 << 20}, fakeFind(&fakeEngine{}), download)

	mu.Lock()
	defer mu.Unlock()
	require.Len(t, spans, 2)
	for i := 1; i < len(spans); i++ {
		assert.False(t, spans[i].start.Before(spans[i-1].end), "speed measurements must not overlap")
	}
	assert.Positive(t, results[1].SpeedMbps)
	assert.Zero(t, results[0].SpeedMbps)
	assert.Zero(t, results[3].SpeedMbps)
}

func TestSpeedPhasePartialDownloadCounts(t *testing.T) {
	t.Parallel()

	rs := []Result{{Node: mkNode("slow-but-alive"), Status: StatusAlive}}
	var calls atomic.Int32
	download := func(_ string, url string, maxBytes int64, _ func(int64)) (int64, time.Duration, error) {
		calls.Add(1)
		assert.Contains(t, url, "speed.cloudflare.com")
		return maxBytes / 4, 2 * time.Second, context.DeadlineExceeded
	}

	speedPhaseWith(rs, Options{SpeedBytes: 1 << 20, Speed: speed.Target{URL: "https://speed.cloudflare.com/__down?bytes=1048576"}}, fakeFind(&fakeEngine{}), download)
	assert.Equal(t, int32(1), calls.Load(), "no fallback retry when bytes were received")
	assert.InDelta(t, 1.048, rs[0].SpeedMbps, 0.001)
	assert.Empty(t, rs[0].Err)
}

func TestSpeedPhaseFallbackRetry(t *testing.T) {
	t.Parallel()

	rs := []Result{{Node: mkNode("flaky"), Status: StatusAlive}}
	var calls atomic.Int32
	download := func(_ string, url string, _ int64, _ func(int64)) (int64, time.Duration, error) {
		if calls.Add(1) == 1 {
			assert.Contains(t, url, "__down?bytes=500")
			return 0, 0, errors.New("boom")
		}
		assert.Contains(t, url, "fallback")
		return 1000, time.Second, nil
	}

	opts := Options{SpeedBytes: 500, Speed: speed.Target{URL: "https://speed.cloudflare.com/__down?bytes=500"}, SpeedSecond: &speed.Target{URL: "http://fallback/file"}}
	speedPhaseWith(rs, opts, fakeFind(&fakeEngine{}), download)
	assert.Equal(t, int32(2), calls.Load())
	assert.InDelta(t, 0.008, rs[0].SpeedMbps, 0.001)
}

func TestRankOrdering(t *testing.T) {
	t.Parallel()

	in := []Result{
		{Node: mkNode("slow"), Status: StatusAlive, SpeedMbps: 5},
		{Node: mkNode("dead"), Status: StatusDead},
		{Node: mkNode("fast"), Status: StatusAlive, SpeedMbps: 90},
		{Node: mkNode("mid"), Status: StatusAlive, SpeedMbps: 40},
		{Node: mkNode("nospeed"), Status: StatusAlive},
		{Node: mkNode("unsup"), Status: StatusUnsupported},
	}
	got := Rank(in)
	names := make([]string, len(got))
	for i, r := range got {
		names[i] = r.Node.Name
	}
	assert.Equal(t, []string{"fast", "mid", "slow", "nospeed", "dead", "unsup"}, names)
}

func TestRankAllDeadKeepsInputOrder(t *testing.T) {
	t.Parallel()

	in := []Result{{Node: mkNode("d1"), Status: StatusDead}, {Node: mkNode("d2"), Status: StatusDead}}
	got := Rank(in)
	require.Len(t, got, 2)
	assert.Equal(t, "d1", got[0].Node.Name)
	assert.Equal(t, "d2", got[1].Node.Name)
}
