package http

import (
	"fmt"
	"net/http"

	"market-data-service/internal/transport/http/handler"
)

func NewServer(ratesHandler *handler.RatesHandler, port string) *http.Server {
	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})

	mux.HandleFunc("/rates/latest", ratesHandler.GetLatestRates)
	mux.HandleFunc("/rates/refresh", ratesHandler.RefreshRates)

	return &http.Server{
		Addr:    fmt.Sprintf(":%s", port),
		Handler: mux,
	}
}
