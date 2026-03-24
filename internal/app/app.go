package app

import (
	"log"
	"net/http"
	"os"

	"market-data-service/internal/config"
	"market-data-service/internal/provider/external"
	ratesservice "market-data-service/internal/service/rates"
	"market-data-service/internal/store/memory"
	apphttp "market-data-service/internal/transport/http"
	"market-data-service/internal/transport/http/handler"
)

func NewServer() *http.Server {
	cfg := config.New()
	logger := log.New(os.Stdout, "[market-data-service] ", log.LstdFlags)

	rateStore := memory.NewRateStore()
	rateClient := external.NewClient(cfg.ClientTimeout, logger)
	ratesService := ratesservice.NewService(rateStore, rateClient, logger, cfg.StaleAfter)
	ratesHandler := handler.NewRatesHandler(ratesService, logger)

	return apphttp.NewServer(ratesHandler, cfg.HTTPPort)
}
