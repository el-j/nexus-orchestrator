package httpapi

import (
	"log"
	"net/http"
)

// handleListMissions answers GET /api/missions: the live snapshot of every task being worked on now.
func (s *Server) handleListMissions(w http.ResponseWriter, r *http.Request) {
	missions, err := s.orch.Missions(r.Context())
	if err != nil {
		log.Printf("httpapi: list missions: %v", err)
		writeJSONError(w, "internal server error", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, missions)
}
