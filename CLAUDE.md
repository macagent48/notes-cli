# CLAUDE.md — `notes`

Project memory for the **notes** tool: a globally-installed, agent-first note tool
shipped as a single static **Go** binary, with a local browser dashboard.

> Drop this file at the root of the `notes` repo (rename to `CLAUDE.md`). It applies
> in addition to any global `~/.claude/CLAUDE.md`.

---

## How I should work here (Fable 5 defaults to nudge)

**Stay quiet between tool calls.** Only write text when you find something, change
direction, or hit a blocker — one sentence each. Don't narrate routine actions
("Now I'll...", "Let me check..."). When a task is done: one or two sentences on
the outcome. Don't recap every file or test — I've been following along.

**Decide the small stuff yourself.** For minor choices (naming, output formatting,
default values, which of two equivalent approaches), pick a reasonable option and
note it rather than asking. Ask first before destructive or hard-to-reverse actions:
deleting notes outside the `rm` path, changing the on-disk note format, `git`
force operations, or publishing a release tag.

**Reach for capability when it fits.** When work fans out across independent items
(many files to read, many tests to run, many candidates to check), delegate to
subagents in parallel rather than iterating serially. When something depends on
current/external information, search rather than answering from memory.

---

## Build discipline

- **Strict TDD.** Write a failing `go test` before every behavior, make it pass,
  refactor, then move on.
- **Commit per slice.** Small, reviewable commits — one logical slice each.
- **Phase order is load-bearing:** finish P1 (core CLI) before P2 (dashboard),
  P2 before P3 (edit-in-browser + mindmap), P3 before P4 (packaging). Don't start
  a later phase until the current one's tests are green.
- **Verify, don't assume.** "Done" means the command/test was actually run and the
  output confirms it — never claim green without running `go test ./...`.

---

## Architecture & constraints

- **Language:** Go, latest stable. Ships as a single self-contained static binary.
- **Runtime deps:** Go standard library only (`net/http`, `flag`, `encoding/json`,
  `embed`, `os`/`io`). **No YAML library** — parse the limited frontmatter subset
  directly. Build/release tooling (GoReleaser) is dev-only, not a runtime dep.
- **Layout:** one package per subcommand; a thin `main()` dispatches via a
  per-command `FlagSet`. Keep packages small and testable.
- **Dashboard assets** (HTML/CSS + `marked.js` + `mermaid.js`) are embedded with
  `//go:embed` and served by `net/http` — must work fully **offline**, no CDN.

## Storage rules

- One markdown file per note: YAML frontmatter (`id`, `title`, `tags[]`, `created`,
  `updated`) + markdown body (may contain mermaid blocks and `[[wiki-links]]`).
- Notes dir resolves from `$NOTES_DIR`; default `$XDG_DATA_HOME/notes`
  (`~/.local/share/notes`). Optional config in `~/.config/notes/`. Single global
  store by design — that's what makes the cross-project mindmap useful.
- **Writes are atomic** (temp file + rename). **IDs are collision-proof**
  (timestamp + short random) so concurrent agents never clobber each other.
- `learning` / `project:x` / `task` are just **tag conventions** — no separate
  schema field.

## Agent-facing CLI contract (don't break it)

- Every read command (`list`, `search`, `show`) supports `--json`.
- `add` prints the new note **id** to stdout and nothing else on success.
- **Stable exit codes:** 0 success; non-zero on error, with the message on stderr.
- `notes --help` and every `notes <cmd> --help` document all commands and flags.

These guarantees are the whole point of the tool — agents depend on them. Treat any
change to output shape, exit codes, or the `add`-prints-id behavior as a breaking
change and confirm before making it.
