package glossary

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestViewCounts(t *testing.T) {
	cases := []struct {
		project string
		want    Counts
	}{
		{"toolbox", Counts{Atoms: 3, Compounds: 1, Expressions: 3, Concepts: 4, Deprecated: 1}},
		{"other", Counts{Atoms: 2, Expressions: 2, Concepts: 3, Deprecated: 1}},
		{"unlisted", Counts{Atoms: 2, Expressions: 2, Concepts: 3, Deprecated: 1}},
	}
	for _, test := range cases {
		t.Run(test.project, func(t *testing.T) {
			view, err := OpenView(scopedFixture, test.project)
			if err != nil {
				t.Fatal(err)
			}
			if got := view.Counts(); got != test.want {
				t.Fatalf("Counts() = %+v; want %+v", got, test.want)
			}
		})
	}
}

func TestViewSearch(t *testing.T) {
	view, err := OpenView(scopedFixture, "toolbox")
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name           string
		query          string
		deprecatedOnly bool
		want           []Match
	}{
		{
			name:  "ordered visible records, one hit per entry",
			query: "  USER  ",
			want: []Match{
				{Kind: "atom", ID: "user"},
				{Kind: "compound", ID: "current_user"},
				{Kind: "expression", ID: "current_user"},
				{Kind: "expression", ID: "user"},
				{Kind: "concept", ID: "current_user"},
				{Kind: "concept", ID: "job_runner"},
				{Kind: "concept", ID: "legacy_user"},
			},
		},
		{
			name:  "ID can be searched with spaces",
			query: "current user",
			want: []Match{
				{Kind: "compound", ID: "current_user"},
				{Kind: "expression", ID: "current_user"},
				{Kind: "concept", ID: "current_user"},
				{Kind: "concept", ID: "job_runner"},
			},
		},
		{
			name:  "alias and authored meaning",
			query: " AUTHENTICATED   USER ",
			want:  []Match{{Kind: "concept", ID: "current_user"}},
		},
		{
			name:  "meaning",
			query: "service",
			want: []Match{
				{Kind: "atom", ID: "member"},
				{Kind: "atom", ID: "user"},
			},
		},
		{
			name:           "deprecated filter precedes matching",
			query:          "user",
			deprecatedOnly: true,
			want:           []Match{{Kind: "concept", ID: "legacy_user"}},
		},
		{
			name:  "no matches",
			query: "missing-term",
			want:  nil,
		},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			got := view.Search(test.query, test.deprecatedOnly)
			if !reflect.DeepEqual(got, test.want) {
				t.Fatalf("Search(%q, %t) = %#v; want %#v", test.query, test.deprecatedOnly, got, test.want)
			}
		})
	}
}

func TestViewSearchExcludesHiddenEntries(t *testing.T) {
	view, err := OpenView(scopedFixture, "other")
	if err != nil {
		t.Fatal(err)
	}
	for _, match := range view.Search("current_user", false) {
		if match.Kind == "compound" || match.Kind == "expression" {
			t.Errorf("Search returned an entry with a restricted component: %+v", match)
		}
	}
}

func TestViewSearchOrderIgnoresYAMLMapOrder(t *testing.T) {
	documents := []string{
		"atoms:\n  user_b: {kind: noun, meaning: User B}\n  user_a: {kind: noun, meaning: User A}\n" +
			"concepts:\n  user_z: {meaning: User Z}\n  user_x: {meaning: User X}\n",
		"concepts:\n  user_x: {meaning: User X}\n  user_z: {meaning: User Z}\n" +
			"atoms:\n  user_a: {kind: noun, meaning: User A}\n  user_b: {kind: noun, meaning: User B}\n",
	}
	var want []Match
	for i, document := range documents {
		path := filepath.Join(t.TempDir(), "glossary.yaml")
		if err := os.WriteFile(path, []byte(document), 0600); err != nil {
			t.Fatal(err)
		}
		view, err := OpenView(path, "project")
		if err != nil {
			t.Fatal(err)
		}
		got := view.Search("user", false)
		if i == 0 {
			want = got
			continue
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("Search results depend on YAML map order: got %#v; want %#v", got, want)
		}
	}
}
