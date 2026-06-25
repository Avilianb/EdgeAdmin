package http3

import (
	"testing"

	"github.com/TeaOSLab/EdgeCommon/pkg/nodeconfigs"
)

func TestParseHTTP3PolicyJSONUsesDefaults(t *testing.T) {
	policy, err := parseHTTP3PolicyJSON(nil)
	if err != nil {
		t.Fatal(err)
	}
	if policy.Port != nodeconfigs.DefaultHTTP3Port {
		t.Fatalf("expected default port %d, got %d", nodeconfigs.DefaultHTTP3Port, policy.Port)
	}
	if policy.IsOn {
		t.Fatal("expected HTTP/3 to be off by default")
	}
}

func TestParseHTTP3PolicyJSONInitializesPort(t *testing.T) {
	policy, err := parseHTTP3PolicyJSON([]byte(`{"isOn":true,"port":0,"supportMobileBrowsers":true}`))
	if err != nil {
		t.Fatal(err)
	}
	if !policy.IsOn {
		t.Fatal("expected HTTP/3 to be on")
	}
	if policy.Port != nodeconfigs.DefaultHTTP3Port {
		t.Fatalf("expected default port %d, got %d", nodeconfigs.DefaultHTTP3Port, policy.Port)
	}
	if !policy.SupportMobileBrowsers {
		t.Fatal("expected mobile browser support")
	}
}
