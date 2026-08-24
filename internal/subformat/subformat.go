package subformat

import (
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/biohedge/proxychecker/internal/node"
)

type Format interface {
	Name() string
	Detect(body []byte) bool
	Parse(body []byte) ([]node.Node, error)
}

var All = []Format{ClassicVlessBase64{}}

const fetchTimeout = 15 * time.Second

func Resolve(inputs []string) ([]node.Node, error) {
	var out []node.Node
	for _, in := range inputs {
		if isLink(in) {
			n, err := ParseVlessLink(in)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", in, err)
			}
			out = append(out, n)
			continue
		}
		body, err := fetch(in)
		if err != nil {
			return nil, fmt.Errorf("failed to fetch %s: %w", in, err)
		}
		ns, err := parseBody(body)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", in, err)
		}
		out = append(out, ns...)
	}
	if len(out) == 0 {
		return nil, errors.New("no servers found")
	}
	return out, nil
}

func parseBody(body []byte) ([]node.Node, error) {
	names := make([]string, 0, len(All))
	for _, f := range All {
		names = append(names, f.Name())
		if !f.Detect(body) {
			continue
		}
		nodes, err := f.Parse(body)
		if err != nil {
			return nil, err
		}
		if len(nodes) == 0 {
			return nil, errors.New("subscription returned no parsable servers")
		}
		return nodes, nil
	}
	return nil, fmt.Errorf("unrecognized subscription format; supported: %s", strings.Join(names, ", "))
}

func isLink(s string) bool {
	u, err := url.Parse(strings.TrimSpace(s))
	return err == nil && (u.Scheme == "vless" || u.Scheme == "vmess" || u.Scheme == "ss" || u.Scheme == "trojan")
}

func fetch(rawURL string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "proxychecker/0.1")
	client := &http.Client{Timeout: fetchTimeout}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status %d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 10<<20))
}

type ClassicVlessBase64 struct{}

func (ClassicVlessBase64) Name() string { return "classic-base64-vless" }

func (ClassicVlessBase64) Detect(body []byte) bool {
	for _, line := range decodeLines(body) {
		if strings.HasPrefix(line, "vless://") {
			return true
		}
	}
	return false
}

func (ClassicVlessBase64) Parse(body []byte) ([]node.Node, error) {
	var nodes []node.Node
	for _, line := range decodeLines(body) {
		n, err := ParseVlessLink(line)
		if err != nil {
			continue
		}
		nodes = append(nodes, n)
	}
	if len(nodes) == 0 {
		return nil, errors.New("no parsable vless links found")
	}
	return nodes, nil
}

func decodeLines(body []byte) []string {
	s := strings.TrimSpace(string(body))
	if !strings.Contains(s, "://") {
		s = strings.Join(strings.Fields(s), "")
		if dec, ok := b64decode(s); ok {
			s = dec
		}
	}
	return strings.FieldsFunc(s, func(r rune) bool { return r == '\n' || r == '\r' })
}

func b64decode(s string) (string, bool) {
	for _, enc := range []*base64.Encoding{
		base64.StdEncoding,
		base64.RawStdEncoding,
		base64.URLEncoding,
		base64.RawURLEncoding,
	} {
		if b, err := enc.DecodeString(s); err == nil && len(b) > 0 {
			return string(b), true
		}
	}
	return "", false
}

func ParseVlessLink(raw string) (node.Node, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme != "vless" {
		return node.Node{}, errors.New("not a vless link")
	}
	if u.User == nil || u.User.Username() == "" {
		return node.Node{}, errors.New("missing user id")
	}
	host := u.Hostname()
	port := u.Port()
	if host == "" || port == "" {
		return node.Node{}, errors.New("missing address or port")
	}
	if _, err := strconv.Atoi(port); err != nil {
		return node.Node{}, fmt.Errorf("bad port %q", port)
	}
	params := make(map[string]string, len(u.Query())+3)
	for k, v := range u.Query() {
		if len(v) > 0 {
			params[k] = v[0]
		}
	}
	params["uuid"] = u.User.Username()
	params["address"] = host
	params["port"] = port
	name := u.Fragment
	if name == "" {
		name = host
	}
	return node.Node{Name: name, Protocol: "vless", Params: params}, nil
}
