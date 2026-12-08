package httpapi

import (
	"log"
	"net/http"
)

// writeReport answers a report request: the report as JSON, or a 500 that does not repeat the cause.
func writeReport(w http.ResponseWriter, name string, report any, err error) {
	if err != nil {
		log.Printf("httpapi: %s: %v", name, err)
		writeJSONError(w, "internal server error", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, report)
}
