package config

import (
	"fmt"

	"github.com/spf13/viper"
)

// Config holds all application-wide configuration.
type Config struct {
	DBDSN        string `mapstructure:"DB_DSN"`
	BotToken     string `mapstructure:"BOT_TOKEN"`
	ImageBaseDir string `mapstructure:"IMAGE_BASE_DIR"`
	AdminTelegramIDs []int64 `mapstructure:"ADMIN_TELEGRAM_IDS"` // Tambahkan ini
}

// LoadConfig loads configuration from file or environment variables.
func LoadConfig() (*Config, error) {
	viper.AddConfigPath(".") // Look for config in the current directory
	viper.SetConfigName(".env") // Name of config file (without extension)
	viper.SetConfigType("env")  // Type of config file

	viper.AutomaticEnv() // Read environment variables that match

	err := viper.ReadInConfig()
	if err != nil {
		// Jika file .env tidak ditemukan, itu bukan error fatal,
		// karena kita masih bisa mengambil dari environment variables.
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("gagal membaca file konfigurasi: %w", err)
		}
	}

	var cfg Config
	err = viper.Unmarshal(&cfg)
	if err != nil {
		return nil, fmt.Errorf("gagal unmarshal konfigurasi: %w", err)
	}

	// Validasi bahwa variabel penting tidak kosong
	if cfg.DBDSN == "" {
		return nil, fmt.Errorf("konfigurasi DB_DSN tidak ditemukan")
	}
	if cfg.BotToken == "" {
		return nil, fmt.Errorf("konfigurasi BOT_TOKEN tidak ditemukan")
	}
	if cfg.ImageBaseDir == "" {
		return nil, fmt.Errorf("konfigurasi IMAGE_BASE_DIR tidak ditemukan")
	}
	if len(cfg.AdminTelegramIDs) == 0 {
		return nil, fmt.Errorf("konfigurasi ADMIN_TELEGRAM_IDS tidak ditemukan atau kosong")
	}

	return &cfg, nil
}
