package config

import "os"

type Config struct{ ServerAddr, AuthURL, JWTSecret, DataFile string }

func Load() Config {
	return Config{get("SERVER_ADDR", ":8080"), get("AUTH_URL", "http://127.0.0.1:8000"), get("JWT_SECRET", "dev-only-change-this-secret-32chars"), get("DATA_FILE", "data/correos.json")}
}
func get(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
