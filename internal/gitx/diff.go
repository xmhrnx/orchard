package gitx

import (
	"bytes"
	"context"
	"errors"
	"os/exec"
	"strings"
)

// DiffLineKind tells added, removed, context and header lines apart.
type DiffLineKind int

// Kinds of diff line.
const (
	LineContext DiffLineKind = iota
	LineAdded
	LineRemoved
	LineHunk
	LineMeta
)

// DiffLine is one line of a unified diff.
type DiffLine struct {
	Kind DiffLineKind
	Text string
}

// FileDiff returns the diff of one path: staged against HEAD, or the
// work tree against the index. Untracked files show as additions.
func FileDiff(ctx context.Context, dir string, c FileChange, staged bool) ([]DiffLine, error) {
	var args []string
	switch {
	case c.Kind == Untracked:
		args = []string{"diff", "--no-color", "--no-index", "--", nullDevice, c.Path}
	case staged:
		args = []string{"--literal-pathspecs", "diff", "--no-color", "--cached", "--", c.Path}
	default:
		args = []string{"--literal-pathspecs", "diff", "--no-color", "--", c.Path}
	}
	return diffPreview(ctx, dir, c.Kind == Untracked, args...)
}

// CommitDiff returns a preview of the stat summary and patch of a commit.
func CommitDiff(ctx context.Context, dir, hash string) ([]DiffLine, error) {
	return diffPreview(ctx, dir, false, "show", "--no-color", "--format=", "--stat", "--patch", hash)
}

const (
	maxDiffBytes     = 1 << 20
	maxDiffLines     = 12000
	maxDiffLineBytes = 4096
	diffTruncated    = "… Diff preview truncated"
)

// Drain stdout even after the preview fills. Git must be able to finish
// and report errors without buffering a whole generated file in Orchard.
type previewBuffer struct {
	text strings.Builder
}

func (b *previewBuffer) Write(p []byte) (int, error) {
	n := min(len(p), maxDiffBytes+1-b.text.Len())
	b.text.Write(p[:n])
	return len(p), nil
}

func diffPreview(ctx context.Context, dir string, noIndex bool, args ...string) ([]DiffLine, error) {
	cmd := command(ctx, dir, args...)
	var out previewBuffer
	var stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &stderr
	if err := cmd.Run(); err != nil {
		// --no-index returns 1 for differences and some failures.
		exit, ok := errors.AsType[*exec.ExitError](err)
		if !noIndex || !ok || exit.ExitCode() != 1 || out.text.Len() == 0 {
			return nil, &Error{Args: args, Stderr: stderr.String(), Err: err}
		}
	}
	return ParseDiff(out.text.String()), nil
}

// CommitBody returns the full message of a commit.
func CommitBody(ctx context.Context, dir, hash string) (string, error) {
	out, err := run(ctx, dir, "show", "-s", "--format=%B", hash)
	return strings.TrimSpace(out), err
}

// ParseDiff classifies a bounded preview of a unified diff. A byte over
// the budget signals truncation. Drop any incomplete line at the cutoff.
func ParseDiff(out string) []DiffLine {
	truncated := len(out) > maxDiffBytes
	if truncated {
		out = out[:strings.LastIndexByte(out[:maxDiffBytes], '\n')+1]
	}
	if out == "" && truncated {
		return []DiffLine{{Kind: LineMeta, Text: diffTruncated}}
	}
	var lines []DiffLine
	for l := range strings.SplitSeq(strings.TrimRight(out, "\n"), "\n") {
		if len(lines) == maxDiffLines {
			truncated = true
			break
		}
		if len(l) > maxDiffLineBytes {
			l = strings.ToValidUTF8(l[:maxDiffLineBytes], "") + " … [line truncated]"
		}
		kind := LineContext
		switch {
		case strings.HasPrefix(l, "@@"):
			kind = LineHunk
		case strings.HasPrefix(l, "+++"), strings.HasPrefix(l, "---"),
			strings.HasPrefix(l, "diff "), strings.HasPrefix(l, "index "),
			strings.HasPrefix(l, "new file"), strings.HasPrefix(l, "deleted file"):
			kind = LineMeta
		case strings.HasPrefix(l, "+"):
			kind = LineAdded
		case strings.HasPrefix(l, "-"):
			kind = LineRemoved
		}
		lines = append(lines, DiffLine{Kind: kind, Text: l})
	}
	if truncated {
		lines = append(lines, DiffLine{Kind: LineMeta, Text: diffTruncated})
	}
	return lines
}
