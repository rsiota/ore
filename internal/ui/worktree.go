package ui

import (
	"context"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/rsiota/ore/internal/git"
)

// worktreeDetailHash is the synthetic commit id for a working-tree detail
// load. It is not a git object.
const worktreeDetailHash = "worktree"

type worktreeLoadedMsg struct {
	seq   int
	files []git.FileChange
	err   error
}

// enterWorktree opens the read-only working-tree scan, or reloads it.
// Esc returns to the view that was current when it opened.
func (m *Model) enterWorktree() tea.Cmd {
	if m.main != MainWorktree {
		m.workFrom = m.main
		m.filter = ""
		m.filterTyping = false
		m.work = nil
		m.workCursor = 0
		m.workOffset = 0
		m.workCol = fileColPath
		m.workFilterCol = fileColPath
		m.workSortCol = -1
		m.workSortDir = SortNone
		m.focus = FocusMain
		m.detailExpectHash = ""
		m.main = MainWorktree
	}
	m.loadingWork = true
	m.status = "loading worktree…"
	return m.loadWorktree()
}

func (m *Model) loadWorktree() tea.Cmd {
	if m.repo == nil {
		m.loadingWork = false
		m.status = "no repository"
		return nil
	}
	m.loadingWork = true
	m.workLoadSeq++
	seq := m.workLoadSeq
	repo := m.repo
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		files, err := repo.WorktreeChanges(ctx)
		return worktreeLoadedMsg{seq: seq, files: files, err: err}
	}
}

func (m *Model) handleWorktreeLoaded(msg worktreeLoadedMsg) (tea.Model, tea.Cmd) {
	if msg.seq != m.workLoadSeq {
		return *m, nil
	}
	m.loadingWork = false
	if msg.err != nil {
		m.err = msg.err.Error()
		m.status = "error"
		if m.pendingRestore != nil && strings.EqualFold(m.pendingRestore.Main, "worktree") {
			m.clearSessionRestore()
		}
		return *m, nil
	}
	m.err = ""
	prefer := m.workPreferPath
	m.workPreferPath = ""
	if prefer == "" {
		if f, ok := m.selectedWork(); ok {
			prefer = f.Path
		}
	}
	m.work = msg.files
	m.selectWorkPath(prefer)
	if m.main != MainWorktree || m.loadingHistory || m.loadingBlame {
		if m.pendingRestore != nil && strings.EqualFold(m.pendingRestore.Main, "worktree") {
			m.clearSessionRestore()
		}
		return *m, nil
	}
	restored := m.pendingRestore != nil && strings.EqualFold(m.pendingRestore.Main, "worktree")
	if restored {
		m.clearSessionRestore()
		m.status = "restored · worktree"
		if prefer != "" {
			m.status += " · " + prefer
		}
		return *m, m.reloadDetailNow()
	}
	m.refreshStatus()
	return *m, m.reloadDetailNow()
}

func (m Model) workIndices() []int {
	col := -1
	if m.filter != "" || m.filterTyping {
		col = m.workFilterCol
	}
	idx := filterFileIndicesCol(m.work, m.filter, col)
	return sortFileIndices(m.work, idx, m.workSortCol, m.workSortDir)
}

func (m Model) selectedWork() (git.FileChange, bool) {
	idx := m.workIndices()
	if m.workCursor < 0 || m.workCursor >= len(idx) {
		return git.FileChange{}, false
	}
	return m.work[idx[m.workCursor]], true
}

func (m *Model) selectWorkPath(path string) {
	m.workCursor = 0
	if path == "" {
		m.ensureWorkVisible()
		return
	}
	idx := m.workIndices()
	for i, src := range idx {
		if m.work[src].Path == path {
			m.workCursor = i
			m.ensureWorkVisible()
			return
		}
	}
	m.ensureWorkVisible()
}

func (m *Model) ensureWorkVisible() {
	ensureVisible(&m.workOffset, m.workCursor, m.mainListHeight())
}

func (m Model) workGrid(width, height int) Grid {
	idx := m.workIndices()
	rows := make([][]string, len(idx))
	for i, src := range idx {
		rows[i] = fileRow(m.work[src])
	}
	g := Grid{
		Columns:    fileColumns,
		Rows:       rows,
		CursorRow:  m.workCursor,
		CursorCol:  m.workCol,
		OffsetRow:  m.workOffset,
		SortCol:    m.workSortCol,
		SortDir:    m.workSortDir,
		Width:      width,
		Height:     height,
		Focused:    m.focus == FocusMain,
		SoftCursor: true,
	}
	g.AutoWidths()
	g.ClampCursor()
	return g
}

