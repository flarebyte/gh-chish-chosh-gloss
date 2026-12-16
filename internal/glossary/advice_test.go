package glossary

import (
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"
)

const namingFixture = "../../e2e/fixtures/naming-glossary.yaml"

func TestAdviseExactAndConceptFallback(t *testing.T) {
	target, _ := LookupTarget("ts", "function")
	view, err := OpenView(namingFixture, "toolbox")
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		phrase       string
		preferred    string
		alternatives []string
	}{
		{" GET   USER ", "getUser", []string{"fetchUser"}},
		{"authenticated user", "getCurrentUser", []string{"fetchCurrentUser"}},
		{"get user", "getUser", []string{"fetchUser"}},
		{"get by id user", "", nil},
		{"get user by id", "getUserById", []string{}},
	}
	for _, test := range cases {
		t.Run(test.phrase, func(t *testing.T) {
			advice, err := view.Advise(test.phrase, []Target{target})
			if test.preferred == "" {
				if err == nil {
					t.Fatalf("Advise(%q) = %+v; want an error", test.phrase, advice)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if advice.Preferred != test.preferred || !equalStrings(advice.Alternatives, test.alternatives) {
				t.Fatalf("Advise(%q) = %+v; want preferred %q alternatives %#v", test.phrase, advice, test.preferred, test.alternatives)
			}
			if advice.Alternatives == nil || advice.Notes == nil {
				t.Fatalf("Advice arrays must be non-nil: %+v", advice)
			}
		})
	}
}

func TestAdvisePreservesTargetAndVisibilityRules(t *testing.T) {
	function, _ := LookupTarget("ts", "function")
	route, _ := LookupTarget("api", "route")
	view, err := OpenView(namingFixture, "toolbox")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := view.Advise("get user", []Target{route}); err == nil || !strings.Contains(err.Error(), route.ID) {
		t.Fatalf("ineligible exact expression error = %v; want target %s", err, route.ID)
	}
	if _, err := view.Advise("rename user", []Target{function}); !errors.Is(err, errAdviceAmbiguous) {
		t.Fatalf("duplicate exact expressions error = %v; want ambiguity", err)
	}
	if _, err := view.Advise("runner", []Target{function}); !strings.Contains(err.Error(), "exact concept ID") || strings.Contains(err.Error(), "narrow the topic") {
		t.Fatalf("advice ambiguity diagnostic = %v; want advice-specific guidance", err)
	}
	if _, err := view.Advise("user get", []Target{function}); err == nil {
		t.Fatal("reordered input unexpectedly received advice")
	}
	if _, err := view.Advise("unlisted phrase", []Target{function}); err == nil {
		t.Fatal("uncurated phrase unexpectedly received advice")
	}

	other, err := OpenView(namingFixture, "other")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := other.Advise("get secret", []Target{function}); err != nil {
		t.Fatal(err)
	}
	if _, err := view.Advise("get secret", []Target{function}); err == nil || strings.Contains(err.Error(), "private_user") {
		t.Fatalf("restricted expression result/error leaks details: %v", err)
	}
}

func TestAdvisePreservesExactCaseSensitiveConceptIDsBeforeAliases(t *testing.T) {
	function, _ := LookupTarget("ts", "function")
	view, err := OpenView(namingFixture, "toolbox")
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		phrase string
		want   string
	}{
		{"CamelCase", "createAccount"},
		{"camelcase", "getUser"},
	}
	for _, test := range cases {
		advice, err := view.Advise(test.phrase, []Target{function})
		if err != nil || advice.Preferred != test.want {
			t.Errorf("Advise(%q) = %+v, %v; want %q", test.phrase, advice, err, test.want)
		}
	}
}

func TestGenerateRendersOneEligibleExpressionInTargetOrder(t *testing.T) {
	function, _ := LookupTarget("ts", "function")
	route, _ := LookupTarget("api", "route")
	sql, _ := LookupTarget("sql", "column")
	view, err := OpenView(namingFixture, "toolbox")
	if err != nil {
		t.Fatal(err)
	}
	targets := []Target{function, route, sql}
	want := []GeneratedName{
		{Target: "ts:function", Name: "getCurrentUser"},
		{Target: "api:route", Name: "get-current-user"},
		{Target: "sql:column", Name: "get_current_user"},
	}
	got, err := view.Generate("get current user", targets)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("Generate = %#v, %v; want %#v", got, err, want)
	}
	reversed, err := view.Generate("get current user", []Target{sql, route, function})
	if err != nil || !reflect.DeepEqual(reversed, []GeneratedName{want[2], want[1], want[0]}) {
		t.Fatalf("Generate with reversed targets = %#v, %v", reversed, err)
	}
	concept, err := view.Generate("authenticated user", targets)
	if err != nil || !reflect.DeepEqual(concept, want) {
		t.Fatalf("Generate concept fallback = %#v, %v; want %#v", concept, err, want)
	}
}

