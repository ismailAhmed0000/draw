package config

import (
	"fmt"
	"time"

	"github.com/caarlos0/env/v10"
	"github.com/joho/godotenv"
)

type Config struct {
	AppEnv              string        `env:"APP_ENV" envDefault:"development"`
	HTTPPort            string        `env:"HTTP_PORT" envDefault:"8080"`
	DatabaseURL         string        `env:"DATABASE_URL,required"`
	DBMaxConns          int32         `env:"DB_MAX_CONNS" envDefault:"10"`
	JWTSecret           string        `env:"JWT_SECRET,required"`
	JWTAccessTTL        time.Duration `env:"JWT_ACCESS_TTL" envDefault:"15m"`
	JWTRefreshTTL       time.Duration `env:"JWT_REFRESH_TTL" envDefault:"720h"`
	BcryptCost          int           `env:"BCRYPT_COST" envDefault:"12"`
	CORSAllowedOrigins  string        `env:"CORS_ALLOWED_ORIGINS" envDefault:"*"`
	LogLevel            string        `env:"LOG_LEVEL" envDefault:"info"`
	AutoMigrate         bool          `env:"AUTO_MIGRATE" envDefault:"true"`
	DefaultUserTimezone string        `env:"DEFAULT_USER_TIMEZONE" envDefault:"UTC"`
}

// Load reads a local .env file if present (dev convenience only — never
// required in prod, where real env vars are injected directly) and parses
// the process environment into a Config.
func Load() (*Config, error) {
	_ = godotenv.Load()

	cfg := &Config{}
	if err := env.Parse(cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	return cfg, nil
}
