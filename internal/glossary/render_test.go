package glossary

import (
	"reflect"
	"testing"
)

func TestSplitIdentifier(t *testing.T) {
	cases := []struct {
		input string
		want  []string
	}{
		{"get_current_user", []string{"get", "current", "user"}},
		{"byId", []string{"by", "id"}},
		{"ÉclairID", []string{"éclair", "id"}},
		{"user-profile", []string{"user-profile"}},
	}
	for _, test := range cases {
		t.Run(test.input, func(t *testing.T) {
			if got := splitIdentifier(test.input); !reflect.DeepEqual(got, test.want) {
				t.Fatalf("splitIdentifier(%q) = %#v; want %#v", test.input, got, test.want)
			}
		})
	}
}

func TestRenderWords(t *testing.T) {
	words := []string{"get", "current", "user"}
	cases := []struct {
		context string
		surface string
		want    string
	}{
		{"ts", "function", "getCurrentUser"},
		{"api", "route", "get-current-user"},
		{"sql", "column", "get_current_user"},
	}
	for _, test := range cases {
		t.Run(test.context+":"+test.surface, func(t *testing.T) {
			target, ok := LookupTarget(test.context, test.surface)
			if !ok {
				t.Fatalf("LookupTarget(%q, %q) not found", test.context, test.surface)
			}
			if got := renderWords(words, target); got != test.want {
				t.Fatalf("renderWords = %q; want %q", got, test.want)
			}
		})
	}
	if _, ok := LookupTarget("TS", "function"); ok {
		t.Fatal("LookupTarget accepted a case-mismatched context")
	}
}
