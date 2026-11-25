package config

import (
	"encoding/json"
	"fmt"
	"os"
)

const configFileName = ".gatorconfig.json"

type Config struct {
	DBUrl           string `json:"db_url"`
	CurrentUserName string `json:"current_user_name,omitempty"`
}

func Read(path string) *Config {
	var config Config

	b, err := os.ReadFile(path + configFileName)
	if err != nil {
		fmt.Printf("error reading config file : %v", err)
		return nil
	}

	err = json.Unmarshal(b, &config)
	if err != nil {
		fmt.Printf("error unmarshalling config file : %v", err)
		return nil
	}

	return &config
}

func (cfg *Config) SetUser(currentUserName string, path string) {
	cfg.CurrentUserName = currentUserName

	b, err := json.Marshal(cfg)

	if err != nil {
		fmt.Printf("error marshalling config file in setUser : %v", err)
		return
	}

	err = os.WriteFile(path+configFileName, b, 0644)
	if err != nil {
		fmt.Printf("error writing config file : %v", err)
		return
	}
}
