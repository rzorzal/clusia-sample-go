package shortener

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	ts := httptest.NewServer(NewServer(NewStore()))
	t.Cleanup(ts.Close)
	return ts
}

func postLink(t *testing.T, ts *httptest.Server, body string) (*http.Response, map[string]any) {
	t.Helper()
	res, err := http.Post(ts.URL+"/links", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var out map[string]any
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	return res, out
}

func TestHealth(t *testing.T) {
	ts := newTestServer(t)
	res, err := http.Get(ts.URL + "/health")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", res.StatusCode)
	}
}

func TestCreateGetAndRedirect(t *testing.T) {
	ts := newTestServer(t)
	res, link := postLink(t, ts, `{"url":"https://example.com/docs","slug":"docs"}`)
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("create status = %d (%v)", res.StatusCode, link)
	}
	if res.Header.Get("Location") != "/links/docs" {
		t.Fatalf("Location = %q", res.Header.Get("Location"))
	}

	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	r, err := client.Get(ts.URL + "/r/docs")
	if err != nil {
		t.Fatal(err)
	}
	r.Body.Close()
	if r.StatusCode != http.StatusFound || r.Header.Get("Location") != "https://example.com/docs" {
		t.Fatalf("redirect = %d %q", r.StatusCode, r.Header.Get("Location"))
	}

	g, err := http.Get(ts.URL + "/links/docs")
	if err != nil {
		t.Fatal(err)
	}
	defer g.Body.Close()
	var got Link
	if err := json.NewDecoder(g.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got.Visits != 1 {
		t.Fatalf("visits = %d, want 1", got.Visits)
	}
}

func TestCreateValidation(t *testing.T) {
	ts := newTestServer(t)
	for body, want := range map[string]int{
		`{"url":"ftp://example.com"}`:              http.StatusUnprocessableEntity,
		`{"url":"https://example.com","slug":"a"}`: http.StatusUnprocessableEntity,
		`{"url":"https://example.com","x":1}`:      http.StatusBadRequest,
		`[]`:                                       http.StatusBadRequest,
	} {
		if res, _ := postLink(t, ts, body); res.StatusCode != want {
			t.Errorf("POST %s: status %d, want %d", body, res.StatusCode, want)
		}
	}
	postLink(t, ts, `{"url":"https://example.com","slug":"taken"}`)
	if res, _ := postLink(t, ts, `{"url":"https://other.example","slug":"taken"}`); res.StatusCode != http.StatusConflict {
		t.Errorf("duplicate slug: status %d, want 409", res.StatusCode)
	}
}

func TestMissingLink(t *testing.T) {
	ts := newTestServer(t)
	res, err := http.Get(ts.URL + "/links/nope")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d", res.StatusCode)
	}
}
