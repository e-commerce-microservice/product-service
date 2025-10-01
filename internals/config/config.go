package config

import (
	"time"
)

type (
	Mongo struct {
		Uri      string
		Database string
		Timeout  time.Duration
	}
	Jwt struct {
		SigningKey []byte `mapstructure:"signing-key"`
		Auth       Auth
	}
	Auth struct {
		Expiry time.Duration
	}
	Config struct {
		Mongo Mongo
		Port  string
	}
)

func NewConfig() (Config, error) {
	return Config{Mongo: Mongo{
		Uri:      "mongodb://michael:secret@localhost:27017",
		Database: "products",
		Timeout:  10 * time.Second,
	}, Port: ":8081"}, nil
}
