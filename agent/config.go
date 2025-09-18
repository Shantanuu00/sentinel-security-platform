package main

import (
	"log"

	"gopkg.in/yaml.v3"
	"os"
)

type AgentConfig struct {
	ServerURL string `yaml:"server_url"`
	BatchSize int    `yaml:"batch_size"`
	SecretKey string `yaml:"secret_key"`
	AgentID   string `yaml:"agent_id"`
}

var Config AgentConfig

func LoadConfig(path string) {
	f, err := os.ReadFile(path)
	if err != nil {
		log.Fatalf("cannot read config file: %v", err)
	}
	if err := yaml.Unmarshal(f, &Config); err != nil {
		log.Fatalf("cannot parse config file: %v", err)
	}
	log.Printf("[Agent] Loaded config from %s", path)
}
