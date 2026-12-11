package teamfilter

import (
	"strings"
	"testing"
)

func TestIncludes(t *testing.T) {
	for _, tc := range []struct {
		name, include, exclude string
		selected, rejected     []string
	}{
		{"default", "", "", []string{"core-api", "other"}, nil},
		{"multiple includes", "core-*;horse-*", "", []string{"core-api", "horse-api"}, []string{"other", "Core-api", "my-core-api"}},
		{"reinclude", "team-*;!*-test;team-smoke-test", "", []string{"team-a", "team-smoke-test"}, []string{"team-api-test", "other-test"}},
		{"later exclusion", "team-*;team-smoke-test;!*-test", "", []string{"team-a"}, []string{"team-smoke-test"}},
		{"exclude any", "", "*-test;core-*", []string{"horse-api"}, []string{"horse-test", "core-api", "core-test"}},
		{"whole slug", "team-[a-c]?", "", []string{"team-b1"}, []string{"team-d1", "team-b", "team-b12"}},
		{"no matches", "unrelated-*", "", nil, []string{"core-api", "horse-api"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			filter, err := Parse(tc.include, tc.exclude)
			if err != nil {
				t.Fatal(err)
			}
			for _, slug := range tc.selected {
				if !filter.Includes(slug) {
					t.Errorf("expected %q to be included", slug)
				}
			}
			for _, slug := range tc.rejected {
				if filter.Includes(slug) {
					t.Errorf("expected %q to be excluded", slug)
				}
			}
		})
	}
}

func TestParseInvalidRules(t *testing.T) {
	for _, tc := range []struct {
		include, exclude, message string
	}{
		{"core-*", "horse-*", "mutually exclusive"},
		{"!horse-*;!core-*", "", "positive glob"},
		{"", "!horse-*", "plain glob"},
		{"core-*;![", "", "invalid glob"},
		{"", "[", "invalid glob"},
		{"core-*;", "", "empty glob"},
		{"core-*;!", "", "empty glob"},
		{"", ";horse-*", "empty glob"},
		{"core-*,horse-*", "", "comma"},
		{"", "test;core-*,horse-*", "TEAM_EXCLUDE rule 2"},
		{"*;! team-test", "", "whitespace"},
		{"team-*; other", "", "whitespace"},
		{" team-*", "", "whitespace"},
		{"", "team-* ", "whitespace"},
		{"team\tname", "", "whitespace"},
		{"", "team-*\n", "whitespace"},
		{"team\u00a0name", "", "whitespace"},
	} {
		t.Run(tc.include+"/"+tc.exclude, func(t *testing.T) {
			if _, err := Parse(tc.include, tc.exclude); err == nil || !strings.Contains(err.Error(), tc.message) {
				t.Fatalf("expected error containing %q, got %v", tc.message, err)
			}
		})
	}
}
