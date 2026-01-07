package app

import (
	"os"

	"github.com/memkit/repodex/internal/config"
	"github.com/memkit/repodex/internal/store"
)

func loadRuntimeConfig(root string) (config.Config, error) {
	userCfg, _, err := config.LoadUserConfig(store.ConfigPath(root))
	if err != nil {
		if os.IsNotExist(err) {
			return config.DefaultRuntimeConfig(), nil
		}
		return config.Config{}, err
	}
	cfg, _, err := config.ApplyOverrides(config.DefaultRuntimeConfig(), userCfg)
	if err != nil {
		return config.Config{}, err
	}
	return cfg, nil
}
