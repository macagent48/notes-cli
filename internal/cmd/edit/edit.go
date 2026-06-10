// Package edit implements `notes edit`.
package edit

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/yashvardhanarora/notes-cli/internal/note"
)

// Run edits a note. With --title/--tags/--body it updates fields in place;
// with no flags it opens the note file in $EDITOR.
// Usage: notes edit <id> [--title t] [--tags a,b] [--body text] [--json].
func Run(args []string, _ io.Reader, stdout io.Writer) error {
	fs := flag.NewFlagSet("edit", flag.ContinueOnError)
	fs.SetOutput(stdout)
	title := fs.String("title", "", "new title")
	tags := fs.String("tags", "", "new comma-separated tags (replaces existing)")
	body := fs.String("body", "", "new body (replaces existing)")
	asJSON := fs.Bool("json", false, "print the updated note as JSON")
	fs.Usage = func() {
		fmt.Fprintln(stdout, "Usage: notes edit <id> [--title t] [--tags a,b] [--body text] [--json]")
		fmt.Fprintln(stdout, "Update fields non-interactively, or open the note in $EDITOR when no field flags are given.")
		fs.PrintDefaults()
	}
	var id string
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		id, args = args[0], args[1:]
	}
	if err := fs.Parse(args); err != nil {
		return err
	}
	if id == "" && fs.NArg() > 0 {
		id = fs.Arg(0)
	}
	if id == "" {
		fs.Usage()
		return fmt.Errorf("edit: missing note id")
	}

	dir, err := note.Dir()
	if err != nil {
		return err
	}
	s := note.Open(dir)
	n, err := s.Load(id)
	if err != nil {
		return fmt.Errorf("edit: no note %q", id)
	}

	setTitle, setTags, setBody := false, false, false
	fs.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "title":
			setTitle = true
		case "tags":
			setTags = true
		case "body":
			setBody = true
		}
	})

	if !setTitle && !setTags && !setBody {
		if err := runEditor(filepath.Join(dir, id+".md")); err != nil {
			return err
		}
		// Re-read what the editor wrote, bump updated, and re-save so the
		// frontmatter stays consistent.
		n, err = s.Load(id)
		if err != nil {
			return fmt.Errorf("edit: note unreadable after editing: %v", err)
		}
	} else {
		if setTitle {
			n.Title = *title
		}
		if setTags {
			var list []string
			for _, t := range strings.Split(*tags, ",") {
				if t = strings.TrimSpace(t); t != "" {
					list = append(list, t)
				}
			}
			n.Tags = list
		}
		if setBody {
			b := *body
			if b != "" && !strings.HasSuffix(b, "\n") {
				b += "\n"
			}
			n.Body = b
		}
	}

	n.Updated = time.Now().UTC().Truncate(time.Second)
	if err := s.Save(n); err != nil {
		return err
	}
	if *asJSON {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(n)
	}
	fmt.Fprintf(stdout, "Updated %s\n", id)
	return nil
}

func runEditor(path string) error {
	editor := os.Getenv("EDITOR")
	if editor == "" {
		editor = "vi"
	}
	parts := strings.Fields(editor)
	cmd := exec.Command(parts[0], append(parts[1:], path)...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
