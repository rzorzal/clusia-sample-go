package shortener

import (
	"net/http"
	"testing"
)

func TestNormalizeURL(t *testing.T) {
	for in, want := range map[string]string{
		"https://example.com":            "https://example.com/",
		"HTTPS://Example.COM/Path":       "https://example.com/Path",
		"https://example.com:443/a":      "https://example.com/a",
		"http://example.com:80/a":        "http://example.com/a",
		"http://example.com:8080/a":      "http://example.com:8080/a",
		"https://example.com/a?q=1#frag": "https://example.com/a?q=1",
	} {
		got, err := normalizeURL(in)
		if err != nil {
			t.Errorf("normalizeURL(%q): %v", in, err)
			continue
		}
		if got != want {
			t.Errorf("normalizeURL(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestCreateReturnsExistingLink(t *testing.T) {
	ts := newTestServer(t)
	res, first := postLink(t, ts, `{"url":"https://example.com/docs"}`)
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("first create: status %d", res.StatusCode)
	}
	res, again := postLink(t, ts, `{"url":"HTTPS://Example.com:443/docs#intro"}`)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("second create: status %d, want 200", res.StatusCode)
	}
	if again["slug"] != first["slug"] {
		t.Fatalf("slug %v, want the existing %v", again["slug"], first["slug"])
	}
}

func TestCreateWithCustomSlugIsNotDeduplicated(t *testing.T) {
	ts := newTestServer(t)
	postLink(t, ts, `{"url":"https://example.com/docs"}`)
	res, link := postLink(t, ts, `{"url":"https://example.com/docs","slug":"docs"}`)
	if res.StatusCode != http.StatusCreated || link["slug"] != "docs" {
		t.Fatalf("custom slug: status %d, link %v", res.StatusCode, link)
	}
	// The plain URL now resolves to the latest link.
	_, again := postLink(t, ts, `{"url":"https://example.com/docs"}`)
	if again["slug"] != "docs" {
		t.Fatalf("slug %v, want docs", again["slug"])
	}
}