func TestGenerateRejectsBarredAndNonCommonExpressions(t *testing.T) {
	function, _ := LookupTarget("ts", "function")
	route, _ := LookupTarget("api", "route")
	sql, _ := LookupTarget("sql", "column")
	view, err := OpenView(namingFixture, "toolbox")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := view.Generate("get user", []Target{function, route}); err == nil || !strings.Contains(err.Error(), route.ID) {
		t.Fatalf("barred target error = %v; want %s", err, route.ID)
	}
	if _, err := view.Generate("get user", []Target{function, sql}); err == nil || !strings.Contains(err.Error(), "no single visible exact expression") {
		t.Fatalf("non-common exact expressions error = %v", err)
	}
	if _, err := view.Generate("split only", []Target{function, sql}); err == nil || !strings.Contains(err.Error(), "no single visible preferred expression") {
		t.Fatalf("non-common concept preferences error = %v", err)
	}
	if _, err := view.Generate("get user", []Target{function, function}); err == nil || !strings.Contains(err.Error(), "repeated") {
		t.Fatalf("repeated target error = %v", err)
	}
}

func TestAdviseMissingRestrictedAndTargetSpecificPreferences(t *testing.T) {
	function, _ := LookupTarget("ts", "function")
	view, err := OpenView(namingFixture, "toolbox")
	if err != nil {
		t.Fatal(err)
	}
	for _, phrase := range []string{"empty concept", "restricted preference"} {
		if _, err := view.Advise(phrase, []Target{function}); err == nil || strings.Contains(err.Error(), "private_user") {
			t.Errorf("Advise(%q) error = %v; want generic no-visible-preference error", phrase, err)
		}
	}
	if _, err := view.Advise("route only", []Target{function}); err == nil || !strings.Contains(err.Error(), function.ID) {
		t.Errorf("target-specific preference error = %v; want target %s", err, function.ID)
	}
	if _, err := view.Advise("   ", []Target{function}); err == nil {
		t.Error("blank phrase unexpectedly received advice")
	}
	if _, err := view.Advise("get user", nil); err == nil {
		t.Error("empty target list unexpectedly received advice")
	}
	if _, err := view.Advise("get user", []Target{{ID: "forged"}}); err == nil {
		t.Error("unsupported target unexpectedly received advice")
	}
}

func TestAdviseRequiresOneExpressionForEveryTarget(t *testing.T) {
	function, _ := LookupTarget("ts", "function")
	route, _ := LookupTarget("api", "route")
	sql, _ := LookupTarget("sql", "column")
	view, err := OpenView(namingFixture, "toolbox")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := view.Advise("get user", []Target{function, sql}); err == nil {
		t.Fatal("incompatible multi-target exact match unexpectedly received advice")
	}
	// The SQL-specific expression wins when it is the only requested target.
	advice, err := view.Advise("get user", []Target{sql})
	if err != nil || advice.Preferred != "get_user" {
		t.Fatalf("SQL advice = %+v, %v; want get_user", advice, err)
	}
	// A route preference exists for the concept, while the exact phrase is function-only.
	if _, err := view.Advise("get user", []Target{route}); err == nil {
		t.Fatal("exact expression incorrectly fell back to concept preference")
	}
}

func TestExpressionWordsRejectsEmptyExpandedIdentifier(t *testing.T) {
	file, err := os.CreateTemp(t.TempDir(), "glossary-*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if _, err := file.WriteString("atoms:\n  __: {kind: noun, meaning: Empty}\nexpressions:\n  empty: {parts: [__], pattern: [noun], meaning: Empty, allowed_surfaces: ['ts:function']}\n"); err != nil {
		t.Fatal(err)
	}
	view, err := OpenView(file.Name(), "toolbox")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := view.expressionWords(view.expressions["empty"]); ok {
		t.Fatal("expression with no rendered words was accepted")
	}
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
