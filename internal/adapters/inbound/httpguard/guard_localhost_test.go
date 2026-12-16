package httpguard

import "testing"

func TestHostAllowed_LocalhostSubdomainsAndWildcards(t *testing.T) {
	t.Setenv("NEXUS_ALLOWED_HOSTS", "*.orb.local")
	t.Setenv("NEXUS_ALLOWED_ORIGINS", "")
	p := New("127.0.0.1:63987")
	tests := []struct {
		host string
		want bool
	}{
		{"nexus.localhost:63987", true},
		{"nexus.localhost", true},
		{"a.b.localhost", true},
		{"A.LOCALHOST:1", true},
		{"nexus-desktop-qa.orb.local", true},
		{"nexus-desktop-qa.orb.local:63987", true},
		{"a.b.orb.local", true},
		{"orb.local", false},
		{"evilorb.local", false},
		{"x.orb.local.evil.com", false},
		{"localhost.evil.com", false},
		{"evillocalhost", false},
		{".localhost", false},
		{"evil.com", false},
	}
	for _, tc := range tests {
		if got := p.HostAllowed(tc.host); got != tc.want {
			t.Errorf("HostAllowed(%q) = %v, want %v", tc.host, got, tc.want)
		}
	}
}

func TestOriginAllowed_LocalhostSubdomainsAndWildcards(t *testing.T) {
	t.Setenv("NEXUS_ALLOWED_ORIGINS", "*.orb.local")
	t.Setenv("NEXUS_ALLOWED_HOSTS", "")
	p := New("127.0.0.1:63987")
	tests := []struct {
		origin string
		want   bool
	}{
		{"http://nexus.localhost:63987", true},
		{"https://a.b.localhost", true},
		{"http://nexus-desktop-qa.orb.local:63987", true},
		{"http://orb.local", false},
		{"http://evilorb.local", false},
		{"http://localhost.evil.com", false},
		{"http://evillocalhost", false},
		{"http://evil.com", false},
		{"ftp://nexus.localhost", false},
	}
	for _, tc := range tests {
		if got := p.OriginAllowed(tc.origin); got != tc.want {
			t.Errorf("OriginAllowed(%q) = %v, want %v", tc.origin, got, tc.want)
		}
	}
}
