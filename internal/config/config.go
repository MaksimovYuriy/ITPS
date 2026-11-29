package config

import (
	"fmt"
	"os"
	"time"
)

type Config struct {
	DB   DBConfig
	Log  LogConfig
	HTTP HTTPConfig
}

type DBConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
	SSLMode  string
}

type LogConfig struct {
	File string
}

type HTTPConfig struct {
	Port              string
	Address           string
	ReadTimeout       time.Duration
	WriteTimeout      time.Duration
	ReadHeaderTimeout time.Duration
	IdleTimeout       time.Duration
}

func Load() (*Config, error) {
	db, err := loadDBConfig()
	if err != nil {
		return nil, fmt.Errorf("load database config: %w", err)
	}

	log, err := loadLogConfig()
	if err != nil {
		return nil, fmt.Errorf("load log config: %w", err)
	}

	http, err := loadHTTPConfig()
	if err != nil {
		return nil, fmt.Errorf("load HTTP config: %w", err)
	}

	return &Config{
		DB:   db,
		Log:  log,
		HTTP: http,
	}, nil
}

func loadDBConfig() (DBConfig, error) {
	cfg := DBConfig{
		Host:     os.Getenv("DB_HOST"),
		Port:     os.Getenv("DB_PORT"),
		User:     os.Getenv("DB_USER"),
		Password: os.Getenv("DB_PASSWORD"),
		Name:     os.Getenv("DB_NAME"),
		SSLMode:  os.Getenv("DB_SSLMODE"),
	}
	return cfg, nil
}

func loadLogConfig() (LogConfig, error) {
	cfg := LogConfig{
		File: os.Getenv("LOG_FILE"),
	}
	return cfg, nil
}

func loadHTTPConfig() (HTTPConfig, error) {
	readTimeout, err := time.ParseDuration(os.Getenv("HTTP_READ_TIMEOUT"))
	if err != nil {
		return HTTPConfig{}, err
	}
	writeTimeout, err := time.ParseDuration(os.Getenv("HTTP_WRITE_TIMEOUT"))
	if err != nil {
		return HTTPConfig{}, err
	}
	readHeaderTimeout, err := time.ParseDuration(os.Getenv("HTTP_READ_HEADER_TIMEOUT"))
	if err != nil {
		return HTTPConfig{}, err
	}
	idleTimeout, err := time.ParseDuration(os.Getenv("HTTP_IDLE_TIMEOUT"))
	if err != nil {
		return HTTPConfig{}, err
	}

	cfg := HTTPConfig{
		Address:           os.Getenv("HTTP_ADDRESS"),
		Port:              os.Getenv("HTTP_PORT"),
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		ReadHeaderTimeout: readHeaderTimeout,
		IdleTimeout:       idleTimeout,
	}
	return cfg, nil
}
