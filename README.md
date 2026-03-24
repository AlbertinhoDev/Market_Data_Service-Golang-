# Market Data Service

Market Data Service is a backend project in Go that demonstrates practical backend patterns:

- REST API with JSON responses
- external API integration
- in-memory storage
- timeout handling
- retry logic
- concurrent-safe access with mutex
- stale data detection
- logging
- basic tests
- simple internal config package for port and timeout settings

## Features

### Endpoints

#### `GET /health`

Returns service health status.

Response:

```text
ok
```

#### `GET /rates/latest`

Returns the latest stored exchange rates.

Example response:

```json
{
  "base": "USD",
  "rates": {
    "EUR": 0.862371,
    "GBP": 0.745382
  },
  "updated_at": "2026-03-24T13:28:36Z",
  "source": "open.er-api.com",
  "stale": false
}
```

#### `POST /rates/refresh`

Fetches fresh exchange rates from an external API and updates in-memory storage.

Example response:

```json
{
  "base": "USD",
  "rates": {
    "EUR": 0.862371,
    "GBP": 0.745382
  },
  "updated_at": "2026-03-24T13:28:36Z",
  "source": "open.er-api.com"
}
```

## Project Structure

```text
cmd/server                 application entry point
internal/app               dependency wiring
internal/model             domain and response models
internal/provider/external external API client
internal/service/rates     business logic
internal/store/memory      in-memory storage
internal/transport/http    HTTP server and handlers
```

## How to Run

```bash
go run ./cmd/server
```

The service starts on `http://localhost:8080`.

Current defaults are defined in [internal/config/config.go](/Users/albert_nastya/Desktop/Develop/Go/MarketDataService/internal/config/config.go):

- HTTP port: `8080`
- external client timeout: `2s`
- stale threshold: `1m`

## Example Requests

```bash
curl http://localhost:8080/health
curl http://localhost:8080/rates/latest
curl -X POST http://localhost:8080/rates/refresh
```

## Running Tests

```bash
go test ./...
```

## Technical Notes

- exchange rates are stored in memory
- data access is protected with `sync.RWMutex`
- external requests use `context.Context`
- the HTTP client uses timeout control
- retry is implemented for repeated attempts
- `stale` becomes `true` when data is older than 1 minute

## External API

This project uses the open endpoint from [ExchangeRate-API](https://www.exchangerate-api.com/docs/free).

## Future Improvements

- configuration via environment variables
- more currencies
- structured logging
- better retry policy
- tests for the external client
- Docker support
