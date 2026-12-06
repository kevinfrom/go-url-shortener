package config

import (
	"errors"
	"os"
	"strconv"
)

type Config struct {
	debug bool
	port  int64
}

var config *Config

func GetConfig() (*Config, error) {
	if config == nil {
		debug, err := strconv.ParseBool(os.Getenv("DEBUG"))
		if err != nil {
			debug = false
		}
		port, _ := strconv.ParseInt(os.Getenv("PORT"), 10, 64)
		if port <= 0 {
			return &Config{}, errors.New("invalid port")
		}
		config = &Config{debug: debug, port: port}
	}
	return config, nil
}

func (c *Config) Debug() bool {
	return c.debug
}

func (c *Config) Port() int64 {
	return c.port
}
