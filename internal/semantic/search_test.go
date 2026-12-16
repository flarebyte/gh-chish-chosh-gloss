package semantic

import (
	"context"
	"errors"
	"math"
	"reflect"
	"strings"
	"testing"
)

const testDigest = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

type fakeModel struct {
	digests   []string
	digestAt  int
	embeds    [][]string
	embedFunc func([]string) ([][]float64, error)
}

func (model *fakeModel) Digest(context.Context, string) (string, error) {
	if len(model.digests) == 0 {
		return testDigest, nil
	}
	index := min(model.digestAt, len(model.digests)-1)
	model.digestAt++
	return model.digests[index], nil
}

func (model *fakeModel) Embed(_ context.Context, _ string, texts []string) ([][]float64, error) {
	model.embeds = append(model.embeds, append([]string(nil), texts...))
	if model.embedFunc != nil {
		return model.embedFunc(texts)
	}
	result := make([][]float64, len(texts))
	for index := range result {
		result[index] = []float64{1, 0}
	}
	return result, nil
}

func testConfig() Config {
	return Config{
		Model:                DefaultModel,
		Dimensions:           2,
		Threshold:            0.60,
		Limit:                5,
		BatchSize:            2,
		PreprocessingVersion: PreprocessingV1,
	}
}

func TestSearchIncludesThresholdAndSortsUnroundedScores(t *testing.T) {
	query := "read current user"
	config := testConfig()
	queryText := QueryInput(query)
	firstID := "slightly_above"
	secondID := "exactly_at"
	belowID := "below"
	slightly := 0.6000002
	model := &fakeModel{embedFunc: func(texts []string) ([][]float64, error) {
		vectors := make([][]float64, len(texts))
		for index, text := range texts {
			switch text {
			case queryText:
				vectors[index] = []float64{1, 0}
			case Document{ID: firstID, Meaning: "slightly", Words: []string{"read"}}.Input():
				vectors[index] = []float64{slightly, math.Sqrt(1 - slightly*slightly)}
			case Document{ID: secondID, Meaning: "exact", Words: []string{"read"}}.Input():
				vectors[index] = []float64{3, 4}
			case Document{ID: belowID, Meaning: "below", Words: []string{"read"}}.Input():
				vectors[index] = []float64{0.599, math.Sqrt(1 - 0.599*0.599)}
			default:
				return nil, errors.New("unexpected input")
			}
		}
		return vectors, nil
	}}
	documents := []Document{
		{ID: belowID, Words: []string{"read"}, Meaning: "below"},
		{ID: secondID, Words: []string{"read"}, Meaning: "exact"},
		{ID: firstID, Words: []string{"read"}, Meaning: "slightly"},
	}
	matches, _, err := Search(context.Background(), query, documents, model, NewMemoryCache(), config)
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) != 2 || matches[0].ExpressionID != firstID || matches[1].ExpressionID != secondID {
		t.Fatalf("matches = %#v; want above-threshold then inclusive-threshold", matches)
	}
}

func TestSearchBreaksTiesByCaseSensitiveIDAndLimitsResults(t *testing.T) {
	model := &fakeModel{}
	cache := NewMemoryCache()
	documents := []Document{
		{ID: "d", Words: []string{"word"}, Meaning: "Meaning"},
		{ID: "a", Words: []string{"word"}, Meaning: "Meaning"},
		{ID: "C", Words: []string{"word"}, Meaning: "Meaning"},
		{ID: "B", Words: []string{"word"}, Meaning: "Meaning"},
		{ID: "b", Words: []string{"word"}, Meaning: "Meaning"},
		{ID: "A", Words: []string{"word"}, Meaning: "Meaning"},
	}
	matches, _, err := Search(context.Background(), "query", documents, model, cache, testConfig())
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, match := range matches {
		ids = append(ids, match.ExpressionID)
	}
	if !reflect.DeepEqual(ids, []string{"A", "B", "C", "a", "b"}) {
		t.Fatalf("tie order and result limit = %#v", ids)
	}
}

