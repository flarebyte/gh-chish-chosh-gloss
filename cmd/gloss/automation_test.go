package main

import (
	"reflect"
	"strings"
	"testing"

	"github.com/flarebyte/gh-chish-chosh-gloss/internal/glossary"
)

func TestParseTargetList(t *testing.T) {
	targets, err := parseTargetList("sql:column,ts:function,api:route")
	want := []glossary.Target{
		{ID: "sql:column", Context: "sql", Surface: "column"},
		{ID: "ts:function", Context: "ts", Surface: "function"},
		{ID: "api:route", Context: "api", Surface: "route"},
	}
	if err != nil || !reflect.DeepEqual(targets, want) {
		t.Fatalf("parseTargetList = %#v, %v; want %#v", targets, err, want)
	}
	for _, test := range []struct {
		input string
		want  string
	}{
		{"", "comma-separated"},
		{",ts:function", "comma-separated"},
		{"ts:function,", "comma-separated"},
		{"ts:function:extra", "invalid naming target"},
		{"ts:missing", "unsupported naming target"},
		{"ts:function,ts:function", "repeated naming target"},
	} {
		t.Run(test.input, func(t *testing.T) {
			if _, err := parseTargetList(test.input); err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("parseTargetList(%q) error = %v; want %q", test.input, err, test.want)
			}
		})
	}
}

func TestParseGenerateOptions(t *testing.T) {
	options, phrase, targets, err := parseGenerateOptions([]string{
		"get current user", "--surfaces", "ts:function,sql:column", "--project", "toolbox",
	})
	if err != nil {
		t.Fatal(err)
	}
	if phrase != "get current user" || options.project != "toolbox" || len(targets) != 2 {
		t.Fatalf("parsed generate options = %#v, %q, %#v", options, phrase, targets)
	}
	for _, args := range [][]string{
		{"get user"},
		{"get user", "--surfaces", "ts:function", "extra"},
		{"get user", "--surfaces", "ts:function", "--surfaces", "api:route"},
		{"get user", "--surfaces", "ts:function", "--json"},
	} {
		if _, _, _, err := parseGenerateOptions(args); err == nil {
			t.Errorf("parseGenerateOptions(%q) unexpectedly succeeded", args)
		}
	}
}

func TestParseBatchOptions(t *testing.T) {
	options, target, err := parseBatchOptions([]string{
		"--context", "ts", "--surface", "function", "--json", "--project", "toolbox",
	})
	if err != nil {
		t.Fatal(err)
	}
	if target.ID != "ts:function" || options.project != "toolbox" {
		t.Fatalf("parsed batch options = %#v, target %#v", options, target)
	}
	for _, args := range [][]string{
		{"--context", "ts", "--surface", "function"},
		{"--context", "TS", "--surface", "function", "--json"},
		{"--context", "ts", "--surface", "function", "--json", "phrase"},
		{"--context", "ts", "--surface", "function", "--json", "--format", "explicit"},
	} {
		if _, _, err := parseBatchOptions(args); err == nil {
			t.Errorf("parseBatchOptions(%q) unexpectedly succeeded", args)
		}
	}
}

func TestReadPhraseBatch(t *testing.T) {
	for _, test := range []struct {
		input string
		want  []string
	}{
		{`["get user","fetch user","get user"]`, []string{"get user", "fetch user", "get user"}},
		{"[]", []string{}},
	} {
		got, err := readPhraseBatch(strings.NewReader(test.input))
		if err != nil || !reflect.DeepEqual(got, test.want) {
			t.Errorf("readPhraseBatch(%q) = %#v, %v; want %#v", test.input, got, err, test.want)
		}
	}
	for _, test := range []struct {
		input string
		want  string
	}{
		{"", "invalid JSON"},
		{"[", "invalid JSON"},
		{`{"phrase":"get user"}`, "expected one JSON array"},
		{"null", "expected one JSON array"},
		{`["get user",null]`, "item 1 must be a string"},
		{`["get user",4]`, "item 1 must be a string"},
		{`[["get user"]]`, "item 0 must be a string"},
		{`["get user"] {}`, "expected one JSON document"},
		{`["get user"] {`, "invalid trailing JSON"},
	} {
		t.Run(test.input, func(t *testing.T) {
			if _, err := readPhraseBatch(strings.NewReader(test.input)); err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("readPhraseBatch(%q) error = %v; want %q", test.input, err, test.want)
			}
		})
	}
	invalidUTF8 := string([]byte{0x5b, 0x22, 0xff, 0x22, 0x5d})
	if _, err := readPhraseBatch(strings.NewReader(invalidUTF8)); err == nil || !strings.Contains(err.Error(), "UTF-8") {
		t.Fatalf("readPhraseBatch(invalid UTF-8) error = %v", err)
	}
}
