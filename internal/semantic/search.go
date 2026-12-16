// Package semantic implements deterministic ranking over locally generated vectors.
package semantic

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
)

const (
	DefaultModel      = "embeddinggemma:300m"
	DefaultDimensions = 768
	DefaultThreshold  = 0.60
	DefaultLimit      = 5
	DefaultBatchSize  = 32
	PreprocessingV1   = "embeddinggemma-search-v1"
)

type FailureKind string

const (
	FailureUnavailable   FailureKind = "unavailable"
	FailureTimeout       FailureKind = "timeout"
	FailureMissingModel  FailureKind = "missing_model"
	FailureInvalidResult FailureKind = "invalid_response"
	FailureModelChanged  FailureKind = "model_changed"
)

// BackendError contains a safe, actionable failure classification.
type BackendError struct {
	Kind    FailureKind
	Message string
	Cause   error
}

func (err *BackendError) Error() string {
	if err.Message != "" {
		return err.Message
	}
	if err.Cause != nil {
		return err.Cause.Error()
	}
	return string(err.Kind)
}

func (err *BackendError) Unwrap() error { return err.Cause }

// Document is the stable ID and authored content used to embed an expression.
type Document struct {
	ID      string
	Words   []string
	Meaning string
}

// Input returns the exact document text sent to the embedding model.
func (document Document) Input() string {
	return fmt.Sprintf("title: %s | text: %s. %s", document.ID, strings.Join(document.Words, " "), document.Meaning)
}

// QueryInput returns the retrieval query template used by EmbeddingGemma.
func QueryInput(query string) string {
	return "task: search result | query: " + query
}

type Match struct {
	ExpressionID string  `json:"expression_id"`
	Similarity   float64 `json:"similarity"`
}

type Model interface {
	Digest(context.Context, string) (string, error)
	Embed(context.Context, string, []string) ([][]float64, error)
}

type CacheKey struct {
	ModelDigest          string
	Dimensions           int
	PreprocessingVersion string
	Text                 string
}

type VectorCache interface {
	Get(CacheKey) ([]float64, bool)
	Put(CacheKey, []float64) error
}

type Config struct {
	Model                string
	Dimensions           int
	Threshold            float64
	Limit                int
	BatchSize            int
	PreprocessingVersion string
}

func DefaultConfig() Config {
	return Config{
		Model:                DefaultModel,
		Dimensions:           DefaultDimensions,
		Threshold:            DefaultThreshold,
		Limit:                DefaultLimit,
		BatchSize:            DefaultBatchSize,
		PreprocessingVersion: PreprocessingV1,
	}
}

type Stats struct {
	ModelDigest          string
	CacheHits            int
	CacheMisses          int
	CacheWriteFailures   int
	DocumentEmbedBatches int
}

// Search embeds the query, reuses only current document vectors, and returns ranked suggestions.
func Search(ctx context.Context, query string, documents []Document, model Model, cache VectorCache, config Config) ([]Match, Stats, error) {
	if strings.TrimSpace(query) == "" {
		return nil, Stats{}, errors.New("semantic query must not be blank")
	}
	if model == nil || cache == nil {
		return nil, Stats{}, errors.New("semantic model and vector cache are required")
	}
	if err := validateConfig(config); err != nil {
		return nil, Stats{}, err
	}
	documents = append([]Document(nil), documents...)
	sort.Slice(documents, func(i, j int) bool { return documents[i].ID < documents[j].ID })
	for index, document := range documents {
		if strings.TrimSpace(document.ID) == "" {
			return nil, Stats{}, errors.New("semantic expression ID must not be blank")
		}
		if index > 0 && documents[index-1].ID == document.ID {
			return nil, Stats{}, fmt.Errorf("duplicate semantic expression ID %q", document.ID)
		}
	}

	stats := Stats{}
	digest, err := model.Digest(ctx, config.Model)
	if err != nil {
		return nil, stats, err
	}
	if !validDigest(digest) {
		return nil, stats, &BackendError{Kind: FailureInvalidResult, Message: "Ollama returned an invalid model digest"}
	}
	stats.ModelDigest = digest
	queryVectors, err := model.Embed(ctx, config.Model, []string{QueryInput(query)})
	if err != nil {
		return nil, stats, err
	}
	queryVector, err := validateBatch(queryVectors, 1, config.Dimensions)
	if err != nil {
		return nil, stats, err
	}

	vectors := make([][]float64, len(documents))
	keys := make([]CacheKey, len(documents))
	var missing []int
	for index, document := range documents {
		text := document.Input()
		keys[index] = CacheKey{
			ModelDigest:          digest,
			Dimensions:           config.Dimensions,
			PreprocessingVersion: config.PreprocessingVersion,
			Text:                 text,
		}
		if vector, ok := cache.Get(keys[index]); ok && ValidateVector(vector, config.Dimensions) == nil {
			vectors[index] = append([]float64(nil), vector...)
			stats.CacheHits++
		} else {
			stats.CacheMisses++
			missing = append(missing, index)
		}
	}

	// Hold new vectors until every response and the ending model identity are validated.
	newVectors := make(map[int][]float64, len(missing))
	for start := 0; start < len(missing); start += config.BatchSize {
		end := min(start+config.BatchSize, len(missing))
		indices := missing[start:end]
		texts := make([]string, 0, len(indices))
		for _, index := range indices {
			texts = append(texts, keys[index].Text)
		}
		embedded, err := model.Embed(ctx, config.Model, texts)
		if err != nil {
			return nil, stats, err
		}
		batch, err := validateBatch(embedded, len(indices), config.Dimensions)
		if err != nil {
			return nil, stats, err
		}
		stats.DocumentEmbedBatches++
		for row, index := range indices {
			vectors[index] = batch[row]
			newVectors[index] = batch[row]
		}
	}

	endingDigest, err := model.Digest(ctx, config.Model)
	if err != nil {
		return nil, stats, err
	}
	if endingDigest != digest {
		return nil, stats, &BackendError{
			Kind:    FailureModelChanged,
			Message: "Ollama model digest changed during semantic search; retry the query",
		}
	}
	for index, vector := range newVectors {
		if err := cache.Put(keys[index], vector); err != nil {
			stats.CacheWriteFailures++
		}
	}

	queryUnit, err := unitVector(queryVector[0])
	if err != nil {
		return nil, stats, err
	}
	type rankedMatch struct {
		match Match
		raw   float64
	}
	ranked := make([]rankedMatch, 0, len(documents))
	for index, document := range documents {
		documentUnit, err := unitVector(vectors[index])
		if err != nil {
			return nil, stats, err
		}
		score := dot(queryUnit, documentUnit)
		if score >= config.Threshold {
			ranked = append(ranked, rankedMatch{
				match: Match{ExpressionID: document.ID, Similarity: clampCosine(score)},
				raw:   score,
			})
		}
	}
	sort.Slice(ranked, func(i, j int) bool {
		if ranked[i].raw != ranked[j].raw {
			return ranked[i].raw > ranked[j].raw
		}
		return ranked[i].match.ExpressionID < ranked[j].match.ExpressionID
	})
	if len(ranked) > config.Limit {
		ranked = ranked[:config.Limit]
	}
	matches := make([]Match, len(ranked))
	for index, item := range ranked {
		matches[index] = item.match
	}
	return matches, stats, nil
}

