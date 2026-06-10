// Package search implements `notes search`.
package search

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/yashvardhanarora/notes-cli/internal/note"
)

// Run searches notes by case-insensitive substring across title, body and
// tags. Usage: notes search <query> [--json].
func Run(args []string, _ io.Reader, stdout io.Writer) error {
	fs := flag.NewFlagSet("search", flag.ContinueOnError)
	fs.SetOutput(stdout)
	asJSON := fs.Bool("json", false, "print matches as a JSON array")
	fs.Usage = func() {
		fmt.Fprintln(stdout, "Usage: notes search <query> [--json]")
		fmt.Fprintln(stdout, "Case-insensitive substring search across titles, bodies and tags.")
		fs.PrintDefaults()
	}
	var queryWords []string
	for len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		queryWords = append(queryWords, args[0])
		args = args[1:]
	}
	if err := fs.Parse(args); err != nil {
		return err
	}
	queryWords = append(queryWords, fs.Args()...)
	if len(queryWords) == 0 {
		fs.Usage()
		return fmt.Errorf("search: missing query")
	}
	query := strings.ToLower(strings.Join(queryWords, " "))

	dir, err := note.Dir()
	if err != nil {
		return err
	}
	notes, err := note.Open(dir).List()
	if err != nil {
		return err
	}
	matches := []*note.Note{}
	for _, n := range notes {
		haystack := strings.ToLower(n.Title + "\n" + n.Body + "\n" + strings.Join(n.Tags, "\n"))
		if strings.Contains(haystack, query) {
			matches = append(matches, n)
		}
	}

	if *asJSON {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(matches)
	}
	for _, n := range matches {
		fmt.Fprintf(stdout, "%s\t%s\t%s\n", n.ID, n.Title, strings.Join(n.Tags, ","))
	}
	return nil
}
