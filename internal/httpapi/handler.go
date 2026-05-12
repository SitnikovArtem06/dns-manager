package httpapi

import (
	"encoding/json"
	"log"
	"net/http"
)

type Handler struct {
	service DNSService
	logger  *log.Logger
}

func NewHandler(service DNSService, logger *log.Logger) http.Handler {
	h := &Handler{
		service: service,
		logger:  logger,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /dns", h.List)
	mux.HandleFunc("POST /dns", h.Add)
	mux.HandleFunc("DELETE /dns/{ip}", h.Delete)

	return h.loggingMiddleware(mux)
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	servers, err := h.service.List()
	if err != nil {
		h.logger.Printf("list dns servers: %v", err)
		h.writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	h.writeJSON(w, http.StatusOK, dnsResponse{Servers: servers})
}

func (h *Handler) Add(w http.ResponseWriter, r *http.Request) {
	var req dnsRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid json body")
		return
	}

	if err := h.service.Add(req.IP); err != nil {
		h.handleServiceError(w, err)
		return
	}

	h.writeJSON(w, http.StatusOK, dnsResponse{})
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	ip := r.PathValue("ip")

	if err := h.service.Remove(ip); err != nil {
		h.handleServiceError(w, err)
		return
	}

	h.writeJSON(w, http.StatusOK, dnsResponse{})
}
