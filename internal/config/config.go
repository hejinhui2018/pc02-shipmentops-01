package config

import (
	"flag"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	DataPath        string
	Listen          string
	Seed            bool
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	ShutdownGrace   time.Duration
	FrontendDist    string
	MaxImportEvents int
}

func FromFlags() Config {
	c := Defaults()
	flag.StringVar(&c.DataPath, "data", "data/shipmentops.json", "persistent store path")
	flag.StringVar(&c.Listen, "listen", ":8090", "HTTP listen address")
	flag.BoolVar(&c.Seed, "seed", false, "seed demo shipments")
	flag.StringVar(&c.FrontendDist, "frontend", "frontend/dist", "frontend dist directory")
	flag.IntVar(&c.MaxImportEvents, "max-import-events", c.MaxImportEvents, "maximum events accepted in one import")
	flag.Parse()
	c.ApplyEnv()
	return c
}

func Defaults() Config {
	return Config{
		DataPath:        "data/shipmentops.json",
		Listen:          ":8090",
		ReadTimeout:     5 * time.Second,
		WriteTimeout:    10 * time.Second,
		ShutdownGrace:   3 * time.Second,
		FrontendDist:    "frontend/dist",
		MaxImportEvents: 5000,
	}
}

func (c *Config) ApplyEnv() {
	if path := os.Getenv("SHIPMENTOPS_DATA"); path != "" {
		c.DataPath = path
	}
	if listen := os.Getenv("SHIPMENTOPS_LISTEN"); listen != "" {
		c.Listen = listen
	}
	if dist := os.Getenv("SHIPMENTOPS_FRONTEND_DIST"); dist != "" {
		c.FrontendDist = dist
	}
	if seed := os.Getenv("SHIPMENTOPS_SEED"); seed != "" {
		c.Seed = parseBool(seed)
	}
	if raw := os.Getenv("SHIPMENTOPS_MAX_IMPORT_EVENTS"); raw != "" {
		if value, err := strconv.Atoi(raw); err == nil && value > 0 {
			c.MaxImportEvents = value
		}
	}
}

func parseBool(raw string) bool {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "1", "true", "yes", "y", "on":
		return true
	default:
		return false
	}
}