func (m Model) renderWorktreePane(width, height int) string {
	return m.workGrid(width, height).View()
}

func (m Model) handleWorkKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	idx := m.workIndices()
	n := len(idx)
	switch msg.String() {
	case "h", "left":
		if m.workCol > 0 {
			m.workCol--
		}
		return m, nil
	case "l", "right":
		if m.workCol < fileColCount-1 {
			m.workCol++
		}
		return m, nil
	case "0":
		m.workCol = 0
		return m, nil
	case "$":
		m.workCol = fileColCount - 1
		return m, nil
	case "o":
		if m.workSortCol != m.workCol {
			m.workSortCol = m.workCol
			m.workSortDir = SortAsc
		} else {
			m.workSortDir = CycleSort(m.workSortDir)
			if m.workSortDir == SortNone {
				m.workSortCol = -1
			}
		}
		m.clampMainCursor()
		m.refreshStatus()
		return m, m.reloadDetail()
	}
	if n == 0 {
		if msg.String() == "enter" || msg.String() == "b" {
			m.status = "worktree clean"
		}
		return m, nil
	}
	switch msg.String() {
	case "j", "down":
		if m.workCursor < n-1 {
			m.workCursor++
			m.ensureWorkVisible()
			return m, m.reloadDetail()
		}
	case "k", "up":
		if m.workCursor > 0 {
			m.workCursor--
			m.ensureWorkVisible()
			return m, m.reloadDetail()
		}
	case "home":
		m.workCursor = 0
		m.ensureWorkVisible()
		return m, m.reloadDetail()
	case "G", "end":
		m.workCursor = n - 1
		m.ensureWorkVisible()
		return m, m.reloadDetail()
	case "ctrl+d":
		m.workCursor = min(n-1, m.workCursor+m.mainPage())
		m.ensureWorkVisible()
		return m, m.reloadDetail()
	case "ctrl+u":
		m.workCursor = max(0, m.workCursor-m.mainPage())
		m.ensureWorkVisible()
		return m, m.reloadDetail()
	case "enter":
		f := m.work[idx[m.workCursor]]
		path, ok := workHistoryPath(f)
		if !ok {
			m.status = "untracked · no history yet"
			return m, nil
		}
		m.historyCol = histColHash
		m.historySortCol = -1
		m.historySortDir = SortNone
		m.status = "loading history · " + path
		return m, m.requestHistory(path)
	case "b":
		f := m.work[idx[m.workCursor]]
		path, ok := workHistoryPath(f)
		if !ok {
			m.status = "untracked · no blame"
			return m, nil
		}
		return m, m.startBlame(path, "HEAD", MainWorktree)
	}
	return m, nil
}

// workHistoryPath is the path that exists at HEAD for history and blame.
// Untracked files have none. Renames use the name before the worktree change.
func workHistoryPath(f git.FileChange) (string, bool) {
	if strings.Contains(f.Status, "?") {
		return "", false
	}
	if f.OldPath != "" {
		return f.OldPath, true
	}
	if f.Path == "" {
		return "", false
	}
	return f.Path, true
}

func worktreeSubject(f git.FileChange) string {
	label := f.Status + "  " + f.Path
	if f.OldPath != "" {
		label += "  (was " + f.OldPath + ")"
	}
	return label
}

func (m *Model) beginWorktreeDetail() tea.Cmd {
	path := m.detailFilterPath
	m.cancelDetailLoad()
	ctx, cancel := context.WithTimeout(context.Background(), detailLoadTimeout)
	m.detailCtx = ctx
	m.detailCancel = cancel
	m.detailLoadSeq++
	seq := m.detailLoadSeq
	m.loadingDetail = true
	m.detailPatchPending = true
	m.detailPending = nil

	detail := git.CommitDetail{
		Commit: git.Commit{
			Hash:      worktreeDetailHash,
			ShortHash: "work",
			Author:    "working tree",
			Email:     "HEAD",
			Date:      time.Now(),
			Subject:   "clean worktree",
		},
	}
	if f, ok := m.selectedWork(); ok {
		detail.Commit.Subject = worktreeSubject(f)
		detail.Commit.Files = 1
		if f.Additions > 0 {
			detail.Commit.Additions = f.Additions
		}
		if f.Deletions > 0 {
			detail.Commit.Deletions = f.Deletions
		}
		detail.Files = []git.FileChange{f}
		path = f.Path
		m.detailFilterPath = path
	}
	pending := detail
	m.detailPending = &pending
	return func() tea.Msg {
		return detailHeaderMsg{seq: seq, hash: worktreeDetailHash, path: path, detail: detail, err: nil}
	}
}
