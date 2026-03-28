package config

import (
	"fmt"
	"net"
	"os"
	"strconv"
	"time"
)

type Config struct {
	// Host for listening, usually localhost so default is 127.0.0.1
	// Env variable NTUND_HOST
	Host string

	// Port for listening, default is 8080
	// Env variable NTUND_PORT
	Port int

	// RoomsTTL is the time to live for any created rooms, default is 1h but can be changed
	// through env variable NTUND_ROOM_TTL
	RoomsTTL time.Duration
}

func NewConfig() (*Config, error) {
	cfg := &Config{
		Host:     envOr("NTUND_HOST", "127.0.0.1"),
		Port:     intOr("NTUND_PORT", 8080),
		RoomsTTL: durationOr("NTUND_ROOMS_TTL", 1*time.Hour),
	}

	if err := cfg.validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

func (c *Config) validate() error {
	_, err := net.ResolveTCPAddr("tcp", fmt.Sprintf("%s:%d", c.Host, c.Port))
	if err != nil {
		return fmt.Errorf("invalid host/port: %v", err)
	}

	if c.RoomsTTL < 1*time.Minute || c.RoomsTTL > 1*time.Hour {
		return fmt.Errorf("NTUND_ROOM_TTL is required to be at least 1 minute and at most 1 hour, got %s", c.RoomsTTL.String())
	}

	return nil
}

func (c *Config) String() string {
	return fmt.Sprintf("host=%s port=%d ttl=%s", c.Host, c.Port, c.RoomsTTL)
}

// Helpers
func envOr(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}

func intOr(key string, fallback int) int {
	vStr, ok := os.LookupEnv(key)
	if !ok || vStr == "" {
		return fallback
	}
	v, err := strconv.Atoi(vStr)
	if err != nil {
		return fallback
	}
	return v
}

func durationOr(key string, fallback time.Duration) time.Duration {
	vStr, ok := os.LookupEnv(key)
	if !ok || vStr == "" {
		return fallback
	}
	v, err := time.ParseDuration(vStr)
	if err != nil {
		return fallback
	}
	return v
}
