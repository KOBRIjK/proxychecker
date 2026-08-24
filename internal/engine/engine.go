package engine

import (
	"errors"
	"fmt"

	"github.com/biohedge/proxychecker/internal/node"
)

type Engine interface {
	Protocol() string
	Start(n node.Node) (proxyAddr string, stop func(), err error)
}

var ErrUnsupportedProtocol = errors.New("unsupported protocol")

func Find(n node.Node) (Engine, error) {
	for _, e := range All {
		if e.Protocol() == n.Protocol {
			return e, nil
		}
	}
	return nil, fmt.Errorf("%w: %s", ErrUnsupportedProtocol, n.Protocol)
}

func Supported() []string {
	names := make([]string, 0, len(All))
	for _, e := range All {
		names = append(names, e.Protocol())
	}
	return names
}
