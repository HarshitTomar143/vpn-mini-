package main

import "flag"

type Mode string

const (
	ModeClient Mode = "client"
	ModeServer Mode = "server"
)

type Config struct {
	Mode Mode
}

func parseConfig() *Config {
	mode := flag.String("mode", "client", "client or server")
	flag.Parse()

	return &Config{
		Mode: Mode(*mode),
	}
}
