package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

// Config holds application configuration.
type Config struct {
	Network   string   `mapstructure:"network"`
	Addresses []string `mapstructure:"addresses"`
	InfuraKey string   `mapstructure:"infura_key"`
	Pending   bool     `mapstructure:"pending"`
	Export    string   `mapstructure:"export"`
}

// Load reads configuration from file and environment.
func Load(cfgFile string) (*Config, error) {
	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, err
		}
		viper.AddConfigPath(home)
		viper.AddConfigPath(".")
		viper.SetConfigName(".txmonitor")
		viper.SetConfigType("yaml")
	}

	viper.SetDefault("network", "ethereum")
	viper.SetDefault("pending", false)

	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("config error: %w", err)
		}
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, err
	}

	// Replace Infura placeholders if key is provided
	if cfg.InfuraKey != "" {
		replaceInfuraKey(cfg.InfuraKey)
	}

	return &cfg, nil
}

// DefaultConfigPath returns the default config file path.
func DefaultConfigPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".txmonitor.yaml")
}

func replaceInfuraKey(key string) {
	networks := viper.GetStringMapString("networks")
	for name, endpoint := range networks {
		viper.Set("networks."+name, replaceKey(endpoint, key))
	}
}

func replaceKey(endpoint, key string) string {
	// Simple placeholder replacement
	if len(endpoint) > 0 {
		return endpoint
	}
	return endpoint + key
}
