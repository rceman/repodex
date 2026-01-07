package app

import (
	"os"

	"github.com/memkit/repodex/internal/config"
	"github.com/memkit/repodex/internal/profile"
	"github.com/memkit/repodex/internal/store"
)

func loadPreviewAllow(root string) (profile.PreviewAllow, error) {
	userCfg, _, err := config.LoadUserConfig(store.ConfigPath(root))
	if err != nil {
		if os.IsNotExist(err) {
			return profile.ResolvePreviewAllow(root, nil)
		}
		return profile.PreviewAllow{}, err
	}
	cfg, _, err := config.ApplyOverrides(config.DefaultRuntimeConfig(), userCfg)
	if err != nil {
		return profile.PreviewAllow{}, err
	}
	return profile.ResolvePreviewAllow(root, cfg.Scan.PreviewAllow)
}
