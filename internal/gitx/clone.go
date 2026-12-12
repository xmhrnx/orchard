package gitx

import (
	"bufio"
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// CloneOptions configures Clone.
type CloneOptions struct {
	URL       string
	Dest      string
	Branch    string
	Depth     int
	Recursive bool
	// Auth, when set, authenticates an HTTPS clone for this one command
	// without writing the token into .git/config.
	Auth *Credential
}

// Progress is a step of a long-running git operation.
type Progress struct {
	Phase   string
	Percent int
}

var progressLine = regexp.MustCompile(`^([A-Za-z ]+):\s+(\d+)%`)

// Clone clones a repository, reporting progress as git prints it.
func Clone(ctx context.Context, opts CloneOptions, onProgress func(Progress)) error {
	if err := os.MkdirAll(filepath.Dir(opts.Dest), 0o755); err != nil {
		return err
	}
	args := []string{"clone", "--progress"}
	if opts.Branch != "" {
		args = append(args, "--branch", opts.Branch)
	}
	if opts.Depth > 0 {
		args = append(args, "--depth", strconv.Itoa(opts.Depth))
	}
	if opts.Recursive {
		args = append(args, "--recurse-submodules")
	}
	args = append(args, "--", opts.URL, opts.Dest)

	cmd := command(ctx, "", args...)
	if opts.Auth != nil {
		opts.Auth.authenticate(cmd)
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	tail := readProgress(stderr, onProgress)
	if err := cmd.Wait(); err != nil {
		return &Error{Args: args, Stderr: tail, Err: err}
	}
	return nil
}

func readProgress(stderr io.Reader, onProgress func(Progress)) string {
	const tailLimit = 32 << 10
	var tail bytes.Buffer
	scanner := bufio.NewScanner(stderr)
	scanner.Split(splitProgress)
	for scanner.Scan() {
		line := scanner.Text()
		tail.WriteString(line + "\n")
		if tail.Len() > tailLimit {
			tail.Next(tail.Len() - tailLimit)
		}
		if m := progressLine.FindStringSubmatch(strings.TrimPrefix(line, "remote: ")); m != nil && onProgress != nil {
			pct, _ := strconv.Atoi(m[2])
			onProgress(Progress{Phase: strings.TrimSpace(m[1]), Percent: pct})
		}
	}
	return tail.String()
}

// splitProgress splits git's progress output on both \r and \n, since
// git redraws progress lines in place with carriage returns.
func splitProgress(data []byte, atEOF bool) (int, []byte, error) {
	for i, b := range data {
		if b == '\r' || b == '\n' {
			return i + 1, data[:i], nil
		}
	}
	// Yield chunks of very long lines before Scanner reaches its limit.
	// Later progress records and the final diagnostic must still be read.
	if len(data) >= 32<<10 {
		return len(data), data, nil
	}
	if atEOF && len(data) > 0 {
		return len(data), data, nil
	}
	return 0, nil, nil
}

// RepoNameFromURL guesses the folder name git would clone url into.
func RepoNameFromURL(url string) string {
	url = strings.TrimRight(strings.TrimSpace(url), "/")
	url = strings.TrimSuffix(url, ".git")
	if i := strings.LastIndexAny(url, "/:"); i >= 0 {
		url = url[i+1:]
	}
	return url
}
