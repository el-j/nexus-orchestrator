package domain

import (
	"fmt"
	"strconv"
	"strings"
)

// APIVersion is the version of the published service contract (docs/contract/). A client compares its
// own contract version with it to know whether it can talk to this daemon. Major changes when something a
// client may use is removed or changes meaning, minor when something is added, patch for wording.
const APIVersion = "1.0.0"

// BuildInfo says which build of the daemon is running. The binaries fill it from linker flags.
type BuildInfo struct {
	Version   string `json:"version"`
	Commit    string `json:"commit"`
	BuildDate string `json:"buildDate"`
}

// Capability is one optional or planned ability of the daemon and whether this daemon has it.
type Capability struct {
	// Name is the stable identifier a client tests for.
	Name string `json:"name"`
	// Supported is true when the daemon offers it now.
	Supported bool `json:"supported"`
	// Detail explains how it is offered, or why it is not.
	Detail string `json:"detail"`
}

// AuthInfo says how a client authenticates.
type AuthInfo struct {
	// Active is "bearer" when the API needs a bearer token and "none" when it is open on the loopback.
	Active string `json:"active"`
	// Modes lists every mode the daemon can run in.
	Modes []string `json:"modes"`
}

// Compatibility is the verdict on the contract version a client announced.
type Compatibility struct {
	// ClientContract is the version the client announced, echoed back.
	ClientContract string `json:"clientContract"`
	// Compatible is false when the client cannot rely on this daemon.
	Compatible bool `json:"compatible"`
	// Reason says why a client is not compatible; empty when it is.
	Reason string `json:"reason,omitempty"`
}

// Capabilities is what a client learns before it relies on the daemon: which build runs, which contract
// version it speaks, how to authenticate, what it can and cannot do, and, when the client announced its
// own contract version, whether the two fit.
type Capabilities struct {
	Service       string         `json:"service"`
	Build         BuildInfo      `json:"build"`
	APIVersion    string         `json:"apiVersion"`
	Auth          AuthInfo       `json:"auth"`
	Capabilities  []Capability   `json:"capabilities"`
	Compatibility *Compatibility `json:"compatibility,omitempty"`
}

// Capability returns the capability with the given name.
func (c Capabilities) Capability(name string) (Capability, bool) {
	for _, cap := range c.Capabilities {
		if cap.Name == name {
			return cap, true
		}
	}
	return Capability{}, false
}

// CheckClientContract decides whether a client built against contract version client can use a daemon
// that serves version server. The major versions must match, and the client must not expect a newer
// minor version than the daemon serves; an older client of the same major always works.
func CheckClientContract(client, server string) Compatibility {
	out := Compatibility{ClientContract: client}
	c, ok := parseVersion(client)
	if !ok {
		out.Reason = fmt.Sprintf("client contract %q is not a version of the form MAJOR.MINOR.PATCH", client)
		return out
	}
	s, ok := parseVersion(server)
	if !ok {
		out.Reason = fmt.Sprintf("the server contract %q is not a valid version", server)
		return out
	}
	switch {
	case c[0] != s[0]:
		out.Reason = fmt.Sprintf("the client speaks major version %d of the contract and the daemon serves major version %d", c[0], s[0])
	case c[1] > s[1]:
		out.Reason = fmt.Sprintf("the client expects contract %s, which is newer than the %s the daemon serves; upgrade the daemon", client, server)
	default:
		out.Compatible = true
	}
	return out
}

// parseVersion reads MAJOR.MINOR.PATCH.
func parseVersion(v string) ([3]int, bool) {
	var out [3]int
	parts := strings.Split(v, ".")
	if len(parts) != 3 {
		return out, false
	}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return out, false
		}
		out[i] = n
	}
	return out, true
}
