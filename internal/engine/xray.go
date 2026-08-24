package engine

import (
	"bytes"
	"fmt"
	"net"
	"os"
	"sync"
	"time"

	"github.com/biohedge/proxychecker/internal/node"
	xcore "github.com/xtls/xray-core/core"
	"github.com/xtls/xray-core/infra/conf/serial"
	_ "github.com/xtls/xray-core/main/distro/all"
)

type XrayCore struct{}

func NewXrayCore() XrayCore { return XrayCore{} }

func (XrayCore) Protocol() string { return "vless" }

var All = []Engine{NewXrayCore()}

func (XrayCore) Start(n node.Node) (string, func(), error) {
	port, err := freePort()
	if err != nil {
		return "", nil, fmt.Errorf("failed to find free port: %w", err)
	}
	cfgJSON, err := buildInstanceJSON(n, port)
	if err != nil {
		return "", nil, err
	}

	coreCfg, err := loadConfigSilent(cfgJSON)
	if err != nil {
		return "", nil, fmt.Errorf("failed to decode config: %w", err)
	}
	inst, err := xcore.New(coreCfg)
	if err != nil {
		return "", nil, fmt.Errorf("failed to create instance: %w", err)
	}
	if err := inst.Start(); err != nil {
		inst.Close()
		return "", nil, fmt.Errorf("failed to start instance: %w", err)
	}
	addr := net.JoinHostPort("127.0.0.1", fmt.Sprint(port))
	stop := sync.OnceFunc(func() { inst.Close() })
	if err := waitSOCKS(addr); err != nil {
		stop()
		return "", nil, err
	}
	return addr, stop, nil
}

var startMu sync.Mutex

func loadConfigSilent(cfgJSON []byte) (cfg *xcore.Config, err error) {
	devnull, derr := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if derr != nil {
		return serial.LoadJSONConfig(bytes.NewReader(cfgJSON))
	}
	startMu.Lock()
	old := os.Stdout
	os.Stdout = devnull
	defer func() {
		os.Stdout = old
		devnull.Close()
		startMu.Unlock()
	}()
	return serial.LoadJSONConfig(bytes.NewReader(cfgJSON))
}

func freePort() (int, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port, nil
}

func waitSOCKS(addr string) error {
	var lastErr error
	for range 20 {
		conn, err := net.DialTimeout("tcp", addr, 250*time.Millisecond)
		if err == nil {
			conn.Close()
			return nil
		}
		lastErr = err
		time.Sleep(50 * time.Millisecond)
	}
	return fmt.Errorf("socks inbound %s not ready: %w", addr, lastErr)
}
