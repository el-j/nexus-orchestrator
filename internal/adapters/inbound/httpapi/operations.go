package httpapi

import "net/http"

// handleOperations reports readiness, backlog, failures, routing, cost and, with ?projectPath=, the ingestion
// state of that project. It is for operators and monitors: it carries no prompts, file contents or secrets.
// The reply is 200 with ready:false when a part is down, so a monitor reads the body, not just the status.
func (s *Server) handleOperations(w http.ResponseWriter, r *http.Request) {
	report, err := s.operations.GetOperations(r.Context(), r.URL.Query().Get("projectPath"))
	writeReport(w, "operations", report, err)
}
