package gitx

import (
	"fmt"
	"strings"
)

// notOptions rejects values that git would read as options, such as a
// remote URL of "--upload-pack=...". Names, refs and URLs typed by the
// user go through it before they reach git's argument list.
func notOptions(values ...string) error {
	for _, v := range values {
		if strings.HasPrefix(v, "-") {
			return fmt.Errorf("%q can't start with a dash", v)
		}
	}
	return nil
}
