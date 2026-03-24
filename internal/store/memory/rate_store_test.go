package memory

import (
	"testing"
	"time"

	"market-data-service/internal/model"
)

func TestRateStore_SetAndGet(t *testing.T) {
	store := NewRateStore()

	expected := model.RateSnapshot{
		Base: "USD",
		Rates: map[string]float64{
			"EUR": 0.95,
			"GBP": 0.81,
		},
		UpdatedAt: time.Now().UTC(),
		Source:    "test",
	}

	store.Set(expected)

	actual := store.Get()

	if actual.Base != expected.Base {
		t.Fatalf("expected base %q, got %q", expected.Base, actual.Base)
	}

	if actual.Source != expected.Source {
		t.Fatalf("expected source %q, got %q", expected.Source, actual.Source)
	}

	if actual.Rates["EUR"] != expected.Rates["EUR"] {
		t.Fatalf("expected EUR rate %v, got %v", expected.Rates["EUR"], actual.Rates["EUR"])
	}

	if actual.Rates["GBP"] != expected.Rates["GBP"] {
		t.Fatalf("expected GBP rate %v, got %v", expected.Rates["GBP"], actual.Rates["GBP"])
	}
}
