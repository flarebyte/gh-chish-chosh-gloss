package semantic

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func ollamaTestServer(t *testing.T, handler http.HandlerFunc) (*httptest.Server, *OllamaClient) {
	t.Helper()
	server := httptest.NewServer(handler)
	client, err := NewOllamaClient(server.URL, time.Second, 2)
	if err != nil {
		server.Close()
		t.Fatal(err)
	}
	t.Cleanup(server.Close)
	return server, client
}

func TestOllamaDigestFindsExactInstalledModel(t *testing.T) {
	_, client := ollamaTestServer(t, func(writer http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodGet || request.URL.Path != "/api/tags" {
			http.NotFound(writer, request)
			return
		}
		fmt.Fprintf(writer, `{"models":[{"name":"nomic-embed-text:latest","digest":"%s"},{"name":"embeddinggemma:300m","digest":"%s"}]}`, testDigest, testDigest)
	})
	digest, err := client.Digest(context.Background(), DefaultModel)
	if err != nil || digest != testDigest {
		t.Fatalf("Digest = %q, %v", digest, err)
	}
}

func TestOllamaDigestMissingModelAndInvalidMetadata(t *testing.T) {
	_, client := ollamaTestServer(t, func(writer http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(writer, `{"models":[]}`)
	})
	_, err := client.Digest(context.Background(), DefaultModel)
	var backendError *BackendError
	if !errors.As(err, &backendError) || backendError.Kind != FailureMissingModel || !strings.Contains(err.Error(), "ollama pull embeddinggemma:300m") {
		t.Fatalf("missing model error = %v", err)
	}

	_, invalidClient := ollamaTestServer(t, func(writer http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(writer, `{"models":[{"name":"embeddinggemma:300m","digest":"short"}]}`)
	})
	_, err = invalidClient.Digest(context.Background(), DefaultModel)
	if !errors.As(err, &backendError) || backendError.Kind != FailureInvalidResult {
		t.Fatalf("invalid digest error = %v", err)
	}
}

func TestOllamaEmbedSendsUntruncatedArrayAndValidatesResponse(t *testing.T) {
	var observed struct {
		Model    string   `json:"model"`
		Input    []string `json:"input"`
		Truncate *bool    `json:"truncate"`
	}
	_, client := ollamaTestServer(t, func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/api/embed" || request.Method != http.MethodPost {
			http.NotFound(writer, request)
			return
		}
		if err := json.NewDecoder(request.Body).Decode(&observed); err != nil {
			t.Errorf("decode request: %v", err)
		}
		fmt.Fprintf(writer, `{"model":"%s","embeddings":[[3,4],[0,1]]}`, DefaultModel)
	})
	vectors, err := client.Embed(context.Background(), DefaultModel, []string{"query text", "document text"})
	if err != nil {
		t.Fatal(err)
	}
	if observed.Model != DefaultModel || observed.Truncate == nil || *observed.Truncate || len(observed.Input) != 2 || observed.Input[0] != "query text" {
		t.Fatalf("embedding request = %+v", observed)
	}
	if len(vectors) != 2 || len(vectors[0]) != 2 || vectors[0][0] != 3 || vectors[1][1] != 1 {
		t.Fatalf("embedding vectors = %#v", vectors)
	}
}

func TestOllamaRejectsMalformedEmbeddingResponses(t *testing.T) {
	for _, response := range []struct {
		body string
		want string
	}{
		{`{`, "invalid embedding response"},
		{`{"model":"embeddinggemma:300m","embeddings":[[1,0]]} {}`, "invalid embedding response"},
		{`{"model":"other","embeddings":[[1,0]]}`, "unexpected model"},
		{`{"model":"embeddinggemma:300m","embeddings":[]}`, "expected 1"},
		{`{"model":"embeddinggemma:300m","embeddings":[[1]]}`, "invalid vector"},
		{`{"model":"embeddinggemma:300m","embeddings":[[null,1]]}`, "invalid coordinate"},
		{`{"model":"embeddinggemma:300m","embeddings":[[1e999,1]]}`, "invalid coordinate"},
		{`{"model":"embeddinggemma:300m","embeddings":[[0,0]]}`, "invalid vector"},
	} {
		t.Run(response.want+response.body[:min(len(response.body), 5)], func(t *testing.T) {
			_, client := ollamaTestServer(t, func(writer http.ResponseWriter, _ *http.Request) {
				writer.WriteHeader(http.StatusOK)
				fmt.Fprint(writer, response.body)
			})
			_, err := client.Embed(context.Background(), DefaultModel, []string{"query"})
			var backendError *BackendError
			if !errors.As(err, &backendError) || backendError.Kind != FailureInvalidResult || !strings.Contains(err.Error(), response.want) {
				t.Fatalf("Embed error = %v; want %q", err, response.want)
			}
		})
	}
}

func TestOllamaTimeoutMissingServiceAndEndpointValidation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		time.Sleep(50 * time.Millisecond)
		fmt.Fprintf(writer, `{"models":[{"name":"embeddinggemma:300m","digest":"%s"}]}`, testDigest)
	}))
	defer server.Close()
	client, err := NewOllamaClient(server.URL, time.Millisecond, 2)
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.Digest(context.Background(), DefaultModel)
	var backendError *BackendError
	if !errors.As(err, &backendError) || backendError.Kind != FailureTimeout {
		t.Fatalf("timeout error = %v", err)
	}

	closed := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	endpoint := closed.URL
	closed.Close()
	client, err = NewOllamaClient(endpoint, time.Second, 2)
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.Digest(context.Background(), DefaultModel)
	if !errors.As(err, &backendError) || backendError.Kind != FailureUnavailable {
		t.Fatalf("unavailable service error = %v", err)
	}

	for _, endpoint := range []string{
		"https://127.0.0.1:11434",
		"http://example.com:11434",
		"http://127.0.0.1:11434/path",
		"http://user:pass@127.0.0.1:11434",
	} {
		if _, err := NewOllamaClient(endpoint, time.Second, 2); err == nil {
			t.Errorf("NewOllamaClient(%q) unexpectedly succeeded", endpoint)
		}
	}
}

func TestOllamaRedirectsAreNotFollowedAndRawBodiesAreNotReported(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path == "/api/tags" {
			writer.Header().Set("Location", "/secret")
			writer.WriteHeader(http.StatusFound)
			fmt.Fprint(writer, "private response detail")
			return
		}
		t.Fatal("redirect was followed")
	}))
	defer server.Close()
	client, err := NewOllamaClient(server.URL, time.Second, 2)
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.Digest(context.Background(), DefaultModel)
	if err == nil || strings.Contains(err.Error(), "private response detail") {
		t.Fatalf("redirect error = %v", err)
	}
}
