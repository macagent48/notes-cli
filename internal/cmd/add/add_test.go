package add

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/yashvardhanarora/notes-cli/internal/note"
)

func TestAddCreatesNote(t *testing.T) {
	t.Setenv("NOTES_DIR", t.TempDir())
	var out bytes.Buffer
	err := Run([]string{"My First Note", "--tags", "go,cli", "--body", "hello body"}, strings.NewReader(""), &out)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if !strings.Contains(out.String(), "my-first-note") {
		t.Errorf("output %q should mention the new id", out.String())
	}

	dir, _ := note.Dir()
	n, err := note.Open(dir).Load("my-first-note")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if n.Title != "My First Note" || n.Body != "hello body\n" {
		t.Errorf("stored note = %+v", n)
	}
	if strings.Join(n.Tags, ",") != "go,cli" {
		t.Errorf("tags = %v", n.Tags)
	}
	if n.Created.IsZero() || n.Updated.IsZero() {
		t.Error("timestamps not set")
	}
}

func TestAddBodyFromStdin(t *testing.T) {
	t.Setenv("NOTES_DIR", t.TempDir())
	var out bytes.Buffer
	err := Run([]string{"Piped"}, strings.NewReader("from stdin\n"), &out)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	dir, _ := note.Dir()
	n, _ := note.Open(dir).Load("piped")
	if n == nil || n.Body != "from stdin\n" {
		t.Errorf("note = %+v", n)
	}
}

func TestAddJSONOutput(t *testing.T) {
	t.Setenv("NOTES_DIR", t.TempDir())
	var out bytes.Buffer
	if err := Run([]string{"JSON Note", "--json"}, strings.NewReader(""), &out); err != nil {
		t.Fatalf("Run: %v", err)
	}
	var got struct {
		ID    string   `json:"id"`
		Title string   `json:"title"`
		Tags  []string `json:"tags"`
	}
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("output not JSON: %v\n%s", err, out.String())
	}
	if got.ID != "json-note" || got.Title != "JSON Note" {
		t.Errorf("got %+v", got)
	}
}

func TestAddRequiresTitle(t *testing.T) {
	t.Setenv("NOTES_DIR", t.TempDir())
	var out bytes.Buffer
	if err := Run(nil, strings.NewReader(""), &out); err == nil {
		t.Fatal("want error for missing title")
	}
}
