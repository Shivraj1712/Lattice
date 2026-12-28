package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

type Config struct {
	AppEnv   string `env:"APP_ENV" envDefault:"DEVELOPMENT"`
	HTTP     HTTPConfig
	Postgres PostgresConfig
	Redis    RedisConfig
	Auth     AuthConfig
	Google   GoogleConfig
}

type HTTPConfig struct {
	HTTPPort            string        `env:"HTTP_PORT" envDefault:"8080"`
	HTTPReadTimeout     time.Duration `env:"HTTP_READ_TIMEOUT" envDefault:"3s"`
	HTTPWriteTimeout    time.Duration `env:"HTTP_WRITE_TIMEOUT" envDefault:"5s"`
	HTTPIdleTimeout     time.Duration `env:"HTTP_IDLE_TIMEOUT" envDefault:"30s"`
	HTTPShutdownTimeout time.Duration `env:"HTTP_SHUTDOWN_TIMEOUT" envDefault:"10s"`
	HTTPTrustProxy      bool          `env:"HTTP_TRUST_PROXY" envDefault:"true"`
	HTTPLinkLocal       bool          `env:"HTTP_LINK_LOCAL" envDefault:"true"`
	HTTPPrivate         bool          `env:"HTTP_PRIVATE" envDefault:"true"`
	HTTPIPValidation    bool          `env:"HTTP_IP_VALIDATION" envDefault:"true"`
	HTTPFrontendOrigin  string        `env:"HTTP_FRONTEND_ORIGIN" envDefault:"http://localhost:3000"`
	HTTPBodyLimit       int           `env:"HTTP_BODY_LIMIT" envDefault:"4194304"`
}

type PostgresConfig struct {
	URL                    string        `env:"DATABASE_URL,required"`
	PostgresMaxConns       int32         `env:"POSTGRES_MAX_CONNS" envDefault:"40"`
	PostgresMinConns       int32         `env:"POSTGRES_MIN_CONNS" envDefault:"4"`
	PostgresMaxOpenTimeout time.Duration `env:"POSTGRES_MAX_OPEN_TIMEOUT" envDefault:"30m"`
	PostgresMaxIdleTimeout time.Duration `env:"POSTGRES_MAX_IDLE_TIMEOUT" envDefault:"1h"`
}

type RedisConfig struct {
	URL               string        `env:"REDIS_URL,required"`
	RedisReadTimeout  time.Duration `env:"REDIS_READ_TIMEOUT" envDefault:"5s"`
	RedisWriteTimeout time.Duration `env:"REDIS_WRITE_TIMEOUT" envDefault:"5s"`
}

type AuthConfig struct {
	AccessSecret    string        `env:"ACCESS_SECRET,required"`
	RefreshSecret   string        `env:"REFRESH_SECRET,required"`
	AccessTokenTTL  time.Duration `env:"ACCESS_TOKEN_TTL" envDefault:"15m"`
	RefreshTokenTTL time.Duration `env:"REFRESH_TOKEN_TTL" envDefault:"168h"`
}

type GoogleConfig struct {
	GoogleClient      string `env:"GOOGLE_CLIENT,required"`
	GoogleSecret      string `env:"GOOGLE_SECRET,required"`
	GoogleCallbackURL string `env:"GOOGLE_CALLBACK_URL" envDefault:"http://localhost:8080/api/v2/google/callback"`
}

func Fetch() (Config, error) {
	app_env := os.Getenv("APP_ENV")
	isProd := false
	if app_env == "PRODUCTION" {
		isProd = true
	}
	if !isProd {
		_ = godotenv.Load()
	}
	var cfg Config
	if err := env.Parse(&cfg); err != nil {
		return Config{}, fmt.Errorf("failed to fetch Configuration parsing: %w", err)
	}
	if err := cfg.validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (c *Config) validate() error {
	var errs []error
	port, err := strconv.Atoi(c.HTTP.HTTPPort)
	if err != nil || port < 1 || port > 65535 {
		errs = append(errs, errors.New("invalid port"))
	}
	if len(c.Postgres.URL) == 0 {
		errs = append(errs, errors.New("invalid database connection string"))
	}
	if c.Postgres.PostgresMinConns <= 0 || c.Postgres.PostgresMaxConns <= 0 || c.Postgres.PostgresMaxConns < c.Postgres.PostgresMinConns {
		errs = append(errs, errors.New("invalid configuration for postgres connections"))
	}
	if len(c.Redis.URL) == 0 {
		errs = append(errs, errors.New("invalid redis connection string"))
	}
	if len(c.Google.GoogleClient) == 0 || len(c.Google.GoogleSecret) == 0 {
		errs = append(errs, errors.New("invalid google credentials"))
	}
	if len(c.Auth.AccessSecret) < 32 {
		errs = append(errs, errors.New("invalid access secret"))
	}
	if len(c.Auth.RefreshSecret) < 32 {
		errs = append(errs, errors.New("invalid refresh secret"))
	}
	if c.Auth.AccessSecret == c.Auth.RefreshSecret {
		errs = append(errs, errors.New("both the access and refresh secret are same"))
	}
	if c.Auth.AccessTokenTTL <= 0 || c.Auth.RefreshTokenTTL <= 0 || c.Auth.RefreshTokenTTL <= c.Auth.AccessTokenTTL {
		errs = append(errs, errors.New("invalid time limit for authorization"))
	}
	return errors.Join(errs...)
}
