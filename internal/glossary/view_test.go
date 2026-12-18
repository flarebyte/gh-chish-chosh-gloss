package glossary

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const scopedFixture = "../../e2e/fixtures/scoped-glossary"

func TestResolve(t *testing.T) {
	cases := []struct {
		project, phrase, topic, want string
		err                          error
	}{
		{"toolbox", "  Authenticated\t USER ", "", "current_user", nil},
		{"toolbox", "current_user", "", "current_user", nil},
		{"toolbox", "current_user", "product", "job_runner", nil},
		{"toolbox", "runner", "", "", errConceptAmbiguous},
		{"toolbox", "runner", "tooling", "task_runner", nil},
		{"other", "runner", "", "job_runner", nil},
		{"other", "runner", "tooling", "", errConceptNotFound},
		{"Toolbox", "runner", "tooling", "", errConceptNotFound},
		{"toolbox", "runner", "TOOLING", "", errConceptNotFound},
		{"toolbox", "authenticated user", "tooling", "", errConceptNotFound},
		{"toolbox", "user authenticated", "", "", errConceptNotFound},
		{"toolbox", "authenticated user!", "", "", errConceptNotFound},
		{"toolbox", "legacy_user", "", "legacy_user", nil},
	}
	for _, test := range cases {
		t.Run(test.project+"/"+test.phrase+"/"+test.topic, func(t *testing.T) {
			view, err := OpenView(scopedFixture, test.project)
			if err != nil {
				t.Fatal(err)
			}
			got, err := view.Resolve(test.phrase, test.topic)
			if got != test.want || !errors.Is(err, test.err) {
				t.Fatalf("Resolve = %q, %v; want %q, %v", got, err, test.want, test.err)
			}
		})
	}
}

func TestExplain(t *testing.T) {
	view, err := OpenView(scopedFixture, "other")
	if err != nil {
		t.Fatal(err)
	}
	got, err := view.Explain("current_user", "")
	if err != nil {
		t.Fatal(err)
	}
	want := Explanation{
		Concept:     Term{ID: "current_user", Meaning: "The authenticated user."},
		Preferences: []Term{{ID: "member", Meaning: "A member"}, {ID: "user", Meaning: "A user"}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Explain = %+v; want %+v", got, want)
	}
	for _, id := range []string{"task_runner", "authenticated user", "CURRENT_USER"} {
		if _, err := view.Explain(id, ""); !errors.Is(err, errConceptNotFound) {
			t.Errorf("Explain(%q) error = %v", id, err)
		}
	}
	if _, err := view.Explain("current_user", "tooling"); !errors.Is(err, errConceptNotFound) {
		t.Errorf("Explain with unmatched topic error = %v", err)
	}
}

func TestOpenViewValidatesBeforeFiltering(t *testing.T) {
	path := t.TempDir()
	data := "concepts:\n  hidden: {meaning: Hidden, projects: [other], preferred_expressions: [absent]}\n"
	writeTestEntries(t, path, data)
	if _, err := OpenView(path, "toolbox"); err == nil || !strings.Contains(err.Error(), "absent") {
		t.Fatalf("OpenView error = %v; want missing reference error", err)
	}
}

// writeTestEntries lays out compact in-memory test data as individual entry files.
func writeTestEntries(t *testing.T, root, data string) {
	t.Helper()
	document, err := parse(strings.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	categories := document.Content[0].Content
	for i := 0; i < len(categories); i += 2 {
		directory := filepath.Join(root, categories[i].Value)
		if err := os.Mkdir(directory, 0700); err != nil {
			t.Fatal(err)
		}
		entries := categories[i+1].Content
		for j := 0; j < len(entries); j += 2 {
			var buffer strings.Builder
			if err := encode(&buffer, entries[j+1]); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(directory, entries[j].Value+".yaml"), []byte(buffer.String()), 0600); err != nil {
				t.Fatal(err)
			}
		}
	}
}
