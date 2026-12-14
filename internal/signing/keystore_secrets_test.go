package signing

import (
	"context"
	"errors"
	"testing"

	"orchard/internal/coffer"
)

func TestGiodeKeystoreSecrets(t *testing.T) {
	for _, tc := range []struct {
		name, file, pass string
		writes           int
		wantErr          bool
	}{
		{"existing import", "a2V5", "", 1, false},
		{"already complete", "a2V5", "fixture", 0, false},
		{"file conflict", "b3RoZXI=", "", 0, true},
		{"password conflict", "a2V5", "other", 0, true},
		{"absent file", "", "", 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := &fixtureKeystoreSource{}
			saved := map[string]string{}
			if tc.file != "" {
				saved[AndroidFile] = tc.file
			}
			if tc.pass != "" {
				saved[AndroidPassword] = tc.pass
			}
			for k := range saved {
				src.meta.Names = append(src.meta.Names, k)
			}
			writes := 0
			src.add = func(_ coffer.Project, pw string) error {
				writes++
				saved[AndroidPassword] = pw
				return coffer.ErrOffline
			}
			src.fetch = func(_ coffer.Project, names, assets []string) (coffer.Bundle, error) {
				b := coffer.Bundle{Values: map[string]string{}}
				for _, k := range names {
					if saved[k] == "" {
						return coffer.Bundle{}, errors.New("missing value")
					}
					b.Values[k] = saved[k]
				}
				return b, nil
			}
			err := ensureGiodeSecrets(context.Background(), src, coffer.Project{BundleID: "org.example"}, []byte("key"), "fixture")
			if (err != nil) != tc.wantErr || writes != tc.writes {
				t.Fatalf("writes=%d, error=%v", writes, err)
			}
		})
	}
}
