package models

import (
	"testing"

	"github.com/freebeamer/core/pkg/enet"
)

func TestParseAdapterAddress(t *testing.T) {
	for in, want := range map[string]AdapterAddress{
		"192.168.4.1":       {"192.168.4.1", enet.DefaultPort},
		"192.168.4.1:13400": {"192.168.4.1", 13400},
		"[fe80::1]:6801":    {"fe80::1", 6801},
	} {
		got, err := ParseAdapterAddress(in)
		if err != nil || got != want {
			t.Errorf("ParseAdapterAddress(%q) = %+v, %v", in, got, err)
		}
	}
	for _, bad := range []string{"192.168.4.1:134000", "192.168.4.1:0", "192.168.4.1:x"} {
		if _, err := ParseAdapterAddress(bad); err == nil {
			t.Errorf("ParseAdapterAddress(%q) should fail", bad)
		}
	}
}