func TestSearchCacheReuseAndExactTextInvalidation(t *testing.T) {
	model := &fakeModel{}
	cache := NewMemoryCache()
	config := testConfig()
	document := Document{ID: "user", Words: []string{"user"}, Meaning: "A person"}
	_, cold, err := Search(context.Background(), "find a person", []Document{document}, model, cache, config)
	if err != nil {
		t.Fatal(err)
	}
	_, warm, err := Search(context.Background(), "find a person", []Document{document}, model, cache, config)
	if err != nil {
		t.Fatal(err)
	}
	if cold.CacheMisses != 1 || cold.CacheHits != 0 || warm.CacheHits != 1 || warm.CacheMisses != 0 || warm.DocumentEmbedBatches != 0 {
		t.Fatalf("cold stats=%+v warm stats=%+v", cold, warm)
	}
	changedMeaning := document
	changedMeaning.Meaning = "A person with a profile"
	_, changed, err := Search(context.Background(), "find a person", []Document{changedMeaning}, model, cache, config)
	if err != nil || changed.CacheMisses != 1 || changed.CacheHits != 0 {
		t.Fatalf("changed document stats=%+v error=%v", changed, err)
	}
	newModel := *model
	newModel.digests = []string{"fedcba9876543210fedcba9876543210fedcba9876543210fedcba9876543210"}
	_, digestChanged, err := Search(context.Background(), "find a person", []Document{document}, &newModel, cache, config)
	if err != nil || digestChanged.CacheMisses != 1 || digestChanged.CacheHits != 0 {
		t.Fatalf("changed digest stats=%+v error=%v", digestChanged, err)
	}
}

func TestSearchRechecksDigestBeforePublishingCache(t *testing.T) {
	model := &fakeModel{digests: []string{
		testDigest,
		"fedcba9876543210fedcba9876543210fedcba9876543210fedcba9876543210",
	}}
	cache := NewMemoryCache()
	document := Document{ID: "user", Words: []string{"user"}, Meaning: "A person"}
	_, _, err := Search(context.Background(), "query", []Document{document}, model, cache, testConfig())
	var backendError *BackendError
	if !errors.As(err, &backendError) || backendError.Kind != FailureModelChanged {
		t.Fatalf("Search error = %v; want model changed", err)
	}
	key := CacheKey{ModelDigest: testDigest, Dimensions: 2, PreprocessingVersion: PreprocessingV1, Text: document.Input()}
	if _, ok := cache.Get(key); ok {
		t.Fatal("stale model vector was published")
	}
}

func TestSearchDoesNotPublishInvalidBatchAndContinuesWithoutCacheWrites(t *testing.T) {
	documents := []Document{
		{ID: "one", Words: []string{"one"}, Meaning: "First"},
		{ID: "two", Words: []string{"two"}, Meaning: "Second"},
	}
	model := &fakeModel{embedFunc: func(texts []string) ([][]float64, error) {
		if strings.HasPrefix(texts[0], "task:") {
			return [][]float64{{1, 0}}, nil
		}
		return [][]float64{{1, 0}, {0, 0}}, nil
	}}
	cache := NewMemoryCache()
	_, _, err := Search(context.Background(), "query", documents, model, cache, testConfig())
	var backendError *BackendError
	if !errors.As(err, &backendError) || backendError.Kind != FailureInvalidResult {
		t.Fatalf("Search error = %v; want invalid embedding", err)
	}
	for _, document := range documents {
		key := CacheKey{ModelDigest: testDigest, Dimensions: 2, PreprocessingVersion: PreprocessingV1, Text: document.Input()}
		if _, ok := cache.Get(key); ok {
			t.Fatalf("invalid batch partially published %q", document.ID)
		}
	}

	failingCache := &failingCache{}
	matches, stats, err := Search(context.Background(), "query", documents[:1], &fakeModel{}, failingCache, testConfig())
	if err != nil || len(matches) != 1 || stats.CacheWriteFailures != 1 {
		t.Fatalf("cache write failure changed search result: matches=%#v stats=%+v error=%v", matches, stats, err)
	}
}

type failingCache struct{}

func (*failingCache) Get(CacheKey) ([]float64, bool) { return nil, false }
func (*failingCache) Put(CacheKey, []float64) error  { return errors.New("cache is read only") }

func TestSearchReturnsEmptyMatchesButChecksBackendForNoCandidates(t *testing.T) {
	model := &fakeModel{digests: []string{testDigest, testDigest}}
	matches, stats, err := Search(context.Background(), "query", []Document{}, model, NewMemoryCache(), testConfig())
	if err != nil || matches == nil || len(matches) != 0 || model.digestAt != 2 || len(model.embeds) != 1 || stats.ModelDigest != testDigest {
		t.Fatalf("empty search matches=%#v stats=%+v calls=%d/%d error=%v", matches, stats, model.digestAt, len(model.embeds), err)
	}
}

func TestValidateVectorRejectsBadShapeAndNorm(t *testing.T) {
	for _, vector := range [][]float64{
		{1},
		{0, 0},
		{math.NaN(), 1},
		{math.Inf(1), 1},
	} {
		if err := ValidateVector(vector, 2); err == nil {
			t.Errorf("ValidateVector(%v) unexpectedly succeeded", vector)
		}
	}
}
