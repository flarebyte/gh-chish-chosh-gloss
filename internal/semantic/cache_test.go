package semantic

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestFileCacheRoundTripAndIdentityIsolation(t *testing.T) {
	cache := NewFileCache(t.TempDir())
	key := CacheKey{
		ModelDigest:          testDigest,
		Dimensions:           3,
		PreprocessingVersion: "v1",
		Text:                 "title: user | text: user. A person",
	}
	vector := []float64{1, 2, 3}
	if err := cache.Put(key, vector); err != nil {
		t.Fatal(err)
	}
	got, ok := cache.Get(key)
	if !ok || !reflect.DeepEqual(got, vector) {
		t.Fatalf("cache round trip = %#v, %v", got, ok)
	}
	path, err := cache.path(key)
	if err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm()&0o077 != 0 {
		t.Fatalf("cache file permissions = %o; want private file", info.Mode().Perm())
	}

	variants := []CacheKey{
		{ModelDigest: "fedcba9876543210fedcba9876543210fedcba9876543210fedcba9876543210", Dimensions: 3, PreprocessingVersion: "v1", Text: key.Text},
		{ModelDigest: testDigest, Dimensions: 4, PreprocessingVersion: "v1", Text: key.Text},
		{ModelDigest: testDigest, Dimensions: 3, PreprocessingVersion: "v2", Text: key.Text},
		{ModelDigest: testDigest, Dimensions: 3, PreprocessingVersion: "v1", Text: key.Text + " changed"},
	}
	for _, variant := range variants {
		if _, ok := cache.Get(variant); ok {
			t.Errorf("cache identity incorrectly reused vector for %#v", variant)
		}
	}
}

func TestFileCacheTreatsCorruptEntriesAsMisses(t *testing.T) {
	cache := NewFileCache(t.TempDir())
	key := CacheKey{ModelDigest: testDigest, Dimensions: 2, PreprocessingVersion: "v1", Text: "input"}
	path, err := cache.path(key)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	for _, value := range []string{"not-json", "[1,null]", "[0,0]", "[1,0] {}", "[1]"} {
		if err := os.WriteFile(path, []byte(value), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, ok := cache.Get(key); ok {
			t.Errorf("cache accepted corrupt vector %q", value)
		}
	}
}

func TestFileCacheWriteFailureAndInvalidVectors(t *testing.T) {
	base := t.TempDir()
	blockedRoot := filepath.Join(base, "file")
	if err := os.WriteFile(blockedRoot, []byte("not a directory"), 0o600); err != nil {
		t.Fatal(err)
	}
	cache := NewFileCache(blockedRoot)
	key := CacheKey{ModelDigest: testDigest, Dimensions: 2, PreprocessingVersion: "v1", Text: "input"}
	if err := cache.Put(key, []float64{1, 0}); err == nil {
		t.Fatal("cache write unexpectedly succeeded below a file")
	}
	if err := NewFileCache(base).Put(key, []float64{0, 0}); err == nil {
		t.Fatal("cache accepted a zero vector")
	}
}

func TestMemoryCacheCopiesVectorsAndSeparatesKeys(t *testing.T) {
	cache := NewMemoryCache()
	key := CacheKey{ModelDigest: testDigest, Dimensions: 2, PreprocessingVersion: "v1", Text: "text"}
	input := []float64{1, 0}
	if err := cache.Put(key, input); err != nil {
		t.Fatal(err)
	}
	input[0] = 9
	got, ok := cache.Get(key)
	if !ok || !reflect.DeepEqual(got, []float64{1, 0}) {
		t.Fatalf("memory cache did not copy input: %#v, %v", got, ok)
	}
	got[0] = 8
	again, ok := cache.Get(key)
	if !ok || !reflect.DeepEqual(again, []float64{1, 0}) {
		t.Fatalf("memory cache did not copy result: %#v, %v", again, ok)
	}
}
