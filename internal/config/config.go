package config

import (
	"log"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	Port     string `env:"TODO_PORT"     env-default:"7540"`
	DBPath   string `env:"TODO_DBPATH"   env-default:"scheduler.db"`
	Password string `env:"TODO_PASSWORD"`
}

func MustLoad() *Config {
	cfg := &Config{}

	if _, err := os.Stat(".env"); err == nil {
		if err := cleanenv.ReadConfig(".env", cfg); err != nil {
			log.Fatalf("error loading .env file: %v", err)
		}
	}

	if err := cleanenv.ReadEnv(cfg); err != nil {
		log.Fatalf("error reading environment variables: %v", err)
	}

	return cfg
}
