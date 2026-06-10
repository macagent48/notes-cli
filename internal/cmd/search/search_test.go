package search

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/yashvardhanarora/notes-cli/internal/note"
)

func seed(t *testing.T) {
	t.Helper()
	t.Setenv("NOTES_DIR", t.TempDir())
	dir, _ := note.Dir()
	s := note.Open(dir)
	now := time.Now().UTC()
	for _, n := range []*note.Note{
		{Title: "Go Patterns", Tags: []string{"programming"}, Created: now, Updated: now, Body: "Interfaces compose.\n"},
		{Title: "Groceries", Tags: []string{"home"}, Created: now, Updated: now, Body: "milk and EGGS\n"},
	} {
		if _, err := s.Create(n); err != nil {
			t.Fatal(err)
		}
	}
}

func TestSearchMatchesTitleBodyAndTags(t *testing.T) {
	seed(t)
	for query, wantID := range map[string]string{
		"patterns":    "go-patterns", // title, case-insensitive
		"eggs":        "groceries",   // body, case-insensitive
		"programming": "go-patterns", // tag
	} {
		var out bytes.Buffer
		if err := Run([]string{query}, nil, &out); err != nil {
			t.Fatalf("Run(%q): %v", query, err)
		}
		if !strings.Contains(out.String(), wantID) {
			t.Errorf("search %q: missing %s in:\n%s", query, wantID, out.String())
		}
	}
}

func TestSearchNoMatchJSON(t *testing.T) {
	seed(t)
	var out bytes.Buffer
	if err := Run([]string{"zzz-nothing", "--json"}, nil, &out); err != nil {
		t.Fatalf("Run: %v", err)
	}
	var notes []note.Note
	if err := json.Unmarshal(out.Bytes(), &notes); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, out.String())
	}
	if len(notes) != 0 {
		t.Errorf("want no results, got %d", len(notes))
	}
}

func TestSearchRequiresQuery(t *testing.T) {
	t.Setenv("NOTES_DIR", t.TempDir())
	var out bytes.Buffer
	if err := Run(nil, nil, &out); err == nil {
		t.Fatal("want error for missing query")
	}
}
