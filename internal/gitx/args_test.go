package gitx

import "testing"

func TestNotOptions(t *testing.T) {
	tests := []struct {
		values []string
		ok     bool
	}{
		{[]string{"main", "origin", "https://example.com/r.git"}, true},
		{[]string{""}, true},
		{[]string{"feature/-x"}, true},
		{[]string{"--upload-pack=touch x"}, false},
		{[]string{"ok", "-d"}, false},
	}
	for _, tt := range tests {
		if err := notOptions(tt.values...); (err == nil) != tt.ok {
			t.Errorf("notOptions(%q) = %v, want ok=%v", tt.values, err, tt.ok)
		}
	}
}
