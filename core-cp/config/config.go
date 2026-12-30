package config

import (
	"os"
	"strings"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	JWT      JWTConfig
	Demo     bool
}

type ServerConfig struct {
	Host            string
	Port            string
	ShutdownTimeout time.Duration
}

type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	SSLMode  string
}

type JWTConfig struct {
	Secret             string
	TokenExpiry        time.Duration
	RefreshTokenExpiry time.Duration
	RefreshSecret      string
}

func LoadConfig() (*Config, error) {
	var config Config

	if _, err := os.Stat("config.yaml"); err == nil {
		viper.SetConfigFile("config.yaml")
		viper.SetConfigType("yaml")
		if err := viper.ReadInConfig(); err != nil {
			return nil, err
		}
		if err := viper.Unmarshal(&config); err != nil {
			return nil, err
		}
	}

	applyEnv(&config)

	if config.Server.Port == "" {
		config.Server.Port = ":8080"
	}
	if config.Server.ShutdownTimeout == 0 {
		config.Server.ShutdownTimeout = 30 * time.Second
	}
	if config.Database.Port == "" {
		config.Database.Port = "5432"
	}
	if config.Database.SSLMode == "" {
		config.Database.SSLMode = "disable"
	}
	if config.JWT.TokenExpiry == 0 {
		config.JWT.TokenExpiry = 24 * time.Hour
	}
	if config.JWT.RefreshTokenExpiry == 0 {
		config.JWT.RefreshTokenExpiry = 168 * time.Hour
	}
	if config.JWT.Secret == "" {
		config.JWT.Secret = "dev-jwt-secret"
	}
	if config.JWT.RefreshSecret == "" {
		config.JWT.RefreshSecret = "dev-refresh-secret"
	}

	return &config, nil
}

func applyEnv(config *Config) {
	if port := os.Getenv("PORT"); port != "" {
		if !strings.HasPrefix(port, ":") {
			port = ":" + port
		}
		config.Server.Port = port
	}
	override(&config.Database.Host, os.Getenv("CODEPAIR_DB_HOST"))
	override(&config.Database.Host, os.Getenv("DATABASE_HOST"))
	override(&config.Database.Host, os.Getenv("DB_HOST"))
	override(&config.Database.Port, os.Getenv("DATABASE_PORT"))
	override(&config.Database.Port, os.Getenv("DB_PORT"))
	override(&config.Database.User, os.Getenv("DATABASE_USER"))
	override(&config.Database.Password, os.Getenv("DATABASE_PASSWORD"))
	override(&config.Database.DBName, os.Getenv("DATABASE_DBNAME"))
	override(&config.Database.SSLMode, os.Getenv("DATABASE_SSLMODE"))
	override(&config.JWT.Secret, os.Getenv("JWT_SECRET"))
	override(&config.JWT.RefreshSecret, os.Getenv("JWT_REFRESH_SECRET"))
	config.Demo = truthy(os.Getenv("DEMO_MODE"))
}

func truthy(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "1", "true", "yes":
		return true
	default:
		return false
	}
}

func override(dst *string, value string) {
	if value != "" {
		*dst = value
	}
}

func (c *DatabaseConfig) GetDSN() string {
	return "host=" + c.Host + " user=" + c.User + " password=" + c.Password +
		" dbname=" + c.DBName + " port=" + c.Port + " sslmode=" + c.SSLMode
}
