package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/rsiota/ore/internal/git"
)

func TestWorktreeMoveAndBack(t *testing.T) {
	m := Model{
		main:        MainWorktree,
		workFrom:    MainCommits,
		focus:       FocusMain,
		workSortCol: -1,
		workCol:     fileColPath,
		work: []git.FileChange{
			{Path: "a.go", Status: "·M", Additions: 2, Deletions: 1},
			{Path: "b.go", Status: "??", Additions: -1, Deletions: -1},
		},
	}
	next, _ := m.handleKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	mm := next.(Model)
	if mm.workCursor != 1 {
		t.Fatalf("cursor = %d, want 1", mm.workCursor)
	}
	if f, ok := mm.selectedWork(); !ok || f.Path != "b.go" {
		t.Fatalf("selected = %+v ok=%v", f, ok)
	}
	next, _ = mm.handleKey(tea.KeyMsg{Type: tea.KeyEsc})
	mm = next.(Model)
	if mm.main != MainCommits {
		t.Fatalf("main = %d, want commits", mm.main)
	}
}

func TestWorktreeUntrackedHasNoHistory(t *testing.T) {
	m := Model{
		main:        MainWorktree,
		workFrom:    MainFiles,
		focus:       FocusMain,
		workSortCol: -1,
		work: []git.FileChange{
			{Path: "new.go", Status: "??", Additions: -1, Deletions: -1},
		},
	}
	next, cmd := m.handleKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'b'}})
	mm := next.(Model)
	if cmd != nil || mm.main != MainWorktree {
		t.Fatalf("blame on untracked: main=%d cmd=%v", mm.main, cmd != nil)
	}
	if mm.status != "untracked · no blame" {
		t.Fatalf("status = %q", mm.status)
	}
	next, cmd = mm.handleKey(tea.KeyMsg{Type: tea.KeyEnter})
	mm = next.(Model)
	if cmd != nil || mm.main != MainWorktree {
		t.Fatalf("history on untracked: main=%d cmd=%v", mm.main, cmd != nil)
	}
	if mm.status != "untracked · no history yet" {
		t.Fatalf("status = %q", mm.status)
	}
	next, _ = mm.handleKey(tea.KeyMsg{Type: tea.KeyEsc})
	mm = next.(Model)
	if mm.main != MainFiles {
		t.Fatalf("esc should return to files, main=%d", mm.main)
	}
}

func TestWorktreeHistoryUsesOldPath(t *testing.T) {
	m := Model{
		main:        MainWorktree,
		focus:       FocusMain,
		workSortCol: -1,
		work: []git.FileChange{
			{Path: "new.go", OldPath: "old.go", Status: "R·"},
		},
	}
	next, cmd := m.handleKey(tea.KeyMsg{Type: tea.KeyEnter})
	mm := next.(Model)
	if cmd == nil {
		t.Fatal("expected history load")
	}
	if mm.historyPath != "old.go" {
		t.Fatalf("history path = %q, want old.go", mm.historyPath)
	}
	if mm.historyFrom != MainWorktree {
		t.Fatalf("historyFrom = %d, want worktree", mm.historyFrom)
	}
}

func TestFileRowUnknownCounts(t *testing.T) {
	row := fileRow(git.FileChange{Path: "new.go", Status: "??", Additions: -1, Deletions: -1})
	if row[fileColAdd] != "·" || row[fileColDel] != "·" || row[fileColStatus] != "??" {
		t.Fatalf("row = %#v", row)
	}
}

func TestWorkHistoryPath(t *testing.T) {
	if _, ok := workHistoryPath(git.FileChange{Path: "a", Status: "??"}); ok {
		t.Fatal("untracked should have no history path")
	}
	p, ok := workHistoryPath(git.FileChange{Path: "new", OldPath: "old", Status: "R·"})
	if !ok || p != "old" {
		t.Fatalf("rename path = %q ok=%v", p, ok)
	}
	p, ok = workHistoryPath(git.FileChange{Path: "a.go", Status: "·M"})
	if !ok || p != "a.go" {
		t.Fatalf("modify path = %q ok=%v", p, ok)
	}
}
