package config

import "github.com/caarlos0/env/v11"

func Load() (cfg Config, err error) {
	cfg, err = env.ParseAs[Config]()
	return
}
