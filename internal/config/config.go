package config

import (
	"fmt"
	"os"
	"strings"
	"time"
)

type Config struct {
	Address  string
	DataPath string
	Tick     time.Duration
	Lease    time.Duration
}

func Load() (Config, error) {
	r := Config{Address: env("VENTPULSE_ADDR", ":8082"), DataPath: env("VENTPULSE_DATA", "./data/ventpulse.json")}
	var err error
	r.Tick, err = time.ParseDuration(env("VENTPULSE_TICK", "1s"))
	if err != nil {
		return r, fmt.Errorf("VENTPULSE_TICK：%w", err)
	}
	r.Lease, err = time.ParseDuration(env("VENTPULSE_LEASE", "15s"))
	if err != nil {
		return r, fmt.Errorf("VENTPULSE_LEASE：%w", err)
	}
	if r.Tick < 200*time.Millisecond || r.Lease < 2*r.Tick {
		return r, fmt.Errorf("扫描和租约参数不安全")
	}
	return r, nil
}
func env(k, d string) string {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		return v
	}
	return d
}
