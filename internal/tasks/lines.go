package tasks

import (
	"bytes"
	"strings"
)

// Each stream has a single os/exec writer. Run waits for that writer
// before flushing its final line. Keep draining even if a command emits
// many megabytes without a newline, otherwise the child can block forever.
type jobLines struct {
	job       *Job
	stderr    bool
	progress  bool // signing steps log each update instead of replacing it
	line      []byte
	truncated bool
	redraw    bool
}

const maxLineBytes = 8192

func (w *jobLines) Write(p []byte) (int, error) {
	n := len(p)
	for len(p) != 0 {
		i := bytes.IndexAny(p, "\r\n")
		if i < 0 {
			i = len(p)
		}
		if w.redraw && i > 0 {
			w.line, w.truncated, w.redraw = w.line[:0], false, false
		}
		size := min(i, maxLineBytes-len(w.line))
		w.line = append(w.line, p[:size]...)
		w.truncated = w.truncated || size < i
		p = p[i:]
		if len(p) > 0 {
			if p[0] == '\r' && !w.progress {
				w.redraw = true
			} else if len(w.line) > 0 || !w.progress {
				w.emit()
			}
			p = p[1:]
		}
	}
	return n, nil
}

func (w *jobLines) flush() {
	if len(w.line) > 0 {
		w.emit()
	}
}

func (w *jobLines) emit() {
	text := stripANSI(string(w.line))
	if w.truncated {
		text = strings.ToValidUTF8(text, "") + " … [truncated]"
	}
	w.job.task.append(Line{Text: text, Stderr: w.stderr})
	w.job.runner.notify()
	w.line, w.truncated, w.redraw = w.line[:0], false, false
}
