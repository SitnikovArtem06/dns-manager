package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/SitnikovArtem06/dns-manager/internal/dns"
)

func (h *Handler) handleServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, dns.ErrInvalidIp):
		h.writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, dns.ErrAlreadyExists):
		h.writeError(w, http.StatusConflict, err.Error())
	case errors.Is(err, dns.ErrNotFound):
		h.writeError(w, http.StatusNotFound, err.Error())
	default:
		h.logger.Printf("dns service error: %v", err)
		h.writeError(w, http.StatusInternalServerError, "internal server error")
	}
}

func (h *Handler) writeError(w http.ResponseWriter, statusCode int, message string) {
	h.writeJSON(w, statusCode, dnsResponse{Error: message})
}

func (h *Handler) writeJSON(w http.ResponseWriter, statusCode int, payload dnsResponse) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		h.logger.Printf("encode response: %v", err)
	}
}
