// Package config holds runtime configuration for the backend.
package config

import "os"

// Config contains the server's listening address.
type Config struct {
	Addr string
}

// Load reads configuration from the environment.
func Load() Config {
	addr := os.Getenv("LEMIN_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	return Config{Addr: addr}
}
