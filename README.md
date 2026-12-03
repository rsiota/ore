# ore

[![CI](https://github.com/rsiota/ore/actions/workflows/ci.yml/badge.svg)](https://github.com/rsiota/ore/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/rsiota/ore?display_name=tag)](https://github.com/rsiota/ore/releases/latest)
[![Go](https://img.shields.io/badge/go-1.26%2B-blue)](go.mod)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue)](LICENSE)

A keyboard-first **Git archaeology** TUI — explore how code got here, not how to stage the next commit.

Sibling spirit to [creel](https://github.com/rsiota/creel): one fast Go binary, vim-native motions, results-grid thinking, relationship navigation. Read-only by design (for now).

![ore demo](docs/demo.gif)

## Install

macOS (Homebrew):

```sh
brew trust rsiota/tap   # Homebrew 7+: trust the third-party tap
brew install --cask rsiota/tap/ore
```

Windows (Scoop):

```powershell
scoop bucket add rsiota https://github.com/rsiota/scoop-bucket
scoop install ore
```

Go 1.26+:

```sh
go install github.com/rsiota/ore/cmd/ore@latest
```

Prebuilt binaries for macOS, Linux, and Windows are on the
[releases page](https://github.com/rsiota/ore/releases/latest).

From a clone:

```sh
go run ./cmd/ore                                 # current repo
go run ./cmd/ore /path/to/repo
go run ./cmd/ore -C /path/to/repo
```

Requires the system `git` on `PATH`. Releases are cut with GoReleaser; see
[docs/RELEASING.md](docs/RELEASING.md).

**Keys:** `ctrl+p` palette · `alt+b` file tree · `tab` / `shift+tab` cycle panes · `ctrl+h/l` pane left/right · `m` bookmark · `g m` / `ctrl+g` bookmarks · `H` hunks · `W` worktree · `p`/`c`/`u` DAG hops · `+` / `:more` older commits / history / pickaxe · `D` zen/unified diff · `w` wrap · `[`/`]` zen context · `alt+h/l` resize panes · `:` commands · `g r` relations · `?` help · `/` filter · `Enter` open · `b` blame · `f` follow · `F` evolve · `esc` back · `q` quit

**Commit grid:** soft graph · `h`/`l` columns · `o` cycle sort · `/` filters the active column

## Status

Commit grid is columnar (sort + column-scoped `/`). Ex commands (`:blame`, `:history`, `:goto`, …). See [ROADMAP.md](ROADMAP.md).

### Ex commands

| Command | Action |
|---------|--------|
| `:blame <path> [rev]` | Open blame (rev defaults to selection / HEAD) |
| `:couple <seed> <partner>` | Commits where paths co-occur (Often-with drill) |
| `:authors <name> [-- path…]` | Commits by an author (Ownership drill; path defaults to current view) |
| `:pickaxe <text>` / `:S <text>` | Commits that added/removed a string (`git log -S`); matches wash in detail/blame |
| `:G <regexp>` | Commits matching a regexp pickaxe (`git log -G`) |
| `:nohl` | Clear pickaxe match highlighting (keeps the results grid) |
| `:evolve` | Line evolution stack for the selected blame line (`F`) |
| `:history <path>` | Path history with rename follow + “was / moved from” edges |
| `:goto <hash>` | Jump to commit (prefix match) |
| `:branch [name]` | View another branch tip (read-only; no checkout) |
| `:tree` / `:sidebar` | Toggle the file tree sidebar (`alt+b`) |
| `:hunks` | Toggle the bottom hunk list strip |
| `:worktree` / `:wt` | Read-only scan of the working tree (staged, unstaged, untracked) |
| `:more [count]` | Load older commits, history, or pickaxe/couple/authors hits |
| `:bookmark [name]` | Bookmark the current view |
| `:bookmarks [clear]` | Toggle bookmarks panel (or clear all) |
| `:theme [light|dark]` | Switch colour theme (persisted) |
| `:set transparent_background [on|off]` | Leave terminal background unpainted |
| `:session [save|clear]` | Show, save, or clear restored workspace (includes pickaxe / evolve / hunks) |
| `:help` | Open help |
| `:q` | Quit |

## Stack

- Go 1.26+
- [Bubble Tea](https://github.com/charmbracelet/bubbletea) + [Lipgloss](https://github.com/charmbracelet/lipgloss)
- System `git` CLI for log / show / blame / `--follow` / `ls-tree`

## Layout (target)

```
┌─ Sidebar ──────────┬─ Main Grid / View ──────────────────────────────┬─ Detail ─────┐
│  Branches / Tags   │  Commit list  or  File history  or  Blame grid   │  Diff /      │
│  or File tree      │  (tabular, sortable, filterable)                  │  Patch /     │
│  or Search results │                                                  │  Commit msg  │
│                    ├──────────────────────────────────────────────────┤              │
│                    │  Optional: Timeline strip or Hunk list           │              │
└────────────────────┴──────────────────────────────────────────────────┴──────────────┘
```

`alt+b` docks the file tree; `H` docks the hunk strip. Other sidebar slots (branches, authors) come later.

## License

MIT
