package handler

import (
	"encoding/json"
	"log"
	"net/http"

	ratesservice "market-data-service/internal/service/rates"
)

type RatesHandler struct {
	service *ratesservice.Service
	logger  *log.Logger
}

func NewRatesHandler(service *ratesservice.Service, logger *log.Logger) *RatesHandler {
	return &RatesHandler{
		service: service,
		logger:  logger,
	}
}

func (h *RatesHandler) GetLatestRates(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{
			"error": "method not allowed",
		})

		return
	}

	h.logger.Printf("incoming request: method=%s path=%s", r.Method, r.URL.Path)
	snapshot := h.service.GetLatestRates()
	writeJSON(w, http.StatusOK, snapshot)
}

func (h *RatesHandler) RefreshRates(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{
			"error": "method not allowed",
		})
		return
	}

	h.logger.Printf("incoming request: method=%s path=%s", r.Method, r.URL.Path)
	snapshot, err := h.service.RefreshRates(r.Context())

	if err != nil {
		writeJSON(w, http.StatusGatewayTimeout, map[string]string{
			"error": err.Error(),
		})
		return
	}

	writeJSON(w, http.StatusOK, snapshot)
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
