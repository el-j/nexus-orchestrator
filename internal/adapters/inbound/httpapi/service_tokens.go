package httpapi

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
)

// The scopes of a service token. Admin covers submit, and submit covers read.
const (
	scopeRead   = "read"
	scopeSubmit = "submit"
	scopeAdmin  = "admin"
)

// minServiceTokenLen is the shortest service token accepted: shorter ones are guessable.
const minServiceTokenLen = 12

// serviceToken is one consumer's credential: a name for the log, the secret and what it may do.
type serviceToken struct {
	Name   string   `json:"name"`
	Token  string   `json:"token"`
	Scopes []string `json:"scopes"`
}

// parseServiceTokens reads the value of NEXUS_SERVICE_TOKENS, a JSON array of {name, token, scopes}. An empty
// value means none. A malformed entry fails the whole value, so a typo cannot silently leave a consumer with
// more or less access than intended.
func parseServiceTokens(raw string) ([]serviceToken, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	var tokens []serviceToken
	if err := json.Unmarshal([]byte(raw), &tokens); err != nil {
		return nil, fmt.Errorf("NEXUS_SERVICE_TOKENS is not a JSON array of {name, token, scopes}: %w", err)
	}
	seen := map[string]bool{}
	for _, t := range tokens {
		switch {
		case t.Name == "":
			return nil, errors.New("NEXUS_SERVICE_TOKENS: every token needs a name")
		case len(t.Token) < minServiceTokenLen:
			return nil, fmt.Errorf("NEXUS_SERVICE_TOKENS: the token of %q is shorter than %d characters", t.Name, minServiceTokenLen)
		case len(t.Scopes) == 0:
			return nil, fmt.Errorf("NEXUS_SERVICE_TOKENS: %q has no scopes", t.Name)
		case seen[t.Token]:
			return nil, fmt.Errorf("NEXUS_SERVICE_TOKENS: %q repeats a token", t.Name)
		}
		for _, sc := range t.Scopes {
			if sc != scopeRead && sc != scopeSubmit && sc != scopeAdmin {
				return nil, fmt.Errorf("NEXUS_SERVICE_TOKENS: %q has the unknown scope %q (read, submit, admin)", t.Name, sc)
			}
		}
		seen[t.Token] = true
	}
	return tokens, nil
}

// hasPrefixPath reports whether path is prefix or below it.
func hasPrefixPath(path, prefix string) bool {
	return path == prefix || strings.HasPrefix(path, prefix+"/")
}

// requiredScope is the scope a request needs. Reads need read, except the daemon's and the providers'
// configuration, which is for operators and needs admin. Writes need submit, except the ones that change
// the daemon itself (providers, settings, policy), delete or purge anything, or end a session, which need
// admin.
func requiredScope(method, path string) string {
	if hasPrefixPath(path, "/api/config") || hasPrefixPath(path, "/api/providers/config") {
		return scopeAdmin
	}
	if method == http.MethodGet || method == http.MethodHead || method == http.MethodOptions {
		return scopeRead
	}
	if hasPrefixPath(path, "/api/providers") || hasPrefixPath(path, "/api/policy") || method == http.MethodDelete ||
		strings.HasSuffix(path, "/purge") || strings.HasSuffix(path, "/terminate") {
		return scopeAdmin
	}
	return scopeSubmit
}

// scopeAllows reports whether a token holding have may do something that needs need.
func scopeAllows(have []string, need string) bool {
	for _, h := range have {
		switch {
		case h == scopeAdmin:
			return true
		case h == scopeSubmit && need != scopeAdmin:
			return true
		case h == need:
			return true
		}
	}
	return false
}

// serviceTokens is the parsed NEXUS_SERVICE_TOKENS, read once.
type serviceTokens struct {
	once   sync.Once
	tokens []serviceToken
}

// get returns the configured tokens. A value that does not parse is logged once and treated as no tokens,
// which keeps the daemon's own token in force rather than opening anything.
func (st *serviceTokens) get() []serviceToken {
	st.once.Do(func() {
		tokens, err := parseServiceTokens(os.Getenv("NEXUS_SERVICE_TOKENS"))
		if err != nil {
			log.Printf("httpapi: %v; service tokens are ignored", err)
			return
		}
		st.tokens = tokens
	})
	return st.tokens
}

// match returns the service token a bearer value is, comparing every one in constant time.
func (st *serviceTokens) match(given string) (serviceToken, bool) {
	var found serviceToken
	ok := false
	for _, t := range st.get() {
		if subtle.ConstantTimeCompare([]byte(given), []byte(t.Token)) == 1 {
			found, ok = t, true
		}
	}
	return found, ok
}