func validateConfig(config Config) error {
	if config.Model == "" || config.Dimensions <= 0 || config.Limit <= 0 || config.BatchSize <= 0 || config.PreprocessingVersion == "" {
		return errors.New("invalid semantic search configuration")
	}
	if math.IsNaN(config.Threshold) || math.IsInf(config.Threshold, 0) || config.Threshold < -1 || config.Threshold > 1 {
		return errors.New("semantic similarity threshold must be between -1 and 1")
	}
	return nil
}

func validateBatch(vectors [][]float64, expectedCount, dimensions int) ([][]float64, error) {
	if len(vectors) != expectedCount {
		return nil, &BackendError{Kind: FailureInvalidResult, Message: fmt.Sprintf("Ollama returned %d vectors; expected %d", len(vectors), expectedCount)}
	}
	validated := make([][]float64, len(vectors))
	for index, vector := range vectors {
		if err := ValidateVector(vector, dimensions); err != nil {
			return nil, &BackendError{Kind: FailureInvalidResult, Message: fmt.Sprintf("Ollama returned an invalid vector at index %d", index), Cause: err}
		}
		validated[index] = append([]float64(nil), vector...)
	}
	return validated, nil
}

// ValidateVector rejects vectors with the wrong dimensions, non-finite coordinates, or zero norm.
func ValidateVector(vector []float64, dimensions int) error {
	if len(vector) != dimensions {
		return fmt.Errorf("vector has %d dimensions; expected %d", len(vector), dimensions)
	}
	if _, _, err := vectorNorm(vector); err != nil {
		return err
	}
	return nil
}

func vectorNorm(vector []float64) (float64, float64, error) {
	var scale, sumSquares float64
	for _, value := range vector {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return 0, 0, errors.New("vector contains a non-finite coordinate")
		}
		absolute := math.Abs(value)
		if absolute == 0 {
			continue
		}
		if scale < absolute {
			ratio := scale / absolute
			sumSquares = 1 + sumSquares*ratio*ratio
			scale = absolute
		} else {
			ratio := absolute / scale
			sumSquares += ratio * ratio
		}
	}
	if scale == 0 || sumSquares == 0 || math.IsNaN(sumSquares) || math.IsInf(sumSquares, 0) {
		return 0, 0, errors.New("vector norm must be finite and nonzero")
	}
	return scale, math.Sqrt(sumSquares), nil
}

func unitVector(vector []float64) ([]float64, error) {
	if err := ValidateVector(vector, len(vector)); err != nil {
		return nil, err
	}
	scale, norm, err := vectorNorm(vector)
	if err != nil {
		return nil, err
	}
	unit := make([]float64, len(vector))
	for index, value := range vector {
		unit[index] = (value / scale) / norm
	}
	return unit, nil
}

func dot(left, right []float64) float64 {
	var score float64
	for index := range left {
		score += left[index] * right[index]
	}
	return score
}

func clampCosine(score float64) float64 {
	if score > 1 {
		return 1
	}
	if score < -1 {
		return -1
	}
	return score
}

func validDigest(digest string) bool {
	if len(digest) != sha256.Size*2 {
		return false
	}
	_, err := hex.DecodeString(digest)
	return err == nil
}
