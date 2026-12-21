package shortener

import (
	"errors"
	"testing"
)

func TestCreateRandomSlug(t *testing.T) {
	s := NewStore()
	l, err := s.Create("https://example.com", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(l.Slug) != 7 {
		t.Fatalf("slug %q: want 7 characters", l.Slug)
	}
	got, ok := s.Get(l.Slug)
	if !ok || got.URL != "https://example.com" {
		t.Fatalf("Get(%q) = %+v, %v", l.Slug, got, ok)
	}
}

func TestCreateCustomSlugConflict(t *testing.T) {
	s := NewStore()
	if _, err := s.Create("https://a.example", "docs"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Create("https://b.example", "docs"); !errors.Is(err, ErrSlugTaken) {
		t.Fatalf("err = %v, want ErrSlugTaken", err)
	}
}

func TestVisitCounts(t *testing.T) {
	s := NewStore()
	l, _ := s.Create("https://example.com", "x1y")
	s.Visit(l.Slug)
	got, _ := s.Visit(l.Slug)
	if got.Visits != 2 {
		t.Fatalf("visits = %d, want 2", got.Visits)
	}
	if _, ok := s.Visit("missing"); ok {
		t.Fatal("visit of a missing slug succeeded")
	}
}

func TestValidateURL(t *testing.T) {
	for _, tc := range []struct {
		url string
		ok  bool
	}{
		{"https://example.com/a?b=c", true},
		{"HTTP://Example.com", true},
		{"", false},
		{"ftp://example.com", false},
		{"https://", false},
		{"not a url", false},
	} {
		if err := validateURL(tc.url); (err == nil) != tc.ok {
			t.Errorf("validateURL(%q) = %v, want ok=%v", tc.url, err, tc.ok)
		}
	}
}
