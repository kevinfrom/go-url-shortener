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

func GetConfig() (Config, error) {
	debug, err := strconv.ParseBool(os.Getenv("DEBUG"))
	if err != nil {
		debug = false
	}
	port, _ := strconv.ParseInt(os.Getenv("PORT"), 10, 64)
	if port <= 0 {
		return Config{}, errors.New("invalid port")
	}
	return Config{debug: debug, port: port}, nil
}

func (c Config) Debug() bool {
	return c.debug
}

func (c Config) Port() int64 {
	return c.port
}
