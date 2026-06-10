# notes

A fast, single-binary markdown notes manager with tags, full-text search, and
a local web dashboard — built for humans at the terminal _and_ AI agents via
`--json` output on every command.

- Notes are plain markdown files with a tiny frontmatter header. No database,
  no lock-in — your notes are yours, greppable and syncable.
- `notes dashboard` serves a local web UI (rendering markdown **and mermaid
  diagrams**, with in-browser editing and an auto-generated tag mindmap) that
  works fully offline — all assets are embedded in the binary.
- Pure Go standard library at runtime. One static binary, no dependencies.

## Install

**Homebrew** _(coming soon — tap not yet published)_

```sh
brew install macagent48/tap/notes
```

**curl | sh** (macOS/Linux)

```sh
curl -fsSL https://raw.githubusercontent.com/macagent48/notes-cli/main/install.sh | sh
```

**go install**

```sh
go install github.com/macagent48/notes-cli@latest
# installs as notes-cli; symlink if you prefer the short name:
ln -s "$(go env GOPATH)/bin/notes-cli" "$(go env GOPATH)/bin/notes"
```

**Download a binary** from
[GitHub Releases](https://github.com/macagent48/notes-cli/releases) —
prebuilt for macOS, Linux and Windows (amd64 + arm64). Unpack and put `notes`
on your `PATH`.

## Usage

```sh
notes add "Standup notes" --tags work,daily --body "- shipped the thing"
echo "piped bodies work too" | notes add "From a pipe"

notes list                 # newest first:  id  title  tags
notes list --tag work      # filter by tag
notes search "the thing"   # case-insensitive across titles, bodies, tags
notes show standup-notes   # print one note
notes edit standup-notes   # opens $EDITOR
notes edit standup-notes --tags work --body "rewritten"   # non-interactive
notes rm standup-notes
notes dashboard            # web UI at http://127.0.0.1:8765
```

Run `notes --help` or `notes <command> --help` for all flags.

## For AI agents

Every command takes `--json` and prints machine-readable output, so agents can
use `notes` as a persistent memory store:

```sh
$ notes add "Agent memory" --tags agent --body "fact worth keeping" --json
{
  "id": "agent-memory",
  "title": "Agent memory",
  "tags": ["agent"],
  "created": "2026-06-10T12:00:00Z",
  "updated": "2026-06-10T12:00:00Z",
  "body": "fact worth keeping\n"
}

$ notes search "worth keeping" --json    # → JSON array of matching notes
$ notes list --tag agent --json          # → JSON array (bodies omitted)
$ notes show agent-memory --json         # → one full note
$ notes rm agent-memory --json           # → {"deleted":"agent-memory"}
```

Errors go to stderr with a non-zero exit code; stdout is always clean JSON
when `--json` is given.

## Where notes live

Each note is one markdown file with a small frontmatter header
(`title`, `created`, `updated`, `tags`), named after its slugified title:

```
~/.local/share/notes/standup-notes.md
```

Resolution order: `$NOTES_DIR` if set, else `$XDG_DATA_HOME/notes`, else
`~/.local/share/notes`. Point `NOTES_DIR` at a synced folder (Dropbox,
iCloud, a git repo) to take your notes anywhere.

## Dashboard

```sh
notes dashboard                       # http://127.0.0.1:8765
notes dashboard --addr 0.0.0.0:9000   # custom address
```

List, filter by tag, and search your notes; click one to read it with full
markdown + mermaid rendering; edit it in the browser; or hit **🧠 Mindmap**
for an auto-generated mind map of your notes grouped by tag. Everything is
embedded in the binary — it works with no internet connection.

## Development

```sh
go test ./...    # run the test suite
go build         # build ./notes
goreleaser release --snapshot --clean   # cross-platform release dry-run
```

Releases are cut by pushing a `v*` tag; GitHub Actions runs GoReleaser, which
builds all platforms, uploads archives + checksums, and updates the Homebrew
tap.

## License

[MIT](LICENSE)
