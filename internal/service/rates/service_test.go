package rates

import (
	"io"
	"log"
	"testing"
	"time"

	"market-data-service/internal/provider/external"
	"market-data-service/internal/store/memory"
)

func TestService_GetLatestRates_ReturnsStaleWhenSnapshotIsOld(t *testing.T) {
	store := memory.NewRateStore()

	store.Set(store.Get())
	oldSnapshot := store.Get()
	oldSnapshot.UpdatedAt = time.Now().Add(-2 * time.Minute).UTC()
	store.Set(oldSnapshot)

	logger := log.New(io.Discard, "", 0)
	client := external.NewClient(2*time.Second, logger)

	service := NewService(store, client, logger, time.Minute)

	response := service.GetLatestRates()

	if !response.Stale {
		t.Fatalf("expected stale to be true, got false")
	}
}
