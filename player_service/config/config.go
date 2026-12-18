package config

import (
	"bytes"
	"fmt"
	"gopkg.in/yaml.v3"
	"os"
)

type Config struct {
	HttpAddr    string `yaml:"http_addr"`
	DatabaseUrl string `yaml:"database_url"`
	RpcAddr     string `yaml:"rpc_addr"`
	RedisAddr   string `yaml:"redis_addr"`
	KafkaAddr   string `yaml:"kafka_addr"`
}

func LoadConfig(path string) (Config, error) {
	var cfg Config
	if path == "" {
		path = "config.yaml"
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return cfg, err
	}
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	if err = decoder.Decode(&cfg); err != nil {
		return cfg, err
	}
	for key, dest := range map[string]*string{
		"HTTP_ADDR":    &cfg.HttpAddr,
		"DATABASE_URL": &cfg.DatabaseUrl,
		"RPC_ADDR":     &cfg.RpcAddr,
		"REDIS_ADDR":   &cfg.RedisAddr,
		"KAFKA_ADDR":   &cfg.KafkaAddr,
	} {
		if v := os.Getenv(key); v != "" {
			*dest = v
		}
		if *dest == "" {
			return cfg, fmt.Errorf("missing %s", key)
		}
	}
	return cfg, nil
}
