package semantic

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
)

const maxCacheEntryBytes = 128 * 1024

// FileCache stores document vectors under a model and preprocessing namespace.
type FileCache struct {
	root string
}

type MemoryCache struct {
	mu      sync.RWMutex
	vectors map[string][]float64
}

func NewMemoryCache() *MemoryCache {
	return &MemoryCache{vectors: make(map[string][]float64)}
}

func (cache *MemoryCache) Get(key CacheKey) ([]float64, bool) {
	cache.mu.RLock()
	vector, ok := cache.vectors[cacheIdentity(key)]
	cache.mu.RUnlock()
	if !ok || ValidateVector(vector, key.Dimensions) != nil {
		return nil, false
	}
	return append([]float64(nil), vector...), true
}

func (cache *MemoryCache) Put(key CacheKey, vector []float64) error {
	if err := ValidateVector(vector, key.Dimensions); err != nil {
		return err
	}
	cache.mu.Lock()
	if cache.vectors == nil {
		cache.vectors = make(map[string][]float64)
	}
	cache.vectors[cacheIdentity(key)] = append([]float64(nil), vector...)
	cache.mu.Unlock()
	return nil
}

func NewFileCache(root string) *FileCache {
	return &FileCache{root: root}
}

func DefaultCacheRoot() (string, error) {
	root, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(root, "gh-chish-chosh-gloss", "semantic"), nil
}

func (cache *FileCache) Get(key CacheKey) ([]float64, bool) {
	path, err := cache.path(key)
	if err != nil {
		return nil, false
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, false
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxCacheEntryBytes+1))
	if err != nil || len(data) > maxCacheEntryBytes {
		return nil, false
	}
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || trimmed[0] != '[' {
		return nil, false
	}
	decoder := json.NewDecoder(bytes.NewReader(trimmed))
	var coordinates []json.RawMessage
	if err := decoder.Decode(&coordinates); err != nil || coordinates == nil {
		return nil, false
	}
	var extra json.RawMessage
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return nil, false
	}
	vector := make([]float64, len(coordinates))
	for index, coordinate := range coordinates {
		value := strings.TrimSpace(string(coordinate))
		if value == "" || (value[0] != '-' && (value[0] < '0' || value[0] > '9')) {
			return nil, false
		}
		parsed, err := strconv.ParseFloat(value, 64)
		if err != nil {
			return nil, false
		}
		vector[index] = parsed
	}
	if err := ValidateVector(vector, key.Dimensions); err != nil {
		return nil, false
	}
	return vector, true
}

func (cache *FileCache) Put(key CacheKey, vector []float64) error {
	if cache.root == "" {
		return errors.New("semantic cache root is empty")
	}
	if err := ValidateVector(vector, key.Dimensions); err != nil {
		return err
	}
	path, err := cache.path(key)
	if err != nil {
		return err
	}
	directory := filepath.Dir(path)
	if err := os.MkdirAll(directory, 0o700); err != nil {
		return err
	}
	encoded, err := json.Marshal(vector)
	if err != nil {
		return err
	}
	file, err := os.CreateTemp(directory, ".vector-*.tmp")
	if err != nil {
		return err
	}
	temporary := file.Name()
	defer os.Remove(temporary)
	if err := file.Chmod(0o600); err != nil {
		file.Close()
		return err
	}
	if _, err := file.Write(encoded); err != nil {
		file.Close()
		return err
	}
	if err := file.Sync(); err != nil {
		file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Rename(temporary, path)
}

func (cache *FileCache) path(key CacheKey) (string, error) {
	if cache.root == "" || key.ModelDigest == "" || key.Dimensions <= 0 || key.PreprocessingVersion == "" {
		return "", errors.New("invalid semantic cache key")
	}
	modelHash := hashText(key.ModelDigest)
	preprocessingHash := hashText(key.PreprocessingVersion)
	textHash := hashText(key.Text)
	return filepath.Join(cache.root, "v1", modelHash, strconv.Itoa(key.Dimensions), preprocessingHash, textHash+".json"), nil
}

func hashText(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

func cacheIdentity(key CacheKey) string {
	return strings.Join([]string{
		key.ModelDigest,
		strconv.Itoa(key.Dimensions),
		key.PreprocessingVersion,
		hashText(key.Text),
	}, "\x00")
}
