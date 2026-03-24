package config

import "time"

type Config struct {
	HTTPPort      string
	ClientTimeout time.Duration
	StaleAfter    time.Duration
}

func New() Config {
	return Config{
		HTTPPort:      "8080",
		ClientTimeout: 2 * time.Second,
		StaleAfter:    1 * time.Minute,
	}
}
