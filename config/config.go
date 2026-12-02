package config

import (
	"cmp"
	"os"
	"path/filepath"
)

type Config struct {
	Addr    string
	DataDir string
	Dev     bool
}

func Load() Config {
	return Config{
		Addr:    cmp.Or(os.Getenv("VG_ADDR"), "localhost:8080"),
		DataDir: cmp.Or(os.Getenv("VG_DATA"), "data"),
		Dev:     os.Getenv("VG_DEV") == "1",
	}
}

func (c Config) PhotoDir() string {
	return filepath.Join(c.DataDir, "photos")
}
