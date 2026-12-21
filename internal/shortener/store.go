// Package shortener stores short links and serves them over HTTP.
package shortener

import (
	"crypto/rand"
	"errors"
	"math/big"
	"sync"
	"time"
)

// ErrSlugTaken is returned when a custom slug is already in use.
var ErrSlugTaken = errors.New("slug already in use")

// Link is a short link.
type Link struct {
	Slug      string    `json:"slug"`
	URL       string    `json:"url"`
	CreatedAt time.Time `json:"created_at"`
	Visits    int64     `json:"visits"`
}

// Store keeps links in memory. It is safe for concurrent use.
type Store struct {
	mu    sync.RWMutex
	links map[string]*Link
	now   func() time.Time
}

// NewStore returns an empty store.
func NewStore() *Store {
	return &Store{links: make(map[string]*Link), now: time.Now}
}

const alphabet = "abcdefghijkmnopqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ23456789"

func randomSlug(n int) (string, error) {
	b := make([]byte, n)
	max := big.NewInt(int64(len(alphabet)))
	for i := range b {
		v, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}
		b[i] = alphabet[v.Int64()]
	}
	return string(b), nil
}

// Create stores a link for url. With an empty slug a random one is picked.
func (s *Store) Create(url, slug string) (Link, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if slug != "" {
		if _, ok := s.links[slug]; ok {
			return Link{}, ErrSlugTaken
		}
	} else {
		for {
			candidate, err := randomSlug(7)
			if err != nil {
				return Link{}, err
			}
			if _, ok := s.links[candidate]; !ok {
				slug = candidate
				break
			}
		}
	}
	l := &Link{Slug: slug, URL: url, CreatedAt: s.now().UTC()}
	s.links[slug] = l
	return *l, nil
}

// Get returns the link for slug.
func (s *Store) Get(slug string) (Link, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	l, ok := s.links[slug]
	if !ok {
		return Link{}, false
	}
	return *l, true
}

// Visit counts a visit to slug and returns its link.
func (s *Store) Visit(slug string) (Link, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	l, ok := s.links[slug]
	if !ok {
		return Link{}, false
	}
	l.Visits++
	return *l, true
}
