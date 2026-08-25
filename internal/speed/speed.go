package speed

import (
	"fmt"
	"strings"
)

type Target struct {
	URL   string
	Label string
}

type Request struct {
	Region   string
	ServerID string
	URL      string
	Bytes    int64
}

type Provider interface {
	Name() string
	Cap() int64
	Resolve(req Request) (Target, error)
	Secondary(req Request) (Target, bool)
}

var Providers = []Provider{Cloudflare{}, Speedtest{}, DirectURL{}}

func Find(name string) (Provider, error) {
	for _, p := range Providers {
		if strings.EqualFold(p.Name(), name) {
			return p, nil
		}
	}
	return nil, fmt.Errorf("unknown speed provider %q; available: %s", name, Names())
}

func Names() string {
	names := make([]string, 0, len(Providers))
	for _, p := range Providers {
		names = append(names, p.Name())
	}
	return strings.Join(names, ", ")
}

var OVHSecondaryURL = "https://proof.ovh.net/files/10Mb.dat"

func clamp(bytes, cap int64) int64 {
	if cap > 0 && bytes > cap {
		return cap
	}
	return bytes
}
