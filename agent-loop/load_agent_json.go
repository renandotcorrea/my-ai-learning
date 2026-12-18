package main

import (
	"encoding/json"
	"os"
)

type AgentConfig struct {
	Instructions string   `json:"instructions"`
	Tools        []string `json:"tools"`
}

func LoadAgentConfig(filePath string) (*AgentConfig, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}
	var config AgentConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, err
	}
	return &config, nil
}
