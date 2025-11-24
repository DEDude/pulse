package config

// Config stores runtime configuration for the dashboard.
type Config struct {
	RefreshIntervalSeconds int
	Theme                  string
}

// Load returns default configuration for now.
func Load() Config {
	return Config{
		RefreshIntervalSeconds: 1,
		Theme:                  "dark",
	}
}
