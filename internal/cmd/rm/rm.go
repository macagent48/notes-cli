// Package rm implements `notes rm`.
package rm

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/yashvardhanarora/notes-cli/internal/note"
)

// Run deletes a note. Usage: notes rm <id> [--json].
func Run(args []string, _ io.Reader, stdout io.Writer) error {
	fs := flag.NewFlagSet("rm", flag.ContinueOnError)
	fs.SetOutput(stdout)
	asJSON := fs.Bool("json", false, "print the deleted id as JSON")
	fs.Usage = func() {
		fmt.Fprintln(stdout, "Usage: notes rm <id> [--json]")
		fmt.Fprintln(stdout, "Delete a note by id.")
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
		return fmt.Errorf("rm: missing note id")
	}

	dir, err := note.Dir()
	if err != nil {
		return err
	}
	if err := note.Open(dir).Delete(id); err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("rm: no note %q", id)
		}
		return err
	}
	if *asJSON {
		return json.NewEncoder(stdout).Encode(map[string]string{"deleted": id})
	}
	fmt.Fprintf(stdout, "Deleted %s\n", id)
	return nil
}
