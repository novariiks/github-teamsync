// Package teamfilter selects which team slugs to reconcile or delete.
package teamfilter

import (
	"fmt"
	"path"
	"slices"
	"strings"
	"unicode"
)

type mode int

const (
	excludeMode mode = iota
	includeMode
)

// Filter applies ordered glob rules to whole team slugs. The zero value includes every team.
type Filter struct {
	mode  mode
	rules []rule
}

type rule struct {
	pattern string
	include bool
}

// Parse accepts either an ordered include list or a plain exclude list.
func Parse(include, exclude string) (Filter, error) {
	switch {
	case include != "" && exclude != "":
		return Filter{}, fmt.Errorf("TEAM_INCLUDE and TEAM_EXCLUDE are mutually exclusive")
	case include != "":
		return parseRules(includeMode, "TEAM_INCLUDE", include)
	case exclude != "":
		return parseRules(excludeMode, "TEAM_EXCLUDE", exclude)
	default:
		return Filter{}, nil
	}
}

func parseRules(filterMode mode, setting, value string) (Filter, error) {
	filter := Filter{mode: filterMode}
	var hasPositiveRule bool
	for index, raw := range strings.Split(value, ";") {
		if strings.ContainsRune(raw, ',') || strings.IndexFunc(raw, unicode.IsSpace) >= 0 {
			return Filter{}, fmt.Errorf("%s rule %d contains a comma or whitespace; separate globs with semicolons", setting, index+1)
		}
		pattern, negated := strings.CutPrefix(raw, "!")
		if filterMode == excludeMode && negated {
			return Filter{}, fmt.Errorf("TEAM_EXCLUDE rule %d must be a plain glob without a ! prefix", index+1)
		}
		if pattern == "" {
			return Filter{}, fmt.Errorf("%s: empty glob in rule %d", setting, index+1)
		}
		if _, err := path.Match(pattern, ""); err != nil {
			return Filter{}, fmt.Errorf("%s: invalid glob in rule %d: %w", setting, index+1, err)
		}
		hasPositiveRule = hasPositiveRule || !negated
		filter.rules = append(filter.rules, rule{pattern: pattern, include: filterMode == includeMode && !negated})
	}
	if filterMode == includeMode && !hasPositiveRule {
		return Filter{}, fmt.Errorf("TEAM_INCLUDE requires at least one positive glob; use TEAM_EXCLUDE for exclusions only")
	}
	return filter, nil
}

// Includes uses the last matching rule. Unmatched slugs are included in exclude mode.
func (f Filter) Includes(slug string) bool {
	for _, rule := range slices.Backward(f.rules) {
		matches, _ := path.Match(rule.pattern, slug) // Patterns are validated during decoding.
		if matches {
			return rule.include
		}
	}
	return f.mode == excludeMode
}
