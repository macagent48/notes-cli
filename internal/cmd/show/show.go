// Package show implements `notes show`.
package show

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/yashvardhanarora/notes-cli/internal/note"
)

// Run prints one note. Usage: notes show <id> [--json].
func Run(args []string, _ io.Reader, stdout io.Writer) error {
	fs := flag.NewFlagSet("show", flag.ContinueOnError)
	fs.SetOutput(stdout)
	asJSON := fs.Bool("json", false, "print the note as JSON")
	fs.Usage = func() {
		fmt.Fprintln(stdout, "Usage: notes show <id> [--json]")
		fmt.Fprintln(stdout, "Print a note's title, tags, dates and body.")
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
		return fmt.Errorf("show: missing note id")
	}

	dir, err := note.Dir()
	if err != nil {
		return err
	}
	n, err := note.Open(dir).Load(id)
	if err != nil {
		return fmt.Errorf("show: no note %q", id)
	}

	if *asJSON {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(n)
	}
	fmt.Fprintf(stdout, "# %s\n", n.Title)
	if len(n.Tags) > 0 {
		fmt.Fprintf(stdout, "Tags: %s\n", strings.Join(n.Tags, ", "))
	}
	fmt.Fprintf(stdout, "Created: %s  Updated: %s\n\n", n.Created.Format(time.RFC3339), n.Updated.Format(time.RFC3339))
	fmt.Fprint(stdout, n.Body)
	return nil
}
