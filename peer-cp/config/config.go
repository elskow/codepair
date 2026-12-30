package config

import (
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	Demo   bool `mapstructure:"demo"`
	Server struct {
		Address            string        `mapstructure:"address"`
		StunServerURL      string        `mapstructure:"stun_server_url"`
		ICETransportPolicy string        `mapstructure:"ice_transport_policy"`
		CleanupInterval    time.Duration `mapstructure:"cleanup_interval"`
		ValidateInterval   time.Duration `mapstructure:"validate_interval"`
		ShutdownTimeout    time.Duration `mapstructure:"shutdown_timeout"`
	} `mapstructure:"server"`
	Core struct {
		BaseURL string `mapstructure:"base_url"`
	} `mapstructure:"core"`
	Turn struct {
		URLs       []string      `mapstructure:"urls"`
		Username   string        `mapstructure:"username"`
		Credential string        `mapstructure:"credential"`
		KeyID      string        `mapstructure:"key_id"`
		APIToken   string        `mapstructure:"api_token"`
		TTL        time.Duration `mapstructure:"ttl"`
	} `mapstructure:"turn"`
}

func LoadConfig(configFile string) (Config, error) {
	var config Config

	if _, err := os.Stat(configFile); err == nil {
		viper.SetConfigFile(configFile)
		viper.SetConfigType("yaml")
		if err := viper.ReadInConfig(); err != nil {
			return Config{}, err
		}
		if err := viper.Unmarshal(&config); err != nil {
			return Config{}, err
		}
	}

	applyEnv(&config)

	if config.Server.Address == "" {
		config.Server.Address = ":8081"
	}
	if config.Server.StunServerURL == "" {
		config.Server.StunServerURL = "stun:stun.cloudflare.com:3478"
	}
	if config.Server.CleanupInterval <= 0 {
		config.Server.CleanupInterval = time.Minute
	}
	if config.Server.ValidateInterval <= 0 {
		config.Server.ValidateInterval = 5 * time.Minute
	}
	if config.Server.ShutdownTimeout <= 0 {
		config.Server.ShutdownTimeout = 30 * time.Second
	}
	if config.Core.BaseURL == "" {
		config.Core.BaseURL = "http://localhost:8000"
	}
	if config.Turn.TTL <= 0 {
		config.Turn.TTL = 24 * time.Hour
	}

	return config, nil
}

func applyEnv(config *Config) {
	value := strings.ToLower(strings.TrimSpace(os.Getenv("DEMO_MODE")))
	config.Demo = value == "1" || value == "true" || value == "yes"
	if port := os.Getenv("PORT"); port != "" {
		if !strings.HasPrefix(port, ":") {
			port = ":" + port
		}
		config.Server.Address = port
	}
	if host := os.Getenv("CODEPAIR_CORE_HOST"); host != "" {
		config.Core.BaseURL = "http://" + host + ":8080"
	}
	if host := os.Getenv("CORE_HOST"); host != "" {
		port := os.Getenv("CORE_PORT")
		if port == "" {
			port = "8080"
		}
		config.Core.BaseURL = "http://" + host + ":" + port
	}
	override(&config.Core.BaseURL, os.Getenv("CORE_BASE_URL"))
	override(&config.Server.StunServerURL, os.Getenv("STUN_SERVER_URL"))
	override(&config.Server.ICETransportPolicy, os.Getenv("ICE_TRANSPORT_POLICY"))
	if raw := os.Getenv("TURN_URLS"); raw != "" {
		config.Turn.URLs = strings.Split(raw, ",")
	}
	override(&config.Turn.Username, os.Getenv("TURN_USERNAME"))
	override(&config.Turn.Credential, os.Getenv("TURN_CREDENTIAL"))
	override(&config.Turn.KeyID, os.Getenv("TURN_KEY_ID"))
	override(&config.Turn.APIToken, os.Getenv("TURN_KEY_API_TOKEN"))
	if raw := os.Getenv("TURN_TTL"); raw != "" {
		if ttl, err := strconv.Atoi(raw); err == nil {
			config.Turn.TTL = time.Duration(ttl) * time.Second
		}
	}
}

func override(dst *string, value string) {
	if value != "" {
		*dst = value
	}
}
