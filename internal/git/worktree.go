package git

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

// maxPatchBytes caps a single working-tree patch read so one huge file
// cannot pull the whole diff into memory.
const maxPatchBytes = 512 << 10

// WorktreeChanges lists paths that differ from HEAD (staged, unstaged, and
// untracked). Counts come from numstat; untracked rows use Additions and
// Deletions of -1 (unknown). The patch itself is not loaded.
func (r *Repo) WorktreeChanges(ctx context.Context) ([]FileChange, error) {
	statusOut, err := r.run(ctx, "status", "--porcelain=v1", "-z", "--untracked-files=all")
	if err != nil {
		return nil, err
	}
	files := parsePorcelainV1Z(statusOut)
	numOut, err := r.run(ctx, "diff", "--numstat", "-z", "--find-renames", "HEAD")
	if err != nil {
		// Unborn HEAD: status is still the list. Counts stay unknown.
		for i := range files {
			if files[i].Additions == 0 && files[i].Deletions == 0 {
				files[i].Additions = -1
				files[i].Deletions = -1
			}
		}
		return files, nil
	}
	applyNumstat(files, parseNumstatZ(numOut))
	return files, nil
}

// WorktreePatch returns the unified diff for one working-tree path against
// HEAD. Untracked paths diff against /dev/null. The result is capped at
// maxPatchBytes; truncated is set when the cap is hit.
func (r *Repo) WorktreePatch(ctx context.Context, f FileChange, unified int) (string, bool, error) {
	if f.Path == "" {
		return "", false, nil
	}
	if unified < 0 {
		unified = 3
	}
	u := fmt.Sprintf("-U%d", unified)
	var args []string
	allowExit1 := false
	if isUntrackedStatus(f.Status) {
		allowExit1 = true
		args = []string{"diff", "--no-ext-diff", "--no-textconv", "--no-index", u, "--", "/dev/null", f.Path}
	} else {
		args = []string{"diff", "--no-ext-diff", "--no-textconv", "--find-renames", u, "HEAD", "--"}
		if f.OldPath != "" && f.OldPath != f.Path {
			args = append(args, f.OldPath, f.Path)
		} else {
			args = append(args, f.Path)
		}
	}
	out, truncated, err := r.runCapped(ctx, maxPatchBytes, allowExit1, args...)
	if err != nil || !truncated {
		return string(out), truncated, err
	}
	s := string(out)
	if i := strings.LastIndex(s, "\n"); i > len(s)/2 {
		s = s[:i+1]
	}
	return s, true, nil
}

func isUntrackedStatus(status string) bool {
	return strings.Contains(status, "?")
}

// porcelain v1 -z: "XY PATH\0", and for renames "XY NEW\0OLD\0".
func parsePorcelainV1Z(out []byte) []FileChange {
	parts := splitNUL(out)
	var files []FileChange
	for i := 0; i < len(parts); {
		rec := parts[i]
		i++
		if len(rec) < 4 || rec[2] != ' ' {
			continue
		}
		xy := rec[:2]
		if xy[0] == '!' || xy[1] == '!' {
			continue
		}
		fc := FileChange{
			Status: porcelainLabel(xy),
			Path:   rec[3:],
		}
		if fc.Path == "" {
			continue
		}
		if xy[0] == 'R' || xy[0] == 'C' || xy[1] == 'R' || xy[1] == 'C' {
			if i < len(parts) && parts[i] != "" {
				fc.OldPath = parts[i]
				i++
			}
		}
		if xy == "??" {
			fc.Additions = -1
			fc.Deletions = -1
		}
		files = append(files, fc)
	}
	return files
}

func porcelainLabel(xy string) string {
	if len(xy) != 2 {
		return xy
	}
	dot := func(b byte) string {
		if b == ' ' {
			return "·"
		}
		return string(b)
	}
	return dot(xy[0]) + dot(xy[1])
}

type numstatHit struct {
	add int
	del int
	old string
}

// numstat -z: "add\tdel\tpath\0", and for renames "add\tdel\t\0old\0new\0".
func parseNumstatZ(out []byte) map[string]numstatHit {
	parts := splitNUL(out)
	stats := make(map[string]numstatHit)
	for i := 0; i < len(parts); {
		rec := parts[i]
		if rec == "" {
			i++
			continue
		}
		fields := strings.Split(rec, "\t")
		if len(fields) >= 3 && fields[2] != "" {
			stats[fields[2]] = numstatHit{add: parseCount(fields[0]), del: parseCount(fields[1])}
			i++
			continue
		}
		if len(fields) >= 2 && i+2 < len(parts) {
			stats[parts[i+2]] = numstatHit{
				add: parseCount(fields[0]),
				del: parseCount(fields[1]),
				old: parts[i+1],
			}
			i += 3
			continue
		}
		i++
	}
	return stats
}

func parseCount(s string) int {
	if s == "-" || s == "" {
		return -1
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return -1
	}
	return n
}

func applyNumstat(files []FileChange, stats map[string]numstatHit) {
	for i := range files {
		s, ok := stats[files[i].Path]
		if !ok {
			continue
		}
		files[i].Additions = s.add
		files[i].Deletions = s.del
		if files[i].OldPath == "" {
			files[i].OldPath = s.old
		}
	}
}

func splitNUL(out []byte) []string {
	if len(out) == 0 {
		return nil
	}
	raw := bytes.Split(out, []byte{0})
	parts := make([]string, len(raw))
	for i, p := range raw {
		parts[i] = string(p)
	}
	return parts
}

// runCapped reads at most maxBytes of stdout. allowExit1 accepts git's
// "differences found" status (used by diff --no-index).
func (r *Repo) runCapped(ctx context.Context, maxBytes int, allowExit1 bool, args ...string) ([]byte, bool, error) {
	if maxBytes <= 0 {
		maxBytes = maxPatchBytes
	}
	cmd := exec.CommandContext(ctx, r.bin(), args...)
	cmd.Dir = r.Path
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, false, err
	}
	if err := cmd.Start(); err != nil {
		return nil, false, err
	}
	var buf bytes.Buffer
	tmp := make([]byte, 32<<10)
	truncated := false
	for buf.Len() < maxBytes {
		n, rerr := stdout.Read(tmp)
		if n > 0 {
			remain := maxBytes - buf.Len()
			if n > remain {
				buf.Write(tmp[:remain])
				truncated = true
				break
			}
			buf.Write(tmp[:n])
		}
		if rerr != nil {
			break
		}
	}
	if !truncated && buf.Len() >= maxBytes {
		extra := make([]byte, 1)
		if n, _ := stdout.Read(extra); n > 0 {
			truncated = true
		}
	}
	if truncated {
		_ = stdout.Close()
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
		}
	}
	waitErr := cmd.Wait()
	if ctx.Err() != nil {
		return nil, truncated, ctx.Err()
	}
	if waitErr != nil && !truncated {
		var exit *exec.ExitError
		if errors.As(waitErr, &exit) && allowExit1 && exit.ExitCode() == 1 {
			return buf.Bytes(), false, nil
		}
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = waitErr.Error()
		}
		return nil, false, fmt.Errorf("git %s: %s", strings.Join(args, " "), msg)
	}
	return buf.Bytes(), truncated, nil
}
