package config

import (
	"errors"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	App struct {
		Name     string `yaml:"name"`
		Env      string `yaml:"env"`
		LogLevel string `yaml:"log_level"`
	} `yaml:"app"`
	HTTP struct {
		Addr string `yaml:"addr"`
	} `yaml:"http"`
	GRPC struct {
		Addr string `yaml:"addr"`
	} `yaml:"grpc"`
	Metrics struct {
		Addr string `yaml:"addr"`
	} `yaml:"metrics"`
	Pprof struct {
		Addr string `yaml:"addr"`
	} `yaml:"pprof"`
	Logstash struct {
		Addr string `yaml:"addr"`
	} `yaml:"logstash"`
	Postgres struct {
		DSN      string `yaml:"dsn"`
		MaxConns int32  `yaml:"max_conns"`
		MinConns int32  `yaml:"min_conns"`
	} `yaml:"postgres"`
	Redis struct {
		Addr           string        `yaml:"addr"`
		DB             int           `yaml:"db"`
		IdempotencyTTL time.Duration `yaml:"idempotency_ttl"`
	} `yaml:"redis"`
	Kafka struct {
		Brokers          []string `yaml:"brokers"`
		ClientID         string   `yaml:"client_id"`
		OrderLinkedTopic string   `yaml:"order_linked_topic"`
		SyncFailedTopic  string   `yaml:"sync_failed_topic"`
	} `yaml:"kafka"`
}

func Load(path string) (Config, error) {
	if path == "" {
		path = "config/local.yaml"
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return Config{}, err
	}
	if cfg.App.Name == "" || cfg.Postgres.DSN == "" || len(cfg.Kafka.Brokers) == 0 {
		return Config{}, errors.New("config is incomplete")
	}
	return cfg, nil
}
