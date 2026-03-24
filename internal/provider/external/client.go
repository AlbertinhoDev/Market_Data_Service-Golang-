package external

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"market-data-service/internal/model"
)

type Client struct {
	baseURL    string
	baseCode   string
	httpClient *http.Client
	maxRetries int
	retryDelay time.Duration
	logger     *log.Logger
}

type latestRatesResponse struct {
	Result            string             `json:"result"`
	BaseCode          string             `json:"base_code"`
	TimeLastUpdateUTC string             `json:"time_last_update_utc"`
	Rates             map[string]float64 `json:"rates"`
	ErrorType         string             `json:"error-type"`
}

func NewClient(timeout time.Duration, logger *log.Logger) *Client {
	return &Client{
		baseURL:  "https://open.er-api.com/v6",
		baseCode: "USD",
		httpClient: &http.Client{
			Timeout: timeout,
		},
		maxRetries: 3,
		retryDelay: 300 * time.Millisecond,
		logger:     logger,
	}
}

func (c *Client) FetchLatestRates(ctx context.Context) (model.RateSnapshot, error) {
	var lastErr error

	for attempt := 1; attempt <= c.maxRetries; attempt++ {
		c.logger.Printf("fetch latest rates attempt %d/%d", attempt, c.maxRetries)
		snapshot, err := c.fetchLatestRatesOnce(ctx)

		if err == nil {
			return snapshot, nil
		}

		lastErr = err
		c.logger.Printf("fetch attempt failed: %v", err)

		if attempt == c.maxRetries {
			break
		}

		select {
		case <-time.After(c.retryDelay):
		case <-ctx.Done():
			return model.RateSnapshot{}, ctx.Err()
		}
	}

	return model.RateSnapshot{}, fmt.Errorf("fetch latest rates after %d attempts: %w", c.maxRetries, lastErr)
}

func (c *Client) fetchLatestRatesOnce(ctx context.Context) (model.RateSnapshot, error) {
	url := fmt.Sprintf("%s/latest/%s", c.baseURL, c.baseCode)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return model.RateSnapshot{}, fmt.Errorf("build request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return model.RateSnapshot{}, fmt.Errorf("do request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 500 {
		return model.RateSnapshot{}, fmt.Errorf("external API server error: %d", resp.StatusCode)
	}

	if resp.StatusCode != http.StatusOK {
		return model.RateSnapshot{}, fmt.Errorf("external API returned status %d", resp.StatusCode)
	}

	var apiResp latestRatesResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return model.RateSnapshot{}, fmt.Errorf("decode response: %w", err)
	}

	if apiResp.Result != "success" {
		return model.RateSnapshot{}, fmt.Errorf("external API error: %s", apiResp.ErrorType)
	}

	return model.RateSnapshot{
		Base:      apiResp.BaseCode,
		Rates:     filterRates(apiResp.Rates),
		UpdatedAt: time.Now().UTC(),
		Source:    "open.er-api.com",
	}, nil
}

func filterRates(rates map[string]float64) map[string]float64 {
	filtered := make(map[string]float64)

	for _, code := range []string{"EUR", "GBP"} {
		rate, ok := rates[code]
		if ok {
			filtered[code] = rate
		}
	}

	return filtered
}
