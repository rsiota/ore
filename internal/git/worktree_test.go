package git

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestParsePorcelainV1Z(t *testing.T) {
	raw := []byte("AM both.txt\x00 D deleted.txt\x00A  staged.txt\x00R  sub/new name.txt\x00sub/old name.txt\x00?? un tracked.txt\x00")
	files := parsePorcelainV1Z(raw)
	if len(files) != 5 {
		t.Fatalf("len = %d, want 5 (%v)", len(files), files)
	}
	if files[0].Status != "AM" || files[0].Path != "both.txt" {
		t.Fatalf("both = %+v", files[0])
	}
	if files[1].Status != "·D" || files[1].Path != "deleted.txt" {
		t.Fatalf("deleted = %+v", files[1])
	}
	if files[2].Status != "A·" || files[2].Path != "staged.txt" {
		t.Fatalf("staged = %+v", files[2])
	}
	if files[3].Path != "sub/new name.txt" || files[3].OldPath != "sub/old name.txt" || files[3].Status != "R·" {
		t.Fatalf("rename = %+v", files[3])
	}
	if files[4].Status != "??" || files[4].Path != "un tracked.txt" || files[4].Additions != -1 {
		t.Fatalf("untracked = %+v", files[4])
	}
}

func TestParseNumstatZ(t *testing.T) {
	raw := []byte("2\t0\tboth.txt\x000\t1\t\x00sub/old name.txt\x00sub/new name.txt\x00-\t-\tbin.dat\x00")
	stats := parseNumstatZ(raw)
	if stats["both.txt"].add != 2 || stats["both.txt"].del != 0 {
		t.Fatalf("both = %+v", stats["both.txt"])
	}
	ren := stats["sub/new name.txt"]
	if ren.old != "sub/old name.txt" || ren.add != 0 || ren.del != 1 {
		t.Fatalf("rename = %+v", ren)
	}
	if stats["bin.dat"].add != -1 || stats["bin.dat"].del != -1 {
		t.Fatalf("bin = %+v", stats["bin.dat"])
	}
}

func TestWorktreeChangesAndPatch(t *testing.T) {
	dir := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=ore-test",
			"GIT_AUTHOR_EMAIL=ore@test",
			"GIT_COMMITTER_NAME=ore-test",
			"GIT_COMMITTER_EMAIL=ore@test",
		)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}

	run("init", "-b", "main")
	run("config", "user.email", "ore@test")
	run("config", "user.name", "ore-test")

	if err := os.MkdirAll(filepath.Join(dir, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "tracked.txt"), []byte("alpha\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "sub", "old name.txt"), []byte("bravo\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "gone.txt"), []byte("charlie\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	run("add", "-A")
	run("commit", "-m", "init")

	if err := os.WriteFile(filepath.Join(dir, "tracked.txt"), []byte("alpha\nchanged\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	run("mv", "sub/old name.txt", "sub/new name.txt")
	if err := os.Remove(filepath.Join(dir, "gone.txt")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "un tracked.txt"), []byte("delta-unique\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	repo, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	files, err := repo.WorktreeChanges(ctx)
	if err != nil {
		t.Fatal(err)
	}
	byPath := map[string]FileChange{}
	for _, f := range files {
		byPath[f.Path] = f
	}
	tr := byPath["tracked.txt"]
	if tr.Status != "·M" || tr.Additions != 1 || tr.Deletions != 0 {
		t.Fatalf("tracked = %+v", tr)
	}
	ren := byPath["sub/new name.txt"]
	if ren.OldPath != "sub/old name.txt" || !strings.Contains(ren.Status, "R") {
		t.Fatalf("rename = %+v", ren)
	}
	gone := byPath["gone.txt"]
	if gone.Deletions != 1 {
		t.Fatalf("gone = %+v", gone)
	}
	un := byPath["un tracked.txt"]
	if un.Status != "??" || un.Additions != -1 {
		t.Fatalf("untracked = %+v", un)
	}

	patch, truncated, err := repo.WorktreePatch(ctx, tr, 3)
	if err != nil {
		t.Fatal(err)
	}
	if truncated {
		t.Fatal("small patch should not truncate")
	}
	if !strings.Contains(patch, "+changed") {
		t.Fatalf("tracked patch = %q", patch)
	}
	if strings.Contains(patch, "delta-unique") || strings.Contains(patch, "bravo") {
		t.Fatalf("tracked patch included other files:\n%s", patch)
	}

	up, _, err := repo.WorktreePatch(ctx, un, 3)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(up, "+delta-unique") {
		t.Fatalf("untracked patch = %q", up)
	}
	if strings.Contains(up, "+changed") {
		t.Fatalf("untracked patch included tracked edit:\n%s", up)
	}

	rp, _, err := repo.WorktreePatch(ctx, ren, 3)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rp, "delta-unique") || strings.Contains(rp, "+changed") {
		t.Fatalf("rename patch leaked other files:\n%s", rp)
	}
}

func TestRunCappedTruncates(t *testing.T) {
	dir := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=ore-test",
			"GIT_AUTHOR_EMAIL=ore@test",
			"GIT_COMMITTER_NAME=ore-test",
			"GIT_COMMITTER_EMAIL=ore@test",
		)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	run("init", "-b", "main")
	run("config", "user.email", "ore@test")
	run("config", "user.name", "ore-test")
	if err := os.WriteFile(filepath.Join(dir, "big.txt"), []byte("a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	run("add", "big.txt")
	run("commit", "-m", "init")
	body := strings.Repeat("line of new text\n", 40)
	if err := os.WriteFile(filepath.Join(dir, "big.txt"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	repo, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	out, truncated, err := repo.runCapped(ctx, 64, false, "diff", "HEAD", "--", "big.txt")
	if err != nil {
		t.Fatal(err)
	}
	if !truncated {
		t.Fatal("expected truncated read")
	}
	if len(out) > 64 {
		t.Fatalf("read %d bytes, cap 64", len(out))
	}
}

func TestWorktreeUnbornHead(t *testing.T) {
	dir := t.TempDir()
	cmd := exec.Command("git", "init", "-b", "main")
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("init: %v\n%s", err, out)
	}
	if err := os.WriteFile(filepath.Join(dir, "new.txt"), []byte("hi\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	repo, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	files, err := repo.WorktreeChanges(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 || files[0].Path != "new.txt" || files[0].Status != "??" {
		t.Fatalf("files = %+v", files)
	}
}
