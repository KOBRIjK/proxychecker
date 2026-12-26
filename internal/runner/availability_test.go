package runner

import (
	"context"
	"testing"
	"time"

	"github.com/KOBRIjK/proxychecker/internal/engine"
	"github.com/KOBRIjK/proxychecker/internal/node"
	"github.com/stretchr/testify/require"
)

func TestFiveAvailabilityProbes(t *testing.T) {
	r := Result{}
	i := 0
	targets := []string{"a", "b", "c"}
	sampleAvailability(&r, engine.Tunnel{}, Options{Attempts: 5, Targets: targets}, func(_ engine.Tunnel, target string) (int, time.Duration, error) {
		require.Equal(t, targets[i%3], target)
		i++
		if i == 2 {
			return 0, time.Second, context.DeadlineExceeded
		}
		return 204, time.Duration(i*10) * time.Millisecond, nil
	})
	require.Equal(t, 5, i)
	require.Equal(t, 5, r.Attempts)
	require.Equal(t, 4, r.Successes)
	require.Equal(t, 80, r.SuccessRate())
	require.Equal(t, StatusUnstable, r.Status)
	require.Equal(t, 35*time.Millisecond, r.Latency)
	require.Equal(t, 40*time.Millisecond/3, r.Jitter)
}

func TestRankByReliability(t *testing.T) {
	input := []Result{
		{Node: node.Node{Name: "blocked"}, Status: StatusBlocked},
		{Node: node.Node{Name: "unstable-fast"}, Status: StatusUnstable, Attempts: 5, Successes: 2, SpeedMbps: 100},
		{Node: node.Node{Name: "stable"}, Status: StatusAlive, Attempts: 5, Successes: 5, SpeedMbps: 10},
		{Node: node.Node{Name: "unstable-reliable"}, Status: StatusUnstable, Attempts: 5, Successes: 4, SpeedMbps: 1},
	}
	got := Rank(input)
	require.Len(t, got, 4)
	require.Equal(t, "stable", got[0].Node.Name)
	require.Equal(t, "unstable-reliable", got[1].Node.Name)
	require.Equal(t, "unstable-fast", got[2].Node.Name)
	require.Equal(t, "blocked", got[3].Node.Name)
}
