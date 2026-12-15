package main

import (
	"os"

	"github.com/pelletier/go-toml/v2"
)

type Settings struct {
	Domains []string
	Codes   []string
}

func getConfig(path string) (Settings, error) {
	var config Settings
	bytes, err := os.ReadFile(path)

	if err != nil {
		return Settings{}, err
	}

	err = toml.Unmarshal(bytes, &config)

	if err != nil {
		return Settings{}, err
	}

	return config, nil

}
