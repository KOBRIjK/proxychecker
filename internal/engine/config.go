package engine

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"

	"github.com/biohedge/proxychecker/internal/node"
)

type instanceConfig struct {
	Log       logConfig   `json:"log"`
	Inbounds  []inbound   `json:"inbounds"`
	Outbounds []outbound  `json:"outbounds"`
	Routing   interface{} `json:"routing,omitempty"`
}

type logConfig struct {
	LogLevel string `json:"loglevel"`
}

type inbound struct {
	Listen   string          `json:"listen"`
	Port     int             `json:"port"`
	Protocol string          `json:"protocol"`
	Settings inboundSettings `json:"settings"`
}

type inboundSettings struct {
	Auth string `json:"auth"`
	UDP  bool   `json:"udp"`
}

type outbound struct {
	Tag            string          `json:"tag,omitempty"`
	Protocol       string          `json:"protocol"`
	Settings       vlessSettings   `json:"settings"`
	StreamSettings *streamSettings `json:"streamSettings,omitempty"`
	Mux            *muxConfig      `json:"mux,omitempty"`
}

type muxConfig struct {
	Enabled     bool `json:"enabled"`
	Concurrency int  `json:"concurrency"`
}

type vlessSettings struct {
	Vnext []vnext `json:"vnext"`
}

type vnext struct {
	Address string      `json:"address"`
	Port    int         `json:"port"`
	Users   []vlessUser `json:"users"`
}

type vlessUser struct {
	ID         string `json:"id"`
	Encryption string `json:"encryption"`
	Flow       string `json:"flow,omitempty"`
}

type streamSettings struct {
	Network         string           `json:"network"`
	Security        string           `json:"security,omitempty"`
	TLSSettings     *tlsSettings     `json:"tlsSettings,omitempty"`
	RealitySettings *realitySettings `json:"realitySettings,omitempty"`
	WSSettings      *wsSettings      `json:"wsSettings,omitempty"`
	GRPCCettings    *grpcSettings    `json:"grpcSettings,omitempty"`
	TCPSettings     *tcpSettings     `json:"tcpSettings,omitempty"`
}

type tlsSettings struct {
	ServerName    string `json:"serverName,omitempty"`
	Fingerprint   string `json:"fingerprint,omitempty"`
	AllowInsecure bool   `json:"allowInsecure,omitempty"`
}

type realitySettings struct {
	ServerName  string `json:"serverName"`
	Fingerprint string `json:"fingerprint"`
	PublicKey   string `json:"publicKey"`
	ShortID     string `json:"shortId"`
	SpiderX     string `json:"spiderX,omitempty"`
}

type wsSettings struct {
	Path    string            `json:"path,omitempty"`
	Headers map[string]string `json:"headers,omitempty"`
}

type grpcSettings struct {
	ServiceName string `json:"serviceName"`
}

type tcpSettings struct {
	Header *tcpHeader `json:"header,omitempty"`
}

type tcpHeader struct {
	Type string `json:"type"`
}

func BuildOutbound(n node.Node) (outbound, error) {
	p := n.Params
	address := p["address"]
	portStr := p["port"]
	id := p["uuid"]
	if address == "" || portStr == "" || id == "" {
		return outbound{}, errors.New("node is missing address, port or uuid")
	}
	port, err := strconv.Atoi(portStr)
	if err != nil || port <= 0 || port > 65535 {
		return outbound{}, fmt.Errorf("bad port %q", portStr)
	}

	out := outbound{
		Protocol: "vless",
		Settings: vlessSettings{
			Vnext: []vnext{{
				Address: address,
				Port:    port,
				Users: []vlessUser{{
					ID:         id,
					Encryption: "none",
					Flow:       p["flow"],
				}},
			}},
		},
	}

	stream := &streamSettings{Network: "tcp"}
	switch p["type"] {
	case "", "tcp":
		stream.Network = "tcp"
		if ht := p["headerType"]; ht != "" && ht != "none" {
			stream.TCPSettings = &tcpSettings{Header: &tcpHeader{Type: ht}}
		}
	case "ws":
		stream.Network = "ws"
		ws := &wsSettings{}
		if path := p["path"]; path != "" {
			ws.Path = path
		}
		if host := p["host"]; host != "" {
			ws.Headers = map[string]string{"Host": host}
		}
		stream.WSSettings = ws
	case "grpc":
		stream.Network = "grpc"
		stream.GRPCCettings = &grpcSettings{ServiceName: p["serviceName"]}
	default:
		return outbound{}, fmt.Errorf("unsupported transport %q", p["type"])
	}

	switch p["security"] {
	case "", "none":
		stream.Security = "none"
	case "tls":
		stream.Security = "tls"
		stream.TLSSettings = &tlsSettings{
			ServerName:    p["sni"],
			Fingerprint:   p["fp"],
			AllowInsecure: p["allowInsecure"] == "1" || p["allowInsecure"] == "true",
		}
	case "reality":
		if p["pbk"] == "" {
			return outbound{}, errors.New("reality requires pbk (public key)")
		}
		stream.Security = "reality"
		fp := p["fp"]
		if fp == "" {
			fp = "chrome"
		}
		stream.RealitySettings = &realitySettings{
			ServerName:  p["sni"],
			Fingerprint: fp,
			PublicKey:   p["pbk"],
			ShortID:     p["sid"],
			SpiderX:     p["spx"],
		}
	default:
		return outbound{}, fmt.Errorf("unsupported security %q", p["security"])
	}
	out.StreamSettings = stream
	return out, nil
}

func buildInstanceJSON(n node.Node, socksPort int) ([]byte, error) {
	out, err := BuildOutbound(n)
	if err != nil {
		return nil, err
	}
	cfg := instanceConfig{
		Log: logConfig{LogLevel: "none"},
		Inbounds: []inbound{{
			Listen:   "127.0.0.1",
			Port:     socksPort,
			Protocol: "socks",
			Settings: inboundSettings{Auth: "noauth", UDP: false},
		}},
		Outbounds: []outbound{out},
	}
	b, err := json.Marshal(cfg)
	if err != nil {
		return nil, err
	}
	return b, nil
}
