package webfetch

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestFetchRejectsBadURL(t *testing.T) {
	_, err := Fetch(context.Background(), nil, "u1", "not-a-url", EngineBasic)
	if err == nil {
		t.Fatal("expected error for invalid url")
	}
}

func TestFetchRejectsUnknownEngine(t *testing.T) {
	_, err := Fetch(context.Background(), nil, "u1", "https://example.com", "selenium")
	if err == nil {
		t.Fatal("expected error for unknown engine")
	}
}

func TestFetchCrawl4AIRequiresEnv(t *testing.T) {
	t.Setenv(EnvCrawl4AIURL, "")
	_, err := Fetch(context.Background(), nil, "u1", "https://example.com", EngineCrawl4AI)
	if err == nil || !strings.Contains(err.Error(), EnvCrawl4AIURL) {
		t.Fatalf("expected missing %s error, got %v", EnvCrawl4AIURL, err)
	}
}

func TestFetchCrawl4AIFromStub(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/fetch" || r.Method != http.MethodPost {
			http.NotFound(w, r)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]string{
			"markdown": "# Hello\nfrom stub",
			"title":    "Stub Page",
		})
	}))
	t.Cleanup(srv.Close)
	t.Setenv(EnvCrawl4AIURL, srv.URL)

	r, err := Fetch(context.Background(), nil, "u1", "https://example.com/page", EngineCrawl4AI)
	if err != nil {
		t.Fatal(err)
	}
	if r.Engine != EngineCrawl4AI || r.FileType != "md" {
		t.Fatalf("unexpected result meta: %+v", r)
	}
	if !strings.Contains(string(r.Content), "from stub") {
		t.Fatalf("unexpected content: %s", r.Content)
	}
	if r.NameHint != "Stub Page" {
		t.Fatalf("name hint: %q", r.NameHint)
	}
}
