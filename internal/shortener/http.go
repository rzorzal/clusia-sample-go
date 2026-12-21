package shortener

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"strings"
)

const maxBodyBytes = 16 << 10

var slugPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{3,32}$`)

// Server is the HTTP API of the shortener.
type Server struct {
	store *Store
	index linkIndex
	mux   *http.ServeMux
}

// NewServer returns the API for store.
func NewServer(store *Store) *Server {
	s := &Server{store: store, index: newLinkIndex(), mux: http.NewServeMux()}
	s.mux.HandleFunc("GET /health", s.health)
	s.mux.HandleFunc("POST /links", s.createLink)
	s.mux.HandleFunc("GET /links/{slug}", s.getLink)
	s.mux.HandleFunc("GET /r/{slug}", s.redirect)
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}

type createLinkRequest struct {
	URL  string `json:"url"`
	Slug string `json:"slug,omitempty"`
}

func (s *Server) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) createLink(w http.ResponseWriter, r *http.Request) {
	var req createLinkRequest
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "body must be a JSON object with a url")
		return
	}
	if err := validateURL(req.URL); err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if req.Slug != "" && !slugPattern.MatchString(req.Slug) {
		writeError(w, http.StatusUnprocessableEntity, "slug must be 3-32 letters, digits, '-' or '_'")
		return
	}
	key, err := normalizeURL(req.URL)
	if err != nil {
		log.Printf("normalize %q: %v", req.URL, err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	// Without a custom slug, a URL that was already shortened gets its
	// existing link back instead of a new one.
	if req.Slug == "" {
		if link, ok := s.existingLink(key); ok {
			s.index.remember(key, link.Slug)
			w.Header().Set("Location", "/links/"+link.Slug)
			writeJSON(w, http.StatusOK, link)
			return
		}
	}

	link, err := s.store.Create(req.URL, req.Slug)
	switch {
	case errors.Is(err, ErrSlugTaken):
		writeError(w, http.StatusConflict, err.Error())
		return
	case err != nil:
		log.Printf("create link: %v", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	s.index.remember(key, link.Slug)
	w.Header().Set("Location", "/links/"+link.Slug)
	writeJSON(w, http.StatusCreated, link)
}

func (s *Server) existingLink(key string) (Link, bool) {
	slug, ok := s.index.lookup(key)
	if !ok {
		return Link{}, false
	}
	return s.store.Get(slug)
}

func (s *Server) getLink(w http.ResponseWriter, r *http.Request) {
	link, ok := s.store.Get(r.PathValue("slug"))
	if !ok {
		writeError(w, http.StatusNotFound, "link not found")
		return
	}
	writeJSON(w, http.StatusOK, link)
}

func (s *Server) redirect(w http.ResponseWriter, r *http.Request) {
	link, ok := s.store.Visit(r.PathValue("slug"))
	if !ok {
		writeError(w, http.StatusNotFound, "link not found")
		return
	}
	http.Redirect(w, r, link.URL, http.StatusFound)
}

func validateURL(raw string) error {
	if raw == "" {
		return errors.New("url is required")
	}
	if len(raw) > 2048 {
		return errors.New("url is longer than 2048 characters")
	}
	u, err := url.Parse(raw)
	if err != nil {
		return errors.New("url is not valid")
	}
	if scheme := strings.ToLower(u.Scheme); scheme != "http" && scheme != "https" {
		return errors.New("url must be http or https")
	}
	if u.Hostname() == "" {
		return errors.New("url must have a host")
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("write response: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
