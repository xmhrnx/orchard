package gitx

import (
	"bufio"
	"bytes"
	"context"
	"io"
	"strconv"
	"strings"
)

// ChangeKind classifies a changed file.
type ChangeKind int

// The kinds of change a file can have.
const (
	Modified ChangeKind = iota
	Added
	Deleted
	Renamed
	Copied
	Untracked
	Conflicted
	TypeChanged
)

// FileChange is one changed path in the work tree or the index.
type FileChange struct {
	Path     string
	OrigPath string
	Kind     ChangeKind
}

// Status is a snapshot of a repository's branch and working state.
type Status struct {
	Branch     string
	Upstream   string
	Head       string
	Detached   bool
	Ahead      int
	Behind     int
	Stashes    int
	Staged     []FileChange
	Unstaged   []FileChange
	Untracked  []FileChange
	Conflicted []FileChange
	// A summary keeps the headline numbers without retaining the paths.
	summary   bool
	changes   int
	conflicts bool
}

// Summary drops the file lists when a repository leaves the screen.
func (s Status) Summary() Status {
	s.summary = true
	s.Staged, s.Unstaged, s.Untracked, s.Conflicted = nil, nil, nil, nil
	return s
}

// SummaryOnly reports whether the file lists still need loading.
func (s Status) SummaryOnly() bool { return s.summary }

// HasConflicts reports unresolved merges even without the file list.
func (s Status) HasConflicts() bool { return s.conflicts }

// Dirty reports whether anything is changed, staged or untracked.
func (s Status) Dirty() bool { return s.changes > 0 }

// ChangeCount is the number of distinct changed paths.
func (s Status) ChangeCount() int { return s.changes }

// ReadStatus returns the status and changed paths of the repository at dir.
func ReadStatus(ctx context.Context, dir string) (Status, error) {
	return readStatus(ctx, dir, false)
}

// ReadSummary streams the same porcelain records without allocating a list
// of paths or keeping git's output in memory for each background repository.
func ReadSummary(ctx context.Context, dir string) (Status, error) {
	return readStatus(ctx, dir, true)
}

func readStatus(ctx context.Context, dir string, summary bool) (Status, error) {
	args := []string{"status", "--porcelain=v2", "--branch", "--show-stash", "-z", "--untracked-files=all"}
	cmd := command(ctx, dir, args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.StdoutPipe()
	if err != nil {
		return Status{}, err
	}
	if err := cmd.Start(); err != nil {
		return Status{}, &Error{Args: args, Err: err}
	}
	st, scanErr := scanStatus(out, summary)
	if scanErr != nil {
		_ = out.Close()
	}
	err = cmd.Wait()
	if scanErr != nil {
		return Status{}, scanErr
	}
	if err != nil {
		return Status{}, &Error{Args: args, Stderr: stderr.String(), Err: err}
	}
	return st, nil
}

func scanStatus(r io.Reader, summary bool) (Status, error) {
	st := Status{summary: summary}
	scan := bufio.NewScanner(r)
	scan.Buffer(nil, 1<<20)
	scan.Split(func(data []byte, atEOF bool) (int, []byte, error) {
		if i := bytes.IndexByte(data, 0); i >= 0 {
			return i + 1, data[:i], nil
		}
		if atEOF && len(data) > 0 {
			return len(data), data, nil
		}
		return 0, nil, nil
	})
	// Porcelain combines staged and unstaged changes into one record.
	// A staged deletion may also appear as an untracked replacement.
	var deleted map[string]bool
	for scan.Scan() {
		line := scan.Bytes()
		if len(line) < 2 {
			continue
		}
		switch line[0] {
		case '#':
			parseStatusHeader(&st, scan.Text())
			continue
		case '1', '2':
			field := 8
			if line[0] == '2' {
				field++
			}
			if len(line) < 4 {
				continue
			}
			x, y := line[2], line[3]
			var path, orig string
			if !summary || x == 'D' {
				path = string(statusPath(line, field))
			}
			if x == 'D' {
				if deleted == nil {
					deleted = make(map[string]bool)
				}
				deleted[path] = true
			}
			if line[0] == '2' {
				// The next NUL-delimited record is the old name, even
				// when only counting changes.
				if !scan.Scan() {
					return Status{}, io.ErrUnexpectedEOF
				}
				if !summary {
					orig = scan.Text()
				}
			}
			if !summary {
				if x != '.' {
					st.Staged = append(st.Staged, FileChange{Path: path, OrigPath: orig, Kind: kindOf(x)})
				}
				if y != '.' {
					st.Unstaged = append(st.Unstaged, FileChange{Path: path, OrigPath: orig, Kind: kindOf(y)})
				}
			}
		case 'u':
			st.conflicts = true
			if !summary {
				st.Conflicted = append(st.Conflicted, FileChange{Path: string(statusPath(line, 10)), Kind: Conflicted})
			}
		case '?':
			if !summary {
				st.Untracked = append(st.Untracked, FileChange{Path: string(line[2:]), Kind: Untracked})
			}
			if deleted[string(line[2:])] {
				continue
			}
		default:
			continue
		}
		st.changes++
	}
	return st, scan.Err()
}

// statusPath skips the fixed fields, preserving spaces and newlines in paths.
func statusPath(line []byte, fields int) []byte {
	for range fields {
		_, line, _ = bytes.Cut(line, []byte(" "))
	}
	return line
}

func parseStatusHeader(st *Status, line string) {
	parts := strings.Fields(line)
	if len(parts) < 3 {
		return
	}
	switch parts[1] {
	case "branch.oid":
		st.Head = parts[2]
	case "branch.head":
		if parts[2] == "(detached)" {
			st.Detached = true
		} else {
			st.Branch = parts[2]
		}
	case "branch.upstream":
		st.Upstream = parts[2]
	case "branch.ab":
		if len(parts) >= 4 {
			st.Ahead, _ = strconv.Atoi(strings.TrimPrefix(parts[2], "+"))
			st.Behind, _ = strconv.Atoi(strings.TrimPrefix(parts[3], "-"))
		}
	case "stash":
		st.Stashes, _ = strconv.Atoi(parts[2])
	}
}

func kindOf(c byte) ChangeKind {
	switch c {
	case 'A':
		return Added
	case 'D':
		return Deleted
	case 'R':
		return Renamed
	case 'C':
		return Copied
	case 'T':
		return TypeChanged
	case 'U':
		return Conflicted
	default:
		return Modified
	}
}

// Letter is the one-letter code shown next to a changed file.
func (k ChangeKind) Letter() string {
	return [...]string{"M", "A", "D", "R", "C", "U", "!", "T"}[k]
}
