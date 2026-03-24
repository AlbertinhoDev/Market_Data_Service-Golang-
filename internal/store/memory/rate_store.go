package memory

import (
	"market-data-service/internal/model"
	"sync"
	"time"
)

type RateStore struct {
	mu   sync.RWMutex
	data model.RateSnapshot
}

func NewRateStore() *RateStore {
	return &RateStore{
		data: model.RateSnapshot{
			Base: "USD",
			Rates: map[string]float64{
				"EUR": 0.92,
				"GBP": 0.79,
			},
			UpdatedAt: time.Now().UTC(),
			Source:    "memory",
		},
	}
}

func (s *RateStore) Get() model.RateSnapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.data
}

func (s *RateStore) Set(snapshot model.RateSnapshot) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.data = snapshot
}
