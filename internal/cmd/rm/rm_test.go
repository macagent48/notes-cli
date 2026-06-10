package rm

import (
	"bytes"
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
	now := time.Now().UTC()
	if _, err := s.Create(&note.Note{Title: "Doomed", Created: now, Updated: now}); err != nil {
		t.Fatal(err)
	}
	return s
}

func TestRmDeletes(t *testing.T) {
	s := seed(t)
	var out bytes.Buffer
	if err := Run([]string{"doomed"}, nil, &out); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if !strings.Contains(out.String(), "doomed") {
		t.Errorf("output = %q", out.String())
	}
	if _, err := s.Load("doomed"); err == nil {
		t.Error("note still exists after rm")
	}
}

func TestRmJSON(t *testing.T) {
	seed(t)
	var out bytes.Buffer
	if err := Run([]string{"doomed", "--json"}, nil, &out); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if !strings.Contains(out.String(), `"deleted"`) {
		t.Errorf("JSON output = %q", out.String())
	}
}

func TestRmUnknownID(t *testing.T) {
	t.Setenv("NOTES_DIR", t.TempDir())
	var out bytes.Buffer
	if err := Run([]string{"ghost"}, nil, &out); err == nil {
		t.Fatal("want error for unknown id")
	}
}
