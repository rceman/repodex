package app

import (
	"github.com/memkit/repodex/internal/config"
	"github.com/memkit/repodex/internal/lang/svelte"
)

func configureSvelteFromConfig(cfg config.Config) {
	svelte.Configure(svelte.Options{
		TagAttrFilter:       cfg.MapSvelteTagAttrFilter,
		ComponentAttrFilter: cfg.MapSvelteComponentAttrFilter,
		ComponentExprPolicy: cfg.MapSvelteComponentExprPolicy,
		EventValueSeparator: cfg.MapSvelteEventValueSeparator,
		ShowEventValue:      cfg.MapSvelteHTMLShowEventValue,
		HandlerQualifier:    cfg.MapHandlerQualifier,
		ShowGroups:          cfg.MapSvelteShowGroups,
		RegexFallback:       cfg.MapSvelteRegexFallback,
	})
}
