package config

import (
	"os"
	"strconv"
	"strings"
)

type Config struct {
	NodeID      string
	Port        string
	Peers       []string
	ClockOffset int64
}

func LoadConfig() Config {
	id := os.Getenv("NODE_ID")
	if id == "" {
		id = "node1"
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	peersEnv := os.Getenv("PEERS")
	var peers []string
	if peersEnv != "" {
		peers = strings.Split(peersEnv, ",")
	}
	offset, _ := strconv.ParseInt(os.Getenv("CLOCK_OFFSET"), 10, 64)

	return Config{
		NodeID:      id,
		Port:        port,
		Peers:       peers,
		ClockOffset: offset,
	}
}