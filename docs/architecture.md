# Architecture

## Tech stack

- **Go 1.26+**
- **TUI**: [Bubble Tea](https://github.com/charmbracelet/bubbletea) + [Lipgloss](https://github.com/charmbracelet/lipgloss)
- **Git**: system `git` CLI via `os/exec` (correct blame / `--follow` / rename detection)
- **Config**: `~/.config/ore/config.yaml` (theme; more settings later)

## Layout

```
cmd/ore/           entry point
internal/git/      repository access (CLI wrappers)
internal/ui/       Bubble Tea UI
internal/config/   config directory helpers
internal/session/  per-repo workspace restore
internal/bookmarks/ per-repo named views
internal/version/  ldflags version string
```

## Design notes

- Domain boundary mirrors creel’s `internal/db`: UI talks to `*git.Repo`, never shells out itself.
- Prefer copying creel interaction patterns (registry, palette, session, themes) over a shared module until a second product proves the abstraction.
- Read-only product surface; do not grow write-path features in early waves.
- Navigation stack: **commits → files → history → blame → evolve** (`Enter` / `b` forward; `F` opens the line evolution stack from blame; `l` still opens on files/history/blame; `esc` back). Pickaxe (`:pickaxe` / `:S` / `:G`) opens a content-history results grid and washes matching spans in detail/blame until `:nohl` or leaving pickaxe. History uses `git log --follow --name-status` (`PathCommit` with path-at-rev and rename/copy edges); blame uses `git blame --porcelain`; evolution walks porcelain `previous`; detail uses `Show` / `ShowPath` with the path at the selected revision. One-hop follow remains `f` / `g f`. Rename edges surface as “was X” / “moved from Y” in the history path column, blame status, and line `g r`.
- Commit grid: shared `Grid` widget — cell cursor (`h`/`l`), `o` cycles sort on the focused column, `/` filters that column (frozen until cleared).
- Discoverability: `registry()` drives the `?` help overlay; `/` live-filters the current main grid. Status-bar hints flash the pressed key (cell fg+bold) and briefly show its registry description.
- Relationships: `g r` docks a right-pane explorer (parents/children/files, or blame-line neighbourhood). `l` lazily expands a commit inline; `h` collapses; `Enter` jumps to a commit or file history. Soft DAG hops stay on the grid: `p` first parent, `c` first child, `u` merge-base with the view tip (`g p` / `g c` / `g u` aliases). `c` inverts the loaded log first, then `hash..tip`, then a session-cached `rev-list --children --all` (`Repo.ResetGraph` on refresh). Commit and blame-line views include an **Often with** section of co-changed file hot spots (labelled as a sample); `Enter` on a hot spot opens intersecting commits (`:couple`). An **Ownership** section lists top authors for the same paths (labelled `last N`); `Enter` opens that author's commits (`:authors`). File rows and line Previous/history show rename edges when known.
- Commit log window: default 500 (`git.DefaultLogLimit`). Title/status show `500/N` when capped; `:more` / `+` / `j` at the last row extend the window (history, pickaxe, couple, and authors grow the same way). Pickaxe / couple / authors / history / evolve titles append `N+` when they hit their cap. Extended windows persist in the session snapshot (`log_limit` / `history_limit` / `hit_limit`).
- Detail / blame yank: `Tab` focuses a readonly VIEW browser (creel-inspired chords, not the textarea engine): `hjkl`/`wbe`/`0$`/`gg`/`G`, `f/t`, pane-local `/`, visual `v`/`V`, `y`/`Y`/`yy`/`yw`/`y$` to the system clipboard; reverse block cursor. On blame, `Tab` enters the code column first, then detail; elsewhere `Tab` enters detail (or the hunk strip when `H` is on). `[`/`]` (and `{`/`}`) jump hunk headers in detail yank; with the hunk strip open they also hop from the main grid. `esc` peels visual then returns focus to the main grid. On the main grid without hunk mode, `[`/`]` still adjust zen diff context.
- Hunk list: `H` / `:hunks` docks a bottom strip of `@@` headers for the current detail patch; focus with `Tab`, navigate with `j/k`, `Enter` jumps the detail viewport.
- Worktree scan: `W` / `:worktree` opens a read-only file grid of staged, unstaged, and untracked paths (`git status` + `numstat` against `HEAD`). The detail pane loads one path's patch at a time (`git diff HEAD -- path`, or `--no-index` for untracked) and caps the read. Status is two characters, index then worktree (`·` is the clean side). `Enter` opens history and `b` blames at `HEAD` (renames use the pre-change name; untracked files have neither). `Esc` returns to the previous view. No stage, discard, or commit.
- Ex commands: `:` opens a vim-style prompt; `exCommands()` drives dispatch and the help Commands list (`:blame`, `:history`, `:goto`, `:theme`, `:session`, …).
- Themes: `light` (default) and `dark` palettes via `applyTheme`; `:theme` switches live and writes `theme:` to config. View paints theme `bg` so light stays readable on dark terminals; `:set transparent_background on` skips that paint so the terminal’s own background / transparency shows through.
- Session restore: quit / `:q` writes `~/.config/ore/sessions/<repo>.json` (view tip, main pane, commit, path, blame line, pickaxe/couple/authors query, evolve origin + step, hunk strip, file tree open/width/path, diff chrome, `:more` window sizes, left/right split width). Reopen restores asynchronously after the commit log loads (re-runs pickaxe-family searches at the saved hit limit; evolve replays blame then `F`; tree reloads at the viewed tip). `:session clear` drops it. Bookmarks reuse the same snapshot.
- Pane split: `alt+h/l` (or `ctrl+alt+…`) nudges the focused seam by 3 cells, same keys as creel; drag a shared border to resize. With the sidebar closed, width is the main pane (`main_pane_width`), clamped so the left pane stays ≥40 and the right ≥24. Sidebar focus (or the tree|main border) resizes the tree column.
- Sidebar: `alt+b` / `:tree` docks a lazy file tree (`git ls-tree` at the viewed tip). `j/k` move, `l`/`Enter` expand or open history, `b` blames at that rev, `h` collapses / walks to the parent, `/` filters paths (`git ls-tree -r`). Session restore keeps open + width + selected path.
- Pane focus: `Tab` / `Shift+Tab` cycle tree → main → hunks → blame yank → detail / explorer. `ctrl+h` / `ctrl+l` hop columns (tree | main | detail), same spatial model as creel; hunks and blame yank stay in the centre column.
- Bookmarks: per-repo named views in `~/.config/ore/bookmarks/` (creel-style fuzzy popup). `m` / `:bookmark [name]` saves the current session snapshot; `g m` / `ctrl+g` / `:bookmarks` opens the panel; Enter jumps via the same restore path as sessions; `d` deletes.
