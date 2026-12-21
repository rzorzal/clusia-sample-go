package shortener

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"sync"
)

// normalizeURL returns the form of raw used to spot duplicate links:
// lower-case scheme and host, no default port, no fragment, "/" for an
// empty path. raw must already have passed validateURL.
func normalizeURL(raw string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return "", err
	}
	u.Scheme = strings.ToLower(u.Scheme)
	host, port, hasPort := strings.Cut(u.Host, ":")
	host = strings.ToLower(host)
	if hasPort {
		n, err := strconv.Atoi(port)
		if err != nil {
			return "", fmt.Errorf("port %q: %w", port, err)
		}
		isDefault := (u.Scheme == "http" && n == 80) || (u.Scheme == "https" && n == 443)
		if !isDefault {
			host += ":" + strconv.Itoa(n)
		}
	}
	u.Host = host
	u.Fragment = ""
	u.RawFragment = ""
	if u.Path == "" {
		u.Path = "/"
	}
	return u.String(), nil
}

// linkIndex maps a normalized URL to the slug of its latest link.
type linkIndex struct {
	mu    sync.Mutex
	slugs map[string]string
}

func newLinkIndex() linkIndex {
	return linkIndex{slugs: make(map[string]string)}
}

func (ix linkIndex) lookup(key string) (string, bool) {
	ix.mu.Lock()
	defer ix.mu.Unlock()
	slug, ok := ix.slugs[key]
	return slug, ok
}

func (ix linkIndex) remember(key, slug string) {
	ix.mu.Lock()
	defer ix.mu.Unlock()
	ix.slugs[key] = slug
}
