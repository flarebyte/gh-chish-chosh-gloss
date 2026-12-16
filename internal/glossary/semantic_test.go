package glossary

import (
	"os"
	"reflect"
	"testing"
)

func TestSemanticExpressionsUsesVisibleEntriesInIDOrder(t *testing.T) {
	view, err := OpenView(namingFixture, "toolbox")
	if err != nil {
		t.Fatal(err)
	}
	expressions := view.SemanticExpressions(false)
	var ids []string
	for _, expression := range expressions {
		ids = append(ids, expression.ID)
		if expression.ID == "get_user_by_id" && !reflect.DeepEqual(expression.Words, []string{"get", "user", "by", "id"}) {
			t.Fatalf("get_user_by_id words = %#v", expression.Words)
		}
		if expression.ID == "get_secret" {
			t.Fatal("project-restricted expression was included")
		}
	}
	if !reflect.DeepEqual(ids, []string{
		"create_account", "fetch_current_user", "fetch_user", "get_current_user",
		"get_user", "get_user_by_id", "get_user_sql", "rename_user", "rename_user_duplicate", "route_account",
	}) {
		t.Fatalf("semantic expression IDs = %#v", ids)
	}
}

func TestSemanticExpressionsFiltersDeprecatedAndKeepsEmptyWords(t *testing.T) {
	path := t.TempDir() + "/glossary.yaml"
	data := "atoms:\n  user: {kind: noun, meaning: Person}\n  ___: {kind: noun, meaning: Empty identifier}\n" +
		"expressions:\n" +
		"  current: {parts: [user], pattern: [noun], meaning: Current, allowed_surfaces: ['ts:function']}\n" +
		"  legacy: {parts: [user], pattern: [noun], meaning: Legacy, allowed_surfaces: ['ts:function'], deprecated: true}\n" +
		"  empty: {parts: [___], pattern: [noun], meaning: Empty words, allowed_surfaces: ['ts:function']}\n"
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	view, err := OpenView(path, "toolbox")
	if err != nil {
		t.Fatal(err)
	}
	all := view.SemanticExpressions(false)
	if len(all) != 3 || all[0].ID != "current" || all[1].ID != "empty" || all[2].ID != "legacy" {
		t.Fatalf("all semantic expressions = %#v", all)
	}
	if all[1].Words == nil || len(all[1].Words) != 0 {
		t.Fatalf("empty words must remain a non-nil empty list: %#v", all[1].Words)
	}
	deprecated := view.SemanticExpressions(true)
	if len(deprecated) != 1 || deprecated[0].ID != "legacy" {
		t.Fatalf("deprecated semantic expressions = %#v", deprecated)
	}
}
