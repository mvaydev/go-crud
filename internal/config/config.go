package config

import (
	"log"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	Host     string `env:"HOST" env-default:"localhost"`
	DBString string `env:"DB_STRING" env-required:"true"`
	DBDriver string `env:"DB_DRIVER" env-default:"sqlite"`
}

func NewConfig() *Config {
	var cfg Config

	err := cleanenv.ReadEnv(&cfg)

	if err != nil {
		log.Fatalln(err)
	}

	return &cfg
}
