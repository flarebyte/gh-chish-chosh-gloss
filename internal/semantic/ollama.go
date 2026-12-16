package semantic

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	DefaultOllamaURL  = "http://127.0.0.1:11434"
	DefaultTimeout    = 3 * time.Minute
	MaxRequestBytes   = 1 << 20
	MaxResponseBytes  = 16 << 20
	MaxEmbedBatchSize = 32
	ollamaDialTimeout = 5 * time.Second
)

// OllamaClient calls only a loopback Ollama endpoint with bounded requests and responses.
type OllamaClient struct {
	baseURL    *url.URL
	client     *http.Client
	dimensions int
}

func NewOllamaClient(endpoint string, timeout time.Duration, dimensions int) (*OllamaClient, error) {
	if endpoint == "" {
		endpoint = DefaultOllamaURL
	}
	parsed, err := url.Parse(endpoint)
	if err != nil || parsed == nil {
		return nil, errors.New("invalid Ollama endpoint URL")
	}
	if parsed.Scheme != "http" || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" || (parsed.Path != "" && parsed.Path != "/") {
		return nil, errors.New("Ollama endpoint must be a loopback HTTP URL without a path, query, or credentials")
	}
	host := strings.ToLower(parsed.Hostname())
	address := net.ParseIP(host)
	if host != "localhost" && (address == nil || !address.IsLoopback()) {
		return nil, errors.New("Ollama endpoint must use localhost or a loopback IP address")
	}
	if port := parsed.Port(); port != "" {
		value, err := strconv.Atoi(port)
		if err != nil || value < 1 || value > 65535 {
			return nil, errors.New("Ollama endpoint has an invalid port")
		}
	}
	if timeout <= 0 || dimensions <= 0 {
		return nil, errors.New("Ollama timeout and vector dimensions must be positive")
	}
	parsed.Path = strings.TrimRight(parsed.Path, "/")
	transport := &http.Transport{
		Proxy: nil,
		DialContext: (&net.Dialer{
			Timeout:   ollamaDialTimeout,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		MaxIdleConns:        2,
		MaxIdleConnsPerHost: 2,
		IdleConnTimeout:     30 * time.Second,
	}
	return &OllamaClient{
		baseURL: parsed,
		client: &http.Client{
			Transport: transport,
			Timeout:   timeout,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
		dimensions: dimensions,
	}, nil
}

func (client *OllamaClient) Digest(ctx context.Context, model string) (string, error) {
	body, status, err := client.request(ctx, http.MethodGet, "/api/tags", nil)
	if err != nil {
		return "", err
	}
	if status != http.StatusOK {
		return "", &BackendError{Kind: FailureInvalidResult, Message: fmt.Sprintf("Ollama model-list request returned HTTP %d", status)}
	}
	var response struct {
		Models []struct {
			Name   string `json:"name"`
			Model  string `json:"model"`
			Digest string `json:"digest"`
		} `json:"models"`
	}
	if err := decodeOneJSON(body, &response); err != nil || response.Models == nil {
		return "", &BackendError{Kind: FailureInvalidResult, Message: "Ollama returned an invalid model-list response", Cause: err}
	}
	for _, installed := range response.Models {
		if installed.Name != model && installed.Model != model {
			continue
		}
		if !validDigest(installed.Digest) {
			return "", &BackendError{Kind: FailureInvalidResult, Message: "Ollama returned an invalid digest for the requested model"}
		}
		return installed.Digest, nil
	}
	return "", &BackendError{
		Kind:    FailureMissingModel,
		Message: fmt.Sprintf("Ollama model %s is not installed; install it manually with `ollama pull %s`", model, model),
	}
}

func (client *OllamaClient) Embed(ctx context.Context, model string, texts []string) ([][]float64, error) {
	if len(texts) == 0 || len(texts) > MaxEmbedBatchSize {
		return nil, &BackendError{Kind: FailureInvalidResult, Message: "Ollama embedding request has an invalid batch size"}
	}
	for _, text := range texts {
		if !utf8.ValidString(text) {
			return nil, &BackendError{Kind: FailureInvalidResult, Message: "embedding input is not valid UTF-8"}
		}
	}
	requestBody, err := json.Marshal(struct {
		Model    string   `json:"model"`
		Input    []string `json:"input"`
		Truncate bool     `json:"truncate"`
	}{Model: model, Input: texts, Truncate: false})
	if err != nil {
		return nil, err
	}
	body, status, err := client.request(ctx, http.MethodPost, "/api/embed", requestBody)
	if err != nil {
		return nil, err
	}
	if status == http.StatusNotFound {
		return nil, &BackendError{
			Kind:    FailureMissingModel,
			Message: fmt.Sprintf("Ollama could not load model %s; install it manually with `ollama pull %s`", model, model),
		}
	}
	if status != http.StatusOK {
		kind := FailureUnavailable
		if status >= 400 && status < 500 {
			kind = FailureInvalidResult
		}
		return nil, &BackendError{Kind: kind, Message: fmt.Sprintf("Ollama embedding request returned HTTP %d", status)}
	}
	var response struct {
		Model      string              `json:"model"`
		Embeddings [][]json.RawMessage `json:"embeddings"`
	}
	if err := decodeOneJSON(body, &response); err != nil {
		return nil, &BackendError{Kind: FailureInvalidResult, Message: "Ollama returned an invalid embedding response", Cause: err}
	}
	if response.Model != model {
		return nil, &BackendError{Kind: FailureInvalidResult, Message: "Ollama embedding response names an unexpected model"}
	}
	if len(response.Embeddings) != len(texts) {
		return nil, &BackendError{Kind: FailureInvalidResult, Message: fmt.Sprintf("Ollama returned %d embeddings; expected %d", len(response.Embeddings), len(texts))}
	}
	vectors := make([][]float64, len(response.Embeddings))
	for index, rawVector := range response.Embeddings {
		vector := make([]float64, len(rawVector))
		for coordinateIndex, rawCoordinate := range rawVector {
			value := strings.TrimSpace(string(rawCoordinate))
			if value == "" || value == "null" || (value[0] != '-' && (value[0] < '0' || value[0] > '9')) {
				return nil, &BackendError{Kind: FailureInvalidResult, Message: fmt.Sprintf("Ollama returned an invalid coordinate in vector %d", index)}
			}
			if err := json.Unmarshal(rawCoordinate, &vector[coordinateIndex]); err != nil || math.IsNaN(vector[coordinateIndex]) || math.IsInf(vector[coordinateIndex], 0) {
				return nil, &BackendError{Kind: FailureInvalidResult, Message: fmt.Sprintf("Ollama returned an invalid coordinate in vector %d", index), Cause: err}
			}
		}
		if err := ValidateVector(vector, client.dimensions); err != nil {
			return nil, &BackendError{Kind: FailureInvalidResult, Message: fmt.Sprintf("Ollama returned an invalid vector at index %d", index), Cause: err}
		}
		vectors[index] = vector
	}
	return vectors, nil
}

func (client *OllamaClient) request(ctx context.Context, method, path string, requestBody []byte) ([]byte, int, error) {
	if len(requestBody) > MaxRequestBytes {
		return nil, 0, &BackendError{Kind: FailureInvalidResult, Message: "Ollama request exceeds the 1 MiB size limit"}
	}
	endpoint := *client.baseURL
	endpoint.Path += path
	var body io.Reader
	if requestBody != nil {
		body = bytes.NewReader(requestBody)
	}
	request, err := http.NewRequestWithContext(ctx, method, endpoint.String(), body)
	if err != nil {
		return nil, 0, &BackendError{Kind: FailureInvalidResult, Message: "could not create Ollama request", Cause: err}
	}
	request.Header.Set("Accept", "application/json")
	if requestBody != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	response, err := client.client.Do(request)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || isTimeout(err) {
			return nil, 0, &BackendError{Kind: FailureTimeout, Message: "Ollama request timed out; check that the service and model are ready", Cause: err}
		}
		return nil, 0, &BackendError{Kind: FailureUnavailable, Message: "cannot reach Ollama on the configured loopback endpoint; start Ollama and retry", Cause: err}
	}
	defer response.Body.Close()
	responseBody, err := io.ReadAll(io.LimitReader(response.Body, MaxResponseBytes+1))
	if err != nil {
		return nil, response.StatusCode, &BackendError{Kind: FailureUnavailable, Message: "could not read the Ollama response", Cause: err}
	}
	if len(responseBody) > MaxResponseBytes {
		return nil, response.StatusCode, &BackendError{Kind: FailureInvalidResult, Message: "Ollama response exceeds the 16 MiB size limit"}
	}
	return responseBody, response.StatusCode, nil
}

func decodeOneJSON(data []byte, target any) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	if err := decoder.Decode(target); err != nil {
		return err
	}
	var extra json.RawMessage
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		if err == nil {
			return errors.New("response contains trailing JSON")
		}
		return err
	}
	return nil
}

func isTimeout(err error) bool {
	var networkError net.Error
	return errors.As(err, &networkError) && networkError.Timeout()
}
