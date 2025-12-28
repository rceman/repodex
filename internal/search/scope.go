package search

type funcScope struct {
	start uint32
	end   uint32
	name  string
	kind  string
}

type FileScope struct {
	Functions []funcScope
}

type scopeProcessor interface {
	SupportsPath(path string) bool
	EnrichFile(root string, path string) (FileScope, error)
}

var scopeProcessors = []scopeProcessor{
	goScopeProcessor{},
}

func selectScopeProcessor(path string) scopeProcessor {
	for _, proc := range scopeProcessors {
		if proc.SupportsPath(path) {
			return proc
		}
	}
	return nil
}

func enrichScopes(root string, results []Result) {
	if len(results) == 0 {
		return
	}
	cache := make(map[string]FileScope)
	for i := range results {
		r := &results[i]
		proc := selectScopeProcessor(r.Path)
		if proc == nil {
			continue
		}
		scopes, ok := cache[r.Path]
		if !ok {
			var err error
			scopes, err = proc.EnrichFile(root, r.Path)
			if err != nil {
				cache[r.Path] = FileScope{}
				continue
			}
			cache[r.Path] = scopes
		}
		if len(scopes.Functions) == 0 {
			continue
		}
		line := r.MatchLine
		if line == 0 {
			line = r.StartLine
		}
		if line == 0 {
			continue
		}
		var best funcScope
		found := false
		for _, scope := range scopes.Functions {
			if line < scope.start || line > scope.end {
				continue
			}
			if !found || (scope.end-scope.start) < (best.end-best.start) {
				best = scope
				found = true
			}
		}
		if !found {
			continue
		}
		r.ScopeStartLine = best.start
		r.ScopeEndLine = best.end
		r.ScopeKind = best.kind
		r.ScopeName = best.name
	}
}
