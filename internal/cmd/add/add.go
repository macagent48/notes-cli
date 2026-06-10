// Package add implements `notes add`.
package add

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/yashvardhanarora/notes-cli/internal/note"
)

// Run creates a new note. Usage: notes add <title> [--tags a,b] [--body text] [--json].
// With no --body, the body is read from stdin.
func Run(args []string, stdin io.Reader, stdout io.Writer) error {
	fs := flag.NewFlagSet("add", flag.ContinueOnError)
	fs.SetOutput(stdout)
	tags := fs.String("tags", "", "comma-separated tags")
	body := fs.String("body", "", "note body (default: read from stdin)")
	asJSON := fs.Bool("json", false, "print the created note as JSON")
	fs.Usage = func() {
		fmt.Fprintln(stdout, "Usage: notes add <title> [--tags a,b] [--body text] [--json]")
		fmt.Fprintln(stdout, "Create a new note. Without --body, the body is read from stdin.")
		fs.PrintDefaults()
	}
	// stdlib flag stops at the first positional arg, so accept the title
	// before the flags: notes add My Title --tags a,b
	var title []string
	for len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		title = append(title, args[0])
		args = args[1:]
	}
	if err := fs.Parse(args); err != nil {
		return err
	}
	title = append(title, fs.Args()...)
	if len(title) == 0 {
		fs.Usage()
		return fmt.Errorf("add: missing title")
	}

	b := *body
	if b == "" {
		data, err := io.ReadAll(stdin)
		if err != nil {
			return fmt.Errorf("add: reading stdin: %v", err)
		}
		b = string(data)
	}
	if b != "" && !strings.HasSuffix(b, "\n") {
		b += "\n"
	}

	now := time.Now().UTC().Truncate(time.Second)
	n := &note.Note{
		Title:   strings.Join(title, " "),
		Tags:    splitTags(*tags),
		Created: now,
		Updated: now,
		Body:    b,
	}
	dir, err := note.Dir()
	if err != nil {
		return err
	}
	id, err := note.Open(dir).Create(n)
	if err != nil {
		return err
	}
	if *asJSON {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(n)
	}
	fmt.Fprintf(stdout, "Created %s\n", id)
	return nil
}

func splitTags(s string) []string {
	var tags []string
	for _, t := range strings.Split(s, ",") {
		if t = strings.TrimSpace(t); t != "" {
			tags = append(tags, t)
		}
	}
	return tags
}
