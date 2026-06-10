package list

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
		{Title: "Go Patterns", Tags: []string{"go"}, Created: now.Add(-time.Hour), Updated: now, Body: "interfaces\n"},
		{Title: "Shopping", Tags: []string{"home"}, Created: now, Updated: now, Body: "milk\n"},
	} {
		if _, err := s.Create(n); err != nil {
			t.Fatal(err)
		}
	}
}

func TestListAll(t *testing.T) {
	seed(t)
	var out bytes.Buffer
	if err := Run([]string{}, nil, &out); err != nil {
		t.Fatalf("Run: %v", err)
	}
	got := out.String()
	if !strings.Contains(got, "go-patterns") || !strings.Contains(got, "shopping") {
		t.Errorf("output missing notes:\n%s", got)
	}
	// Newest first.
	if strings.Index(got, "shopping") > strings.Index(got, "go-patterns") {
		t.Errorf("not sorted newest first:\n%s", got)
	}
}

func TestListFilterByTag(t *testing.T) {
	seed(t)
	var out bytes.Buffer
	if err := Run([]string{"--tag", "go"}, nil, &out); err != nil {
		t.Fatalf("Run: %v", err)
	}
	got := out.String()
	if !strings.Contains(got, "go-patterns") || strings.Contains(got, "shopping") {
		t.Errorf("tag filter wrong:\n%s", got)
	}
}

func TestListJSON(t *testing.T) {
	seed(t)
	var out bytes.Buffer
	if err := Run([]string{"--json"}, nil, &out); err != nil {
		t.Fatalf("Run: %v", err)
	}
	var notes []note.Note
	if err := json.Unmarshal(out.Bytes(), &notes); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, out.String())
	}
	if len(notes) != 2 {
		t.Fatalf("len = %d, want 2", len(notes))
	}
	if notes[0].ID == "" || notes[0].Title == "" {
		t.Errorf("note missing fields: %+v", notes[0])
	}
	if notes[0].Body != "" {
		t.Errorf("list JSON should omit body, got %q", notes[0].Body)
	}
}

func TestListEmptyDir(t *testing.T) {
	t.Setenv("NOTES_DIR", t.TempDir())
	var out bytes.Buffer
	if err := Run([]string{"--json"}, nil, &out); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if strings.TrimSpace(out.String()) != "[]" {
		t.Errorf("empty list JSON = %q, want []", out.String())
	}
}
