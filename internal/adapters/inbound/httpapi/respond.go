package httpapi

import (
	"errors"
	"log"
	"net/http"

	"nexus-orchestrator/internal/core/domain"
)

// writeNoContentOrError finishes a handler whose success answer is a bare 204. A nil err answers
// 204; domain.ErrNotFound answers 404 with the message notFound; any other error is logged as op
// and answers a generic 500, so internal detail never reaches the client.
func writeNoContentOrError(w http.ResponseWriter, err error, notFound, op string) {
	switch {
	case err == nil:
		w.WriteHeader(http.StatusNoContent)
	case errors.Is(err, domain.ErrNotFound):
		writeJSONError(w, notFound, http.StatusNotFound)
	default:
		log.Printf("httpapi: %s: %v", op, err)
		writeJSONError(w, "internal server error", http.StatusInternalServerError)
	}
}
