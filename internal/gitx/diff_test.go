package gitx

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestPreviewDrainsBeyondByteLimit(t *testing.T) {
	var buf previewBuffer
	chunk := []byte(strings.Repeat("+hello\n", 1024))
	for range 300 {
		if n, err := buf.Write(chunk); err != nil || n != len(chunk) {
			t.Fatalf("write = %d, %v", n, err)
		}
	}
	if got := buf.text.Len(); got != maxDiffBytes+1 {
		t.Fatalf("stored %d bytes", got)
	}
	lines := ParseDiff("+ok\n" + strings.Repeat("€", maxDiffBytes/3))
	if len(lines) != 2 || lines[0].Kind != LineAdded || lines[1] != (DiffLine{Kind: LineMeta, Text: diffTruncated}) {
		t.Fatal("expected only complete lines and a truncation notice")
	}
}

func TestPreviewBoundsRowsAndKeepsLinesAfterLongText(t *testing.T) {
	lines := ParseDiff(strings.Repeat("+a\n", maxDiffLines+1))
	if len(lines) != maxDiffLines+1 || lines[maxDiffLines].Text != diffTruncated {
		t.Fatal("missing row limit")
	}
	lines = ParseDiff("++" + strings.Repeat("€", maxDiffLineBytes) + "\n-removed\n")
	if len(lines) != 2 || !utf8.ValidString(lines[0].Text) || !strings.HasSuffix(lines[0].Text, "[line truncated]") || lines[1].Kind != LineRemoved {
		t.Fatal("expected valid truncated text followed by a removal")
	}
}
