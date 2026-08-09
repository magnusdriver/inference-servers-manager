package config

import "flag"

type ServerConfig struct {
	Port     int
	ModelDir string
	LlamaBin string
}

func ParseServer() *ServerConfig {
	cfg := &ServerConfig{}
	flag.IntVar(&cfg.Port, "port", 8080, "HTTP listen port")
	flag.StringVar(&cfg.ModelDir, "models-dir", "/opt/models", "directory containing .gguf models")
	flag.StringVar(&cfg.LlamaBin, "llama-bin", "/usr/local/bin/llama-server", "path to llama-server binary")
	flag.Parse()
	return cfg
}

type ClientConfig struct {
	ServerURL string
}

func ParseClient() *ClientConfig {
	cfg := &ClientConfig{}
	flag.StringVar(&cfg.ServerURL, "server", "http://localhost:8080", "server URL")
	flag.Parse()
	return cfg
}
