package config

import "os"

// Config holds all configuration for the application
type Config struct {
	Port string
	Env  string
}

// Load returns a new Config struct with values from environment variables
func Load() *Config {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	env := os.Getenv("APP_ENV")
	if env == "" {
		env = "development"
	}

	return &Config{
		Port: port,
		Env:  env,
	}
}
