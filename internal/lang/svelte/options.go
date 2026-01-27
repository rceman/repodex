package svelte

import (
	"strings"
	"sync"
)

type Options struct {
	TagAttrFilter       []string
	ComponentAttrFilter []string
	ComponentExprPolicy string
	EventValueSeparator string
	ShowEventValue      bool
	HandlerQualifier    string
	ShowGroups          bool
	RegexFallback       bool
}

type attrFilter struct {
	allow    map[string]struct{}
	allowOn  bool
	allowAll bool
}

type svelteOptions struct {
	tagFilter           attrFilter
	componentFilter     attrFilter
	exprPolicy          string
	eventValueSeparator string
	showEventValue      bool
	handlerQualifier    string
	showGroups          bool
	regexFallback       bool
}

var (
	defaultTagAttrFilter       = []string{"id", "class", "on:*"}
	defaultComponentExprPolicy = "literal_only"
	defaultEventValueSeparator = "."
	defaultShowEventValue      = true
	defaultHandlerQualifier    = "full"
	optionsMu                  sync.RWMutex
	activeOptions              = svelteOptions{
		tagFilter:           buildTagFilter(defaultTagAttrFilter),
		componentFilter:     buildComponentFilter(nil),
		exprPolicy:          defaultComponentExprPolicy,
		eventValueSeparator: defaultEventValueSeparator,
		showEventValue:      defaultShowEventValue,
		handlerQualifier:    defaultHandlerQualifier,
		showGroups:          true,
		regexFallback:       false,
	}
)

func Configure(opts Options) {
	optionsMu.Lock()
	defer optionsMu.Unlock()

	tagList := opts.TagAttrFilter
	if tagList == nil {
		tagList = defaultTagAttrFilter
	}
	exprPolicy := strings.TrimSpace(opts.ComponentExprPolicy)
	if exprPolicy == "" {
		exprPolicy = defaultComponentExprPolicy
	}
	separator := strings.TrimSpace(opts.EventValueSeparator)
	if separator == "" {
		separator = defaultEventValueSeparator
	}
	qualifier := strings.TrimSpace(opts.HandlerQualifier)
	if qualifier == "" {
		qualifier = defaultHandlerQualifier
	}
	activeOptions = svelteOptions{
		tagFilter:           buildTagFilter(tagList),
		componentFilter:     buildComponentFilter(opts.ComponentAttrFilter),
		exprPolicy:          exprPolicy,
		eventValueSeparator: separator,
		showEventValue:      opts.ShowEventValue,
		handlerQualifier:    qualifier,
		showGroups:          opts.ShowGroups,
		regexFallback:       opts.RegexFallback,
	}
}

func getOptions() svelteOptions {
	optionsMu.RLock()
	defer optionsMu.RUnlock()
	return activeOptions
}

func buildTagFilter(items []string) attrFilter {
	filter := attrFilter{allow: make(map[string]struct{}, len(items))}
	for _, raw := range items {
		item := strings.ToLower(strings.TrimSpace(raw))
		if item == "" {
			continue
		}
		if item == "on:*" {
			filter.allowOn = true
			continue
		}
		filter.allow[item] = struct{}{}
	}
	return filter
}

func buildComponentFilter(items []string) attrFilter {
	if len(items) == 0 {
		return attrFilter{allowAll: true, allowOn: true}
	}
	filter := attrFilter{allow: make(map[string]struct{}, len(items))}
	for _, raw := range items {
		item := strings.ToLower(strings.TrimSpace(raw))
		if item == "" {
			continue
		}
		if item == "on:*" {
			filter.allowOn = true
			continue
		}
		filter.allow[item] = struct{}{}
	}
	return filter
}

func attrAllowed(name string, filter attrFilter) bool {
	if filter.allowAll {
		return true
	}
	if isEventAttrName(name) {
		return filter.allowOn
	}
	_, ok := filter.allow[strings.ToLower(name)]
	return ok
}

func isEventAttrName(name string) bool {
	name = strings.ToLower(strings.TrimSpace(name))
	if strings.HasPrefix(name, "on:") {
		return len(name) > len("on:")
	}
	if strings.HasPrefix(name, "on") {
		return len(name) > len("on")
	}
	return false
}
