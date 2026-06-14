package config

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"

	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

type AppConfig struct {
	Server struct {
		Port string `mapstructure:"port"`
	} `mapstructure:"server"`
	Database struct {
		Host     string `mapstructure:"host"`
		Port     string `mapstructure:"port"`
		User     string `mapstructure:"user"`
		Name     string `mapstructure:"dbname"`
		Password string `mapstructure:"password"`
		SSLMode  string `mapstructure:"sslmode"`
	} `mapstructure:"database"`
	JWT struct {
		Secret   string `mapstructure:"secret"`
		Issuer   string `mapstructure:"issuer"`
		TTLHours int    `mapstructure:"ttl_hours"`
	} `mapstructure:"jwt"`
}

func LoadConfig() (AppConfig, error) {
	root, err := findProjectRoot()
	if err != nil {
		return AppConfig{}, err
	}

	_ = godotenv.Load(filepath.Join(root, "config", ".env"))

	data, err := os.ReadFile(filepath.Join(root, "config", "config.yaml"))
	if err != nil {
		return AppConfig{}, fmt.Errorf("read config file: %w", err)
	}

	expandedData := os.ExpandEnv(string(data))
	v := viper.New()
	v.SetConfigType("yaml")
	if err := v.ReadConfig(bytes.NewBufferString(expandedData)); err != nil {
		return AppConfig{}, fmt.Errorf("parse config: %w", err)
	}

	var cfg AppConfig
	if err := v.Unmarshal(&cfg); err != nil {
		return AppConfig{}, fmt.Errorf("unmarshal config: %w", err)
	}

	return cfg, nil
}

func ProjectRoot() (string, error) {
	return findProjectRoot()
}

func (c AppConfig) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		c.Database.Host,
		c.Database.Port,
		c.Database.User,
		c.Database.Password,
		c.Database.Name,
		c.Database.SSLMode,
	)
}

func findProjectRoot() (string, error) {
	wd, err := os.Getwd()
	if err != nil {
		return "", err
	}

	for dir := wd; ; dir = filepath.Dir(dir) {
		if _, err := os.Stat(filepath.Join(dir, "config", "config.yaml")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
	}

	return "", fmt.Errorf("config/config.yaml not found in any parent directory")
}
