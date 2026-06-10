// Command notes is a fast, file-based markdown notes manager.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/yashvardhanarora/notes-cli/internal/cmd/add"
	"github.com/yashvardhanarora/notes-cli/internal/cmd/dashboard"
	"github.com/yashvardhanarora/notes-cli/internal/cmd/edit"
	"github.com/yashvardhanarora/notes-cli/internal/cmd/list"
	"github.com/yashvardhanarora/notes-cli/internal/cmd/rm"
	"github.com/yashvardhanarora/notes-cli/internal/cmd/search"
	"github.com/yashvardhanarora/notes-cli/internal/cmd/show"
)

// version is overridden at release time via -ldflags "-X main.version=...".
var version = "dev"

const usage = `notes - markdown notes with tags, search and a local dashboard

Usage: notes <command> [arguments]

Commands:
  add <title> [--tags a,b] [--body text] [--json]   create a note (body from stdin if no --body)
  list [--tag t] [--json]                           list notes, newest first
  search <query> [--json]                           full-text search (title, body, tags)
  show <id> [--json]                                print one note
  edit <id> [--title t] [--tags a,b] [--body text] [--json]
                                                    update fields, or open in $EDITOR with no flags
  rm <id> [--json]                                  delete a note
  dashboard [--addr host:port]                      serve the local web dashboard
  version                                           print version

Run 'notes <command> --help' for details on a command.
Notes are stored as markdown files in $NOTES_DIR
(default: $XDG_DATA_HOME/notes or ~/.local/share/notes).
`

func dispatch(args []string, stdin io.Reader, stdout io.Writer) error {
	if len(args) == 0 {
		fmt.Fprint(stdout, usage)
		return nil
	}
	cmd, rest := args[0], args[1:]
	switch cmd {
	case "add":
		return add.Run(rest, stdin, stdout)
	case "list":
		return list.Run(rest, stdin, stdout)
	case "search":
		return search.Run(rest, stdin, stdout)
	case "show":
		return show.Run(rest, stdin, stdout)
	case "edit":
		return edit.Run(rest, stdin, stdout)
	case "rm":
		return rm.Run(rest, stdin, stdout)
	case "dashboard":
		return dashboard.Run(rest, stdin, stdout)
	case "version", "--version", "-v":
		fmt.Fprintf(stdout, "notes %s\n", version)
		return nil
	case "help", "--help", "-h":
		fmt.Fprint(stdout, usage)
		return nil
	default:
		fmt.Fprint(stdout, usage)
		return fmt.Errorf("notes: unknown command %q", cmd)
	}
}

// exitCode maps a dispatch error to a process exit code; --help is success.
func exitCode(err error) int {
	if err == nil || errors.Is(err, flag.ErrHelp) {
		return 0
	}
	return 1
}

func main() {
	err := dispatch(os.Args[1:], os.Stdin, os.Stdout)
	if code := exitCode(err); code != 0 {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(code)
	}
}
