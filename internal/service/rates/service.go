package rates

import (
	"context"
	"log"
	"time"

	"market-data-service/internal/model"
	"market-data-service/internal/provider/external"
	"market-data-service/internal/store/memory"
)

type Service struct {
	store      *memory.RateStore
	client     *external.Client
	logger     *log.Logger
	staleAfter time.Duration
}

func NewService(store *memory.RateStore, client *external.Client, logger *log.Logger, staleAfter time.Duration) *Service {
	return &Service{
		store:      store,
		client:     client,
		logger:     logger,
		staleAfter: staleAfter,
	}
}

func (s *Service) GetLatestRates() model.LatestRatesResponse {
	snapshot := s.store.Get()

	response := model.LatestRatesResponse{
		Base:      snapshot.Base,
		Rates:     snapshot.Rates,
		UpdatedAt: snapshot.UpdatedAt,
		Source:    snapshot.Source,
		Stale:     s.isStale(snapshot),
	}

	s.logger.Printf("latest rates requested: source=%s updated_at=%s stale=%t", response.Source, response.UpdatedAt.Format(time.RFC3339), response.Stale)
	return response
}

func (s *Service) RefreshRates(ctx context.Context) (model.RateSnapshot, error) {
	s.logger.Println("refreshing rates from external provider")
	snapshot, err := s.client.FetchLatestRates(ctx)

	if err != nil {
		return model.RateSnapshot{}, err
	}

	s.store.Set(snapshot)
	s.logger.Printf("rates refreshed successfully: source=%s updated_at=%s", snapshot.Source, snapshot.UpdatedAt.Format(time.RFC3339))
	return snapshot, nil
}

func (s *Service) isStale(snapshot model.RateSnapshot) bool {
	if snapshot.UpdatedAt.IsZero() {
		return true
	}

	return time.Since(snapshot.UpdatedAt) > s.staleAfter
}
