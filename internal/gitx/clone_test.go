package gitx

import (
	"strings"
	"testing"
)

func TestReadProgressDrainsLongLinesAndKeepsLastDiagnostic(t *testing.T) {
	input := strings.NewReader("Receiving objects: 5%\r" + strings.Repeat("x", 2<<20) + "\nResolving deltas: 100%\nfatal: clone failed\n")
	var last Progress
	tail := readProgress(input, func(p Progress) { last = p })
	if input.Len() != 0 || len(tail) > 32<<10 || !strings.HasSuffix(tail, "fatal: clone failed\n") {
		t.Fatalf("unread bytes %d, retained bytes %d, final line %q", input.Len(), len(tail), lastLine(tail))
	}
	if last.Phase != "Resolving deltas" || last.Percent != 100 {
		t.Fatalf("last progress %v", last)
	}
}
