package domain

import (
	"strings"
	"testing"
)

func TestCheckClientContract(t *testing.T) {
	cases := []struct {
		name, client, server string
		compatible           bool
		reasonHas            string
	}{
		{"same version", "1.0.0", "1.0.0", true, ""},
		{"older minor", "1.0.0", "1.3.2", true, ""},
		{"same minor, other patch", "1.3.9", "1.3.2", true, ""},
		{"client expects a newer minor", "1.4.0", "1.3.2", false, "newer"},
		{"older major", "0.9.0", "1.0.0", false, "major"},
		{"newer major", "2.0.0", "1.9.0", false, "major"},
		{"not a version", "latest", "1.0.0", false, "MAJOR.MINOR.PATCH"},
		{"too few parts", "1.0", "1.0.0", false, "MAJOR.MINOR.PATCH"},
		{"negative part", "1.-1.0", "1.0.0", false, "MAJOR.MINOR.PATCH"},
		{"empty", "", "1.0.0", false, "MAJOR.MINOR.PATCH"},
		{"broken server version", "1.0.0", "x", false, "server"},
	}
	for _, c := range cases {
		got := CheckClientContract(c.client, c.server)
		if got.Compatible != c.compatible {
			t.Errorf("%s: compatible = %v, want %v (%s)", c.name, got.Compatible, c.compatible, got.Reason)
		}
		if got.ClientContract != c.client {
			t.Errorf("%s: client echoed as %q", c.name, got.ClientContract)
		}
		if c.reasonHas == "" && got.Reason != "" {
			t.Errorf("%s: a compatible client has no reason, got %q", c.name, got.Reason)
		}
		if c.reasonHas != "" && !strings.Contains(got.Reason, c.reasonHas) {
			t.Errorf("%s: reason %q lacks %q", c.name, got.Reason, c.reasonHas)
		}
	}
}

func TestCapabilityLookup(t *testing.T) {
	c := Capabilities{Capabilities: []Capability{{Name: "a", Supported: true}, {Name: "b"}}}
	if cap, ok := c.Capability("a"); !ok || !cap.Supported {
		t.Errorf("a = %+v, %v", cap, ok)
	}
	if cap, ok := c.Capability("b"); !ok || cap.Supported {
		t.Errorf("b = %+v, %v", cap, ok)
	}
	if _, ok := c.Capability("missing"); ok {
		t.Error("an unknown capability is not found")
	}
}
