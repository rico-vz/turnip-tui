package turnipexchange

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestFetchIslandsSuccessAndRequestShape(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("expected POST, got %s", r.Method)
		}
		if got := r.Header.Get("Accept"); got != "application/json" {
			t.Fatalf("expected Accept application/json, got %q", got)
		}
		if got := r.Header.Get("Content-Type"); got != "application/json" {
			t.Fatalf("expected Content-Type application/json, got %q", got)
		}

		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("read body: %v", err)
		}
		const expected = `{"islander":"neither","category":"turnips"}`
		if string(body) != expected {
			t.Fatalf("unexpected request body: got %s", string(body))
		}

		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"success":true,"message":"ok","islands":[{"name":"A","turnipPrice":600}]}`))
	}))
	defer server.Close()

	client := NewClient(5*time.Second, server.URL)
	islands, err := client.FetchIslands(context.Background())
	if err != nil {
		t.Fatalf("FetchIslands returned error: %v", err)
	}
	if len(islands) != 1 {
		t.Fatalf("expected one island, got %d", len(islands))
	}
	if islands[0].Name != "A" {
		t.Fatalf("expected island A, got %q", islands[0].Name)
	}
}

func TestFetchIslandsNon200(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte(`rate-limited`))
	}))
	defer server.Close()

	client := NewClient(5*time.Second, server.URL)
	_, err := client.FetchIslands(context.Background())
	if err == nil {
		t.Fatalf("expected error for non-200 response")
	}
	if !strings.Contains(err.Error(), "unexpected status 429") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestFetchIslandsSuccessFalse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"success":false,"message":"nope","islands":[]}`))
	}))
	defer server.Close()

	client := NewClient(5*time.Second, server.URL)
	_, err := client.FetchIslands(context.Background())
	if err == nil {
		t.Fatalf("expected error when success=false")
	}
	if !strings.Contains(err.Error(), "success=false") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestFetchIslandsMalformedJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{invalid`))
	}))
	defer server.Close()

	client := NewClient(5*time.Second, server.URL)
	_, err := client.FetchIslands(context.Background())
	if err == nil {
		t.Fatalf("expected decode error for malformed JSON")
	}
	if !strings.Contains(err.Error(), "decode response") {
		t.Fatalf("unexpected error: %v", err)
	}
}
