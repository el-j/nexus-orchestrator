package httpapi

import (
	"log"
	"net/http"
)

// handleCapabilities reports the build, contract version, authentication mode and capabilities of the
// daemon. It is public, so a client can check that it fits before it authenticates. With
// ?clientContract=MAJOR.MINOR.PATCH the reply carries a verdict on that client version; an incompatible
// client still gets 200, because the report itself is what it asked for.
func (s *Server) handleCapabilities(w http.ResponseWriter, r *http.Request) {
	report, err := s.capabilities.GetCapabilities(r.Context(), r.URL.Query().Get("clientContract"))
	if err != nil {
		log.Printf("httpapi: capabilities: %v", err)
		writeJSONError(w, "internal server error", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, report)
}
