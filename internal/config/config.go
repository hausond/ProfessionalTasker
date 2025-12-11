package config

import (
	"fmt"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	Env      string            `env:"ENV" env-default:"local"`
	Database `yaml:"database"` // struct of config
}

type Database struct {
	User     string `yaml:"user" env-default:"postgres"`
	Password string `yaml:"password" env-default:"postgres"`
	Host     string `yaml:"host" env-default:"localhost"` // struct which define what can be in config and assigns default values
	Port     string `yaml:"port" env-default:"5432"`
	Dbname   string `yaml:"db_name" env-required:"true"`
}

func (d Database) Dsn() string {
	return fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s", d.Host, d.User, d.Password, d.Dbname, d.Port) // create stroke with all data for connection
}

func MustLoad() *Config { // function which load a configuration or falling with panic
	configPath := "./config/config.yaml" // path of config

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		panic(err) // check exists path or not
	}
	var cfg Config

	if err := cleanenv.ReadConfig(configPath, &cfg); err != nil {
		panic(err) // parsing config.yaml with mapping to variable cfg
	}
	return &cfg
}
