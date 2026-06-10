package edit

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/yashvardhanarora/notes-cli/internal/note"
)

func seed(t *testing.T) *note.Store {
	t.Helper()
	t.Setenv("NOTES_DIR", t.TempDir())
	dir, _ := note.Dir()
	s := note.Open(dir)
	old := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	if _, err := s.Create(&note.Note{Title: "Original", Tags: []string{"a"}, Created: old, Updated: old, Body: "v1\n"}); err != nil {
		t.Fatal(err)
	}
	return s
}

func TestEditFlagsUpdateFields(t *testing.T) {
	s := seed(t)
	var out bytes.Buffer
	err := Run([]string{"original", "--title", "Renamed", "--tags", "b,c", "--body", "v2"}, nil, &out)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	n, err := s.Load("original")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if n.Title != "Renamed" || n.Body != "v2\n" || strings.Join(n.Tags, ",") != "b,c" {
		t.Errorf("note = %+v", n)
	}
	if !n.Updated.After(n.Created) {
		t.Errorf("updated %v not bumped past created %v", n.Updated, n.Created)
	}
}

func TestEditPartialUpdateKeepsOtherFields(t *testing.T) {
	s := seed(t)
	var out bytes.Buffer
	if err := Run([]string{"original", "--tags", "z"}, nil, &out); err != nil {
		t.Fatalf("Run: %v", err)
	}
	n, _ := s.Load("original")
	if n.Title != "Original" || n.Body != "v1\n" {
		t.Errorf("untouched fields changed: %+v", n)
	}
	if strings.Join(n.Tags, ",") != "z" {
		t.Errorf("tags = %v", n.Tags)
	}
}

func TestEditSpawnsEditorWhenNoFlags(t *testing.T) {
	s := seed(t)
	// Fake editor that appends a line to the file it is given.
	script := filepath.Join(t.TempDir(), "ed.sh")
	if err := os.WriteFile(script, []byte("#!/bin/sh\necho 'appended' >> \"$1\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("EDITOR", script)
	var out bytes.Buffer
	if err := Run([]string{"original"}, nil, &out); err != nil {
		t.Fatalf("Run: %v", err)
	}
	n, err := s.Load("original")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if !strings.Contains(n.Body, "appended") {
		t.Errorf("editor change not persisted, body = %q", n.Body)
	}
}

func TestEditUnknownID(t *testing.T) {
	t.Setenv("NOTES_DIR", t.TempDir())
	var out bytes.Buffer
	if err := Run([]string{"ghost", "--title", "x"}, nil, &out); err == nil {
		t.Fatal("want error for unknown id")
	}
}
