package main

import (
	"github.com/pelletier/go-toml/v2"
	"os"
)

type Config struct {
	Settings Settings
}

type Settings struct {
	Domains []string
}

func getConfig(path string) (Settings, error) {
	var config Config
	bytes, err := os.ReadFile(path)
	
	if (err != nil) {
		return Settings{}, err
	}

	err = toml.Unmarshal(bytes, &config)

	if (err != nil) {
		return Settings{}, err
	}

	return config.Settings, nil
	
}
