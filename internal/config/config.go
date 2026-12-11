package config

import (
	"os"
	"encoding/json"
	"path/filepath"
)

const configFileName = ".gatorconfig.json"

type Config struct {
	DbUrl						string	`json:"db_url"`
	CurrentUserName	string	`json:"current_user_name"`
}

func Read() (Config, error) {
	config := Config{}
	cfg_path, err := getConfigFilePath()
	if err != nil {
		return config, err
	}
	
	data, err := os.ReadFile(cfg_path)
	if err != nil {
		return config, err
	}

	if err := json.Unmarshal(data, &config); err != nil {
		return config, err
	}
	
	return config, nil
}

func (c *Config) SetUser(username string) error {
	c.CurrentUserName = username
	return write(*c)
}

func (c *Config) GetName() string {
	return c.CurrentUserName
}

func getConfigFilePath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, configFileName), nil
}

func write(cfg Config) error {
	bytes, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	cfg_path, err := getConfigFilePath()
	if err != nil {
		return err
	}
	
	return os.WriteFile(cfg_path, bytes, 0644)
}

