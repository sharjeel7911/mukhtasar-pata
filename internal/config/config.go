package config

// Config represents the configuration settings for the application.
type Config struct {
	Address  string
	BaseURL  string
	DataFile string
	APIKey   string
}

// DefaultConfig returns a Config struct with default values for the application.
func DefaultConfig() Config {
	return Config{
		Address:  ":8080",
		BaseURL:  "http://localhost:8080",
		DataFile: "data/chota-url.json",
	}
}
