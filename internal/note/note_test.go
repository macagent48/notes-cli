package note

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestFrontmatterRoundTrip(t *testing.T) {
	created := time.Date(2026, 6, 10, 21, 30, 0, 0, time.UTC)
	updated := created.Add(time.Hour)
	n := &Note{
		ID:      "my-note",
		Title:   "My Note: a test",
		Tags:    []string{"go", "cli"},
		Created: created,
		Updated: updated,
		Body:    "Hello **world**.\n\nSecond paragraph.\n",
	}

	data := n.Marshal()
	got, err := Unmarshal("my-note", data)
	if err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if got.Title != n.Title {
		t.Errorf("Title = %q, want %q", got.Title, n.Title)
	}
	if !got.Created.Equal(created) {
		t.Errorf("Created = %v, want %v", got.Created, created)
	}
	if !got.Updated.Equal(updated) {
		t.Errorf("Updated = %v, want %v", got.Updated, updated)
	}
	if strings.Join(got.Tags, ",") != "go,cli" {
		t.Errorf("Tags = %v, want [go cli]", got.Tags)
	}
	if got.Body != n.Body {
		t.Errorf("Body = %q, want %q", got.Body, n.Body)
	}
}

func TestUnmarshalNoTags(t *testing.T) {
	data := []byte("---\ntitle: Plain\ncreated: 2026-06-10T21:30:00Z\nupdated: 2026-06-10T21:30:00Z\ntags: []\n---\n\nbody\n")
	n, err := Unmarshal("plain", data)
	if err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if len(n.Tags) != 0 {
		t.Errorf("Tags = %v, want empty", n.Tags)
	}
}

func TestUnmarshalMissingFrontmatter(t *testing.T) {
	_, err := Unmarshal("bad", []byte("just a body, no frontmatter\n"))
	if err == nil {
		t.Fatal("Unmarshal: want error for missing frontmatter, got nil")
	}
}

func TestSlug(t *testing.T) {
	for in, want := range map[string]string{
		"Hello World":          "hello-world",
		"  Spaces & Symbols! ": "spaces-symbols",
		"already-slugged":      "already-slugged",
		"Ünïcode Ok":           "n-code-ok",
		"":                     "note",
	} {
		if got := Slug(in); got != want {
			t.Errorf("Slug(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestDirResolution(t *testing.T) {
	t.Run("NOTES_DIR wins", func(t *testing.T) {
		t.Setenv("NOTES_DIR", "/tmp/mynotes")
		t.Setenv("XDG_DATA_HOME", "/tmp/xdg")
		dir, err := Dir()
		if err != nil {
			t.Fatal(err)
		}
		if dir != "/tmp/mynotes" {
			t.Errorf("Dir() = %q, want /tmp/mynotes", dir)
		}
	})
	t.Run("XDG_DATA_HOME fallback", func(t *testing.T) {
		t.Setenv("NOTES_DIR", "")
		t.Setenv("XDG_DATA_HOME", "/tmp/xdg")
		dir, err := Dir()
		if err != nil {
			t.Fatal(err)
		}
		if dir != "/tmp/xdg/notes" {
			t.Errorf("Dir() = %q, want /tmp/xdg/notes", dir)
		}
	})
	t.Run("home default", func(t *testing.T) {
		t.Setenv("NOTES_DIR", "")
		t.Setenv("XDG_DATA_HOME", "")
		home, _ := os.UserHomeDir()
		dir, err := Dir()
		if err != nil {
			t.Fatal(err)
		}
		want := filepath.Join(home, ".local", "share", "notes")
		if dir != want {
			t.Errorf("Dir() = %q, want %q", dir, want)
		}
	})
}

func TestStoreSaveLoadListDelete(t *testing.T) {
	s := Open(t.TempDir())
	n := &Note{
		Title:   "First Note",
		Tags:    []string{"a"},
		Created: time.Now().UTC().Truncate(time.Second),
		Updated: time.Now().UTC().Truncate(time.Second),
		Body:    "content\n",
	}
	id, err := s.Create(n)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if id != "first-note" {
		t.Errorf("id = %q, want first-note", id)
	}

	got, err := s.Load(id)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got.Title != "First Note" || got.Body != "content\n" {
		t.Errorf("Load = %+v", got)
	}

	// Second note with same title gets a unique id.
	id2, err := s.Create(&Note{Title: "First Note", Created: n.Created, Updated: n.Updated})
	if err != nil {
		t.Fatalf("Create dup: %v", err)
	}
	if id2 == id {
		t.Errorf("duplicate id %q", id2)
	}

	all, err := s.List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(all) != 2 {
		t.Fatalf("List len = %d, want 2", len(all))
	}

	if err := s.Delete(id2); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := s.Load(id2); err == nil {
		t.Error("Load after Delete: want error")
	}
}

func TestSaveIsAtomic(t *testing.T) {
	dir := t.TempDir()
	s := Open(dir)
	n := &Note{Title: "Atomic", Created: time.Now(), Updated: time.Now(), Body: "v1\n"}
	id, err := s.Create(n)
	if err != nil {
		t.Fatal(err)
	}
	// No temp files left behind after a save.
	n.Body = "v2\n"
	n.ID = id
	if err := s.Save(n); err != nil {
		t.Fatal(err)
	}
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".md") {
			t.Errorf("leftover non-note file %q", e.Name())
		}
	}
	got, _ := s.Load(id)
	if got.Body != "v2\n" {
		t.Errorf("Body = %q, want v2", got.Body)
	}
}
