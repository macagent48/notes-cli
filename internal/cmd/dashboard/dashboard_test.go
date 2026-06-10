package dashboard

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/yashvardhanarora/notes-cli/internal/note"
)

func newServer(t *testing.T) (*note.Store, *httptest.Server) {
	t.Helper()
	s := note.Open(t.TempDir())
	now := time.Now().UTC()
	for _, n := range []*note.Note{
		{Title: "Go Patterns", Tags: []string{"go"}, Created: now.Add(-time.Hour), Updated: now, Body: "Interfaces compose.\n"},
		{Title: "Diagram", Tags: []string{"viz"}, Created: now, Updated: now, Body: "```mermaid\ngraph TD; A-->B;\n```\n"},
	} {
		if _, err := s.Create(n); err != nil {
			t.Fatal(err)
		}
	}
	ts := httptest.NewServer(Handler(s))
	t.Cleanup(ts.Close)
	return s, ts
}

func getJSON(t *testing.T, url string, v any) {
	t.Helper()
	resp, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET %s: status %d", url, resp.StatusCode)
	}
	if err := json.NewDecoder(resp.Body).Decode(v); err != nil {
		t.Fatalf("GET %s: bad JSON: %v", url, err)
	}
}

func TestAPIListNotes(t *testing.T) {
	_, ts := newServer(t)
	var notes []note.Note
	getJSON(t, ts.URL+"/api/notes", &notes)
	if len(notes) != 2 {
		t.Fatalf("len = %d, want 2", len(notes))
	}
	if notes[0].ID != "diagram" {
		t.Errorf("first note = %s, want diagram (newest first)", notes[0].ID)
	}
}

func TestAPIListFilterAndSearch(t *testing.T) {
	_, ts := newServer(t)
	var notes []note.Note
	getJSON(t, ts.URL+"/api/notes?tag=go", &notes)
	if len(notes) != 1 || notes[0].ID != "go-patterns" {
		t.Errorf("tag filter: %+v", notes)
	}
	getJSON(t, ts.URL+"/api/notes?q=compose", &notes)
	if len(notes) != 1 || notes[0].ID != "go-patterns" {
		t.Errorf("search: %+v", notes)
	}
}

func TestAPIGetNote(t *testing.T) {
	_, ts := newServer(t)
	var n note.Note
	getJSON(t, ts.URL+"/api/notes/diagram", &n)
	if !strings.Contains(n.Body, "mermaid") {
		t.Errorf("body = %q", n.Body)
	}

	resp, _ := http.Get(ts.URL + "/api/notes/missing")
	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("missing note: status %d, want 404", resp.StatusCode)
	}
}

func TestAPIDeleteNote(t *testing.T) {
	s, ts := newServer(t)
	req, _ := http.NewRequest(http.MethodDelete, ts.URL+"/api/notes/diagram", nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("DELETE: status %d", resp.StatusCode)
	}
	if _, err := s.Load("diagram"); err == nil {
		t.Error("note still on disk after DELETE")
	}
}

func TestAPIUpdateNote(t *testing.T) {
	s, ts := newServer(t)
	body := strings.NewReader(`{"title":"Renamed","tags":["x","y"],"body":"new body\n"}`)
	req, _ := http.NewRequest(http.MethodPut, ts.URL+"/api/notes/go-patterns", body)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("PUT: status %d", resp.StatusCode)
	}
	n, err := s.Load("go-patterns")
	if err != nil {
		t.Fatal(err)
	}
	if n.Title != "Renamed" || n.Body != "new body\n" || strings.Join(n.Tags, ",") != "x,y" {
		t.Errorf("note = %+v", n)
	}
	if !n.Updated.After(n.Created) {
		t.Errorf("updated %v not bumped", n.Updated)
	}

	req, _ = http.NewRequest(http.MethodPut, ts.URL+"/api/notes/missing", strings.NewReader(`{"title":"x"}`))
	resp, _ = http.DefaultClient.Do(req)
	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("PUT missing: status %d, want 404", resp.StatusCode)
	}
}

func TestServesEmbeddedUI(t *testing.T) {
	_, ts := newServer(t)
	resp, err := http.Get(ts.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	body := make([]byte, 1024)
	n, _ := resp.Body.Read(body)
	if resp.StatusCode != http.StatusOK || !strings.Contains(strings.ToLower(string(body[:n])), "<!doctype html") {
		t.Errorf("GET /: status %d body %q", resp.StatusCode, body[:n])
	}

	for _, asset := range []string{"/assets/marked.min.js", "/assets/mermaid.min.js"} {
		resp, err := http.Get(ts.URL + asset)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Errorf("GET %s: status %d", asset, resp.StatusCode)
		}
		if ct := resp.Header.Get("Content-Type"); !strings.Contains(ct, "javascript") {
			t.Errorf("GET %s: content-type %q", asset, ct)
		}
	}
}
