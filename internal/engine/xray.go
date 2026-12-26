package engine

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"maps"
	"net"
	"sync"
	"time"

	"github.com/KOBRIjK/proxychecker/internal/node"
	"github.com/KOBRIjK/proxychecker/internal/safe"
	xnet "github.com/xtls/xray-core/common/net"
	"github.com/xtls/xray-core/common/session"
	xcore "github.com/xtls/xray-core/core"
	"github.com/xtls/xray-core/infra/conf/serial"
)

// One instance per run. No SOCKS listeners, filesystem configs or child processes.
type Pool struct {
	core *xcore.Instance
	tags map[int]string
}

func (p *Pool) Protocol() string { return "vless" }

func (p *Pool) Close() { _ = p.core.Close() }

func (p *Pool) Start(n node.Node) (Tunnel, func(), error) {
	tag := p.tags[n.Index]
	if tag == "" {
		return Tunnel{}, nil, errors.New("node rejected by policy or invalid configuration")
	}
	return p.tunnel(tag), func() {}, nil
}

func (p *Pool) tunnel(tag string) Tunnel {
	return Tunnel{Tag: tag, DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
		if network != "tcp" || tag == "" {
			return nil, errors.New("invalid tunnel destination")
		}
		dest, err := xnet.ParseDestination("tcp:" + addr)
		if err != nil {
			return nil, err
		}
		ctx = session.ContextWithContent(ctx, &session.Content{})
		return xcore.Dial(session.SetForcedOutboundTagToContext(ctx, tag), p.core, dest)
	}}
}

// Only a resolved public IP reaches the TCP probe and Xray. Preserve the
// original hostname for certificate verification after DNS resolution.
func prepare(n node.Node, index int, timeout time.Duration) (node.Node, *xcore.OutboundHandlerConfig) {
	rejected := node.Node{Index: index, Name: n.Name, Protocol: n.Protocol}
	out, err := BuildOutbound(n)
	if err != nil || n.Protocol != "vless" {
		return rejected, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	host := out.Settings.Address
	ip, err := safe.Resolve(ctx, host)
	if err != nil {
		return rejected, nil
	}
	out.Settings.Address = ip
	if tls := out.StreamSettings.TLSSettings; tls != nil && tls.ServerName == "" {
		tls.ServerName = host
	}
	out.Tag = fmt.Sprintf("node-%d", index)
	data, err := buildInstanceJSON(out)
	if err != nil {
		return rejected, nil
	}
	cfg, err := serial.LoadJSONConfig(bytes.NewReader(data))
	if err != nil || len(cfg.Outbound) != 1 || len(cfg.Inbound) != 0 {
		return rejected, nil
	}
	n.Index = index
	n.Params = maps.Clone(n.Params)
	n.Params["address"] = ip
	return n, cfg.Outbound[0]
}

func Open(input []node.Node, wave int, timeout time.Duration) (*Pool, []node.Node, error) {
	cfg, err := serial.LoadJSONConfig(bytes.NewBufferString(`{"log":{"loglevel":"none"}}`))
	if err != nil {
		return nil, nil, errors.New("cannot configure Xray")
	}
	nodes := make([]node.Node, len(input))
	handlers := make([]*xcore.OutboundHandlerConfig, len(input))
	jobs := make(chan int)
	var wg sync.WaitGroup
	for range max(1, min(wave, 16)) {
		wg.Go(func() {
			for i := range jobs {
				nodes[i], handlers[i] = prepare(input[i], i, timeout)
			}
		})
	}
	for i := range input {
		jobs <- i
	}
	close(jobs)
	wg.Wait()

	inst, err := xcore.New(cfg)
	if err != nil {
		return nil, nil, errors.New("cannot initialize Xray")
	}
	p := &Pool{core: inst, tags: make(map[int]string)}
	for i, h := range handlers {
		if h != nil && xcore.AddOutboundHandler(inst, h) == nil {
			p.tags[i] = h.Tag
		} else {
			nodes[i].Params = nil
		}
	}
	if err := inst.Start(); err != nil {
		p.Close()
		return nil, nil, errors.New("cannot start Xray")
	}
	return p, nodes, nil
}
