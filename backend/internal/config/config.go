// Package config provides application configuration management using Viper.
package config

import (
	"fmt"
	"log"

	"github.com/spf13/viper"
)

// Config holds all application configuration.
type Config struct {
	Server   ServerConfig   `mapstructure:"server"`
	Database DatabaseConfig `mapstructure:"database"`
	Log      LogConfig      `mapstructure:"log"`
}

// ServerConfig holds server-related configuration.
type ServerConfig struct {
	Port int    `mapstructure:"port"`
	Host string `mapstructure:"host"`
}

// DatabaseConfig holds database-related configuration.
type DatabaseConfig struct {
	Path string `mapstructure:"path"`
}

// LogConfig holds logging-related configuration.
type LogConfig struct {
	Level string `mapstructure:"level"`
	File  string `mapstructure:"file"`
}

// Init initializes the configuration from file and environment variables.
// Priority: Environment variables > Config file > Default values
func Init(configFile string) (*Config, error) {
	if configFile != "" {
		viper.SetConfigFile(configFile)
	} else {
		viper.SetConfigName("config")
		viper.SetConfigType("yaml")
		viper.AddConfigPath(".")
		viper.AddConfigPath("./config")
		viper.AddConfigPath("../config")
		viper.AddConfigPath("../../config")
	}

	// Set default values
	viper.SetDefault("server.port", 8080)
	viper.SetDefault("server.host", "0.0.0.0")
	viper.SetDefault("database.path", "data.db")
	viper.SetDefault("log.level", "info")
	viper.SetDefault("log.file", "app.log")

	// Environment variable overrides
	viper.BindEnv("server.port", "SERVER_PORT")
	viper.BindEnv("server.host", "SERVER_HOST")
	viper.BindEnv("database.path", "DATABASE_PATH")
	viper.BindEnv("log.level", "LOG_LEVEL")
	viper.BindEnv("log.file", "LOG_FILE")

	// Read config file
	if err := viper.ReadInConfig(); err != nil {
		log.Printf("Warning: Failed to read config file: %v (using defaults)", err)
	}

	// Debug configuration
	log.Printf("Configuration loaded: server=%s:%d, db=%s, log=%s",
		viper.GetString("server.host"),
		viper.GetInt("server.port"),
		viper.GetString("database.path"),
		viper.GetString("log.level"))

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	return &cfg, nil
}

// GetConfig returns the current viper instance for direct access if needed.
func GetConfig() *viper.Viper {
	return viper.GetViper()
}
