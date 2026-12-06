package httpapi

import (
	"crypto/rand"
	_ "embed" // dashboardTemplateHTML is dashboard.html
	"encoding/base64"
	"html/template"
	"net/http"
)

// dashboardTemplateHTML is the light dashboard page; {{.Nonce}} is filled in on every request.
//
//go:embed dashboard.html
var dashboardTemplateHTML string

// dashboardTmpl is the parsed dashboard page.
var dashboardTmpl = template.Must(template.New("dashboard").Parse(dashboardTemplateHTML))

type dashboardData struct{ Nonce string }

// generateNonce makes the random value that lets the dashboard's inline script pass the content
// security policy once.
func generateNonce() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b) // crypto/rand.Read never returns an error: it ends the program if the system has no randomness
	return base64.StdEncoding.EncodeToString(b)
}

// handleUI serves the dashboard page with a fresh nonce in its security headers.
func (*Server) handleUI(w http.ResponseWriter, _ *http.Request) {
	nonce := generateNonce()
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("Content-Security-Policy",
		"default-src 'self'; style-src 'nonce-"+nonce+"'; script-src 'nonce-"+nonce+"'")
	if err := dashboardTmpl.Execute(w, dashboardData{Nonce: nonce}); err != nil {
		http.Error(w, "template error", http.StatusInternalServerError)
	}
}
