package show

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
	now := time.Now().UTC()
	_, err := note.Open(dir).Create(&note.Note{
		Title: "Demo Note", Tags: []string{"x"}, Created: now, Updated: now, Body: "the body text\n",
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestShowPlain(t *testing.T) {
	seed(t)
	var out bytes.Buffer
	if err := Run([]string{"demo-note"}, nil, &out); err != nil {
		t.Fatalf("Run: %v", err)
	}
	got := out.String()
	for _, want := range []string{"Demo Note", "the body text", "x"} {
		if !strings.Contains(got, want) {
			t.Errorf("output missing %q:\n%s", want, got)
		}
	}
}

func TestShowJSON(t *testing.T) {
	seed(t)
	var out bytes.Buffer
	if err := Run([]string{"demo-note", "--json"}, nil, &out); err != nil {
		t.Fatalf("Run: %v", err)
	}
	var n note.Note
	if err := json.Unmarshal(out.Bytes(), &n); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, out.String())
	}
	if n.ID != "demo-note" || n.Body != "the body text\n" {
		t.Errorf("got %+v", n)
	}
}

func TestShowUnknownID(t *testing.T) {
	t.Setenv("NOTES_DIR", t.TempDir())
	var out bytes.Buffer
	if err := Run([]string{"nope"}, nil, &out); err == nil {
		t.Fatal("want error for unknown id")
	}
}
