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

	"github.com/KOBRIjK/proxychecker/internal/node"
	"github.com/KOBRIjK/proxychecker/internal/safe"
)

type Format interface {
	Name() string
	Detect(body []byte) bool
	Parse(body []byte) ([]node.Node, error)
}

var All = []Format{ClassicVlessBase64{}}

const fetchTimeout = 15 * time.Second

const MaxNodes = 256
const MaxLink = 8192

func Resolve(inputs []string) ([]node.Node, error) {
	return resolve(inputs, safe.Client(fetchTimeout))
}

func resolve(inputs []string, client *http.Client) ([]node.Node, error) {
	var out []node.Node
	for _, in := range inputs {
		if len(in) > MaxLink || len(out) >= MaxNodes {
			return nil, errors.New("input exceeds limits")
		}
		if isLink(in) {
			n, err := ParseVlessLink(in)
			if err != nil {
				return nil, err
			}
			out = append(out, n)
			continue
		}
		body, err := fetch(client, in)
		if err != nil {
			return nil, errors.New("cannot load subscription over HTTPS, check URL and connection")
		}
		ns, err := parseBody(body)
		if err != nil {
			return nil, err
		}
		if len(ns)+len(out) > MaxNodes {
			return nil, errors.New("too many servers")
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

func fetch(client *http.Client, rawURL string) ([]byte, error) {
	if !safe.HTTPS(rawURL) {
		return nil, errors.New("expected an HTTPS subscription")
	}
	req, err := http.NewRequest(http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "proxychecker/0.1")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status %d", resp.StatusCode)
	}
	const maxBody = 2 << 20
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBody+1))
	if err != nil || len(body) > maxBody {
		return nil, errors.New("invalid subscription response")
	}
	return body, nil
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
		if len(nodes) >= MaxNodes {
			return nil, errors.New("subscription exceeds 256 servers")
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
	if len(raw) > MaxLink {
		return node.Node{}, errors.New("link too long")
	}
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
	if pn, err := strconv.Atoi(port); err != nil || pn < 1 || pn > 65535 {
		return node.Node{}, fmt.Errorf("bad port %q", port)
	}
	query, err := url.ParseQuery(u.RawQuery)
	if err != nil {
		return node.Node{}, errors.New("invalid link parameters")
	}
	params := make(map[string]string, len(query)+3)
	for k, v := range query {
		if len(v) != 1 {
			return node.Node{}, errors.New("duplicate link parameter")
		}
		if len(v) > 0 {
			params[k] = v[0]
		}
	}
	params["uuid"] = u.User.Username()
	params["address"] = host
	params["port"] = port
	name := node.Display(u.Fragment)
	if name == "" {
		name = node.Display(host)
	}
	return node.Node{Name: name, Protocol: "vless", Params: params}, nil
}
