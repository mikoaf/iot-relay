package config

import (
	"os"

	"gopkg.in/yaml.v2"
)

type Config struct {
	BaseUrl   string `yaml:"base_url"`
	Timeout   int    `yaml:"timeout"`
	RenewRate int    `yaml:"renew_rate"`
	Pinout    Pinout `yaml:"pinout"`
}

type Pinout struct {
	Relay1 int `yaml:"relay1"`
	Relay2 int `yaml:"relay2"`
	Relay3 int `yaml:"relay3"`
	Relay4 int `yaml:"relay4"`
}

func NewConfig(path string) (*Config, error) {
	file, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	config := &Config{}
	err = yaml.Unmarshal(file, config)
	if err != nil {
		return nil, err
	}

	if config.Timeout == 0 {
		config.Timeout = 15
	}

	if config.RenewRate == 0 {
		config.RenewRate = 21600
	}

	return config, nil
}
