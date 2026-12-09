package models

import (
	"fmt"
	"net"
	"strconv"
	"strings"

	"github.com/freebeamer/core/pkg/enet"
)

// ParseAdapterAddress accepts HOST or HOST:PORT. Without a port the
// default (6801, HSFZ) is used, and enet.Connect falls back to scanning
// if nothing answers there.
func ParseAdapterAddress(address string) (AdapterAddress, error) {
	if !strings.Contains(address, ":") {
		return AdapterAddress{Host: address, Port: enet.DefaultPort}, nil
	}
	host, portText, err := net.SplitHostPort(address)
	if err != nil {
		return AdapterAddress{}, err
	}
	port, err := strconv.Atoi(portText)
	if err != nil || port < 1 || port > 65535 {
		return AdapterAddress{}, fmt.Errorf("invalid port %q (want 1-65535)", portText)
	}
	return AdapterAddress{Host: host, Port: port}, nil
}
