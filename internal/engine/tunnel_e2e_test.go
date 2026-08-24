package engine

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/biohedge/proxychecker/internal/node"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	xcore "github.com/xtls/xray-core/core"
	"github.com/xtls/xray-core/infra/conf/serial"
	"golang.org/x/net/proxy"
)

func TestStartLifecycle(t *testing.T) {
	t.Parallel()

	n := node.Node{Protocol: "vless", Params: map[string]string{
		"uuid":    "8f1e2f61-e722-4b91-8003-5c6d663745b2",
		"address": "127.0.0.1",
		"port":    "1",
	}}
	addr, stop, err := NewXrayCore().Start(n)
	require.NoError(t, err)
	require.NotNil(t, stop)
	defer stop()

	conn, err := net.DialTimeout("tcp", addr, time.Second)
	require.NoError(t, err)
	conn.Close()

	stop()
	stop()
}

func TestStartBadNode(t *testing.T) {
	t.Parallel()

	n := node.Node{Protocol: "vless", Params: map[string]string{"address": "example.com"}}
	_, _, err := NewXrayCore().Start(n)
	assert.ErrorContains(t, err, "missing address, port or uuid")
}

func TestTunnelRoundTrip(t *testing.T) {
	t.Parallel()

	const uuid = "8f1e2f61-e722-4b91-8003-5c6d663745b2"

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, "pong-through-tunnel")
	}))
	t.Cleanup(upstream.Close)

	serverPort := startVlessServer(t, uuid)

	client := node.Node{Protocol: "vless", Params: map[string]string{
		"uuid":    uuid,
		"address": "127.0.0.1",
		"port":    fmt.Sprint(serverPort),
	}}
	socksAddr, stop, err := NewXrayCore().Start(client)
	require.NoError(t, err)
	defer stop()

	dialer, err := proxy.SOCKS5("tcp", socksAddr, nil, proxy.Direct)
	require.NoError(t, err)
	ctxDialer, ok := dialer.(proxy.ContextDialer)
	require.True(t, ok)

	httpClient := &http.Client{
		Transport: &http.Transport{DialContext: ctxDialer.DialContext},
		Timeout:   10 * time.Second,
	}
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, upstream.URL+"/ping", nil)
	require.NoError(t, err)
	resp, err := httpClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, "pong-through-tunnel", string(body))
}

func startVlessServer(t *testing.T, uuid string) int {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	port := l.Addr().(*net.TCPAddr).Port
	require.NoError(t, l.Close())

	cfg := map[string]any{
		"log": map[string]any{"loglevel": "warning"},
		"inbounds": []any{map[string]any{
			"listen":   "127.0.0.1",
			"port":     port,
			"protocol": "vless",
			"settings": map[string]any{
				"clients":    []any{map[string]any{"id": uuid}},
				"decryption": "none",
			},
		}},
		"outbounds": []any{map[string]any{"protocol": "freedom"}},
	}
	b, err := json.Marshal(cfg)
	require.NoError(t, err)

	coreCfg, err := serial.LoadJSONConfig(bytes.NewReader(b))
	require.NoError(t, err)
	inst, err := xcore.New(coreCfg)
	require.NoError(t, err)
	require.NoError(t, inst.Start())
	t.Cleanup(func() { _ = inst.Close() })

	return port
}
