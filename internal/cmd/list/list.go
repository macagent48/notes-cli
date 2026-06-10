// Package list implements `notes list`.
package list

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/yashvardhanarora/notes-cli/internal/note"
)

// Run lists notes, newest first. Usage: notes list [--tag t] [--json].
func Run(args []string, _ io.Reader, stdout io.Writer) error {
	fs := flag.NewFlagSet("list", flag.ContinueOnError)
	fs.SetOutput(stdout)
	tag := fs.String("tag", "", "only notes with this tag")
	asJSON := fs.Bool("json", false, "print notes as a JSON array (bodies omitted)")
	fs.Usage = func() {
		fmt.Fprintln(stdout, "Usage: notes list [--tag t] [--json]")
		fmt.Fprintln(stdout, "List all notes, newest first.")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return err
	}

	dir, err := note.Dir()
	if err != nil {
		return err
	}
	notes, err := note.Open(dir).List()
	if err != nil {
		return err
	}
	if *tag != "" {
		var filtered []*note.Note
		for _, n := range notes {
			for _, t := range n.Tags {
				if t == *tag {
					filtered = append(filtered, n)
					break
				}
			}
		}
		notes = filtered
	}

	if *asJSON {
		for _, n := range notes {
			n.Body = ""
		}
		if notes == nil {
			notes = []*note.Note{}
		}
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(notes)
	}
	for _, n := range notes {
		fmt.Fprintf(stdout, "%s\t%s\t%s\n", n.ID, n.Title, strings.Join(n.Tags, ","))
	}
	return nil
}
