// Package note implements the on-disk note model: markdown files with a
// limited YAML-like frontmatter (title, created, updated, tags) stored one
// per file in a flat directory.
package note

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Note is a single markdown note.
type Note struct {
	ID      string    `json:"id"`
	Title   string    `json:"title"`
	Tags    []string  `json:"tags"`
	Created time.Time `json:"created"`
	Updated time.Time `json:"updated"`
	Body    string    `json:"body,omitempty"`
}

// Marshal renders the note as markdown with frontmatter.
func (n *Note) Marshal() []byte {
	var b bytes.Buffer
	b.WriteString("---\n")
	fmt.Fprintf(&b, "title: %s\n", n.Title)
	fmt.Fprintf(&b, "created: %s\n", n.Created.UTC().Format(time.RFC3339))
	fmt.Fprintf(&b, "updated: %s\n", n.Updated.UTC().Format(time.RFC3339))
	fmt.Fprintf(&b, "tags: [%s]\n", strings.Join(n.Tags, ", "))
	b.WriteString("---\n\n")
	b.WriteString(n.Body)
	return b.Bytes()
}

// Unmarshal parses a note file. The frontmatter must be the first thing in
// the file, delimited by "---" lines.
func Unmarshal(id string, data []byte) (*Note, error) {
	s := string(data)
	if !strings.HasPrefix(s, "---\n") {
		return nil, fmt.Errorf("note %s: missing frontmatter", id)
	}
	rest := s[len("---\n"):]
	end := strings.Index(rest, "\n---\n")
	if end < 0 {
		return nil, fmt.Errorf("note %s: unterminated frontmatter", id)
	}
	header, body := rest[:end], rest[end+len("\n---\n"):]
	body = strings.TrimPrefix(body, "\n")

	n := &Note{ID: id, Body: body}
	for _, line := range strings.Split(header, "\n") {
		key, val, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		val = strings.TrimSpace(val)
		switch strings.TrimSpace(key) {
		case "title":
			n.Title = val
		case "created":
			t, err := time.Parse(time.RFC3339, val)
			if err != nil {
				return nil, fmt.Errorf("note %s: bad created time: %v", id, err)
			}
			n.Created = t
		case "updated":
			t, err := time.Parse(time.RFC3339, val)
			if err != nil {
				return nil, fmt.Errorf("note %s: bad updated time: %v", id, err)
			}
			n.Updated = t
		case "tags":
			val = strings.TrimPrefix(val, "[")
			val = strings.TrimSuffix(val, "]")
			for _, tag := range strings.Split(val, ",") {
				if tag = strings.TrimSpace(tag); tag != "" {
					n.Tags = append(n.Tags, tag)
				}
			}
		}
	}
	return n, nil
}

// Slug converts a title to a filesystem-safe id: lowercase ASCII letters,
// digits and hyphens. Empty titles yield "note".
func Slug(title string) string {
	var b strings.Builder
	prevHyphen := true // suppress leading hyphen
	for _, r := range strings.ToLower(title) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
			prevHyphen = false
		default:
			if !prevHyphen {
				b.WriteByte('-')
				prevHyphen = true
			}
		}
	}
	s := strings.TrimSuffix(b.String(), "-")
	if s == "" {
		return "note"
	}
	return s
}

// Dir resolves the notes directory: $NOTES_DIR, then $XDG_DATA_HOME/notes,
// then ~/.local/share/notes.
func Dir() (string, error) {
	if d := os.Getenv("NOTES_DIR"); d != "" {
		return d, nil
	}
	if x := os.Getenv("XDG_DATA_HOME"); x != "" {
		return filepath.Join(x, "notes"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolving notes dir: %v", err)
	}
	return filepath.Join(home, ".local", "share", "notes"), nil
}

// Store reads and writes notes in a directory.
type Store struct {
	dir string
}

// Open returns a Store rooted at dir. The directory is created on first write.
func Open(dir string) *Store {
	return &Store{dir: dir}
}

func (s *Store) path(id string) string {
	return filepath.Join(s.dir, id+".md")
}

// Create assigns the note a unique slug id derived from its title, writes it,
// and returns the id.
func (s *Store) Create(n *Note) (string, error) {
	base := Slug(n.Title)
	id := base
	for i := 2; ; i++ {
		if _, err := os.Stat(s.path(id)); os.IsNotExist(err) {
			break
		}
		id = fmt.Sprintf("%s-%d", base, i)
	}
	n.ID = id
	if err := s.Save(n); err != nil {
		return "", err
	}
	return id, nil
}

// Save writes the note atomically: to a temp file in the same directory,
// then renamed into place.
func (s *Store) Save(n *Note) error {
	if err := os.MkdirAll(s.dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(s.dir, ".tmp-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(n.Marshal()); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), s.path(n.ID))
}

// Load reads one note by id.
func (s *Store) Load(id string) (*Note, error) {
	data, err := os.ReadFile(s.path(id))
	if err != nil {
		return nil, err
	}
	return Unmarshal(id, data)
}

// List returns all notes sorted by created time, newest first.
func (s *Store) List() ([]*Note, error) {
	entries, err := os.ReadDir(s.dir)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var notes []*Note
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		n, err := s.Load(strings.TrimSuffix(e.Name(), ".md"))
		if err != nil {
			return nil, err
		}
		notes = append(notes, n)
	}
	sort.Slice(notes, func(i, j int) bool { return notes[i].Created.After(notes[j].Created) })
	return notes, nil
}

// Delete removes a note by id.
func (s *Store) Delete(id string) error {
	return os.Remove(s.path(id))
}
