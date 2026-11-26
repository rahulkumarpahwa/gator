package config

import (
	"encoding/json"
	"log"
	"os"
)

const configFileName = ".gatorconfig.json"

type Config struct {
	DBUrl           string `json:"db_url"`
	CurrentUserName string `json:"current_user_name,omitempty"`
}

var filePath = ""

func Read(path string) *Config {
	var config Config

	filePath = path

	b, err := os.ReadFile(path + configFileName)
	if err != nil {
		log.Printf("error reading config file : %v\n", err)
		return nil
	}

	err = json.Unmarshal(b, &config)
	if err != nil {
		log.Printf("error unmarshalling config file : %v\n", err)
		return nil
	}

	log.Println("config has been read.")

	return &config
}

func (cfg *Config) SetUser(currentUserName string) error {
	cfg.CurrentUserName = currentUserName

	b, err := json.Marshal(cfg)

	if err != nil {
		return err
	}

	err = os.WriteFile(filePath+configFileName, b, 0644)
	if err != nil {
		return err
	}
	
	return nil
}
