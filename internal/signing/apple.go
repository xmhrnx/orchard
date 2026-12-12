package signing

import (
	"regexp"
)

var (
	apiID    = regexp.MustCompile(`^[A-Z0-9]{10}$`)
	issuerID = regexp.MustCompile(`^[A-Fa-f0-9]{8}-[A-Fa-f0-9]{4}-[A-Fa-f0-9]{4}-[A-Fa-f0-9]{4}-[A-Fa-f0-9]{12}$`)
)

func verifySigned(x Executor, label, path, id string, deep bool) error {
	if deep {
		// Verify the whole bundle without pinning nested code to the
		// parent's certificate (an iOS extension can have its own).
		if err := x.Run("Verifying "+label+" and its nested signatures", "/usr/bin/codesign",
			[]string{"--verify", "--strict", "--deep", path}, nil, true, nil); err != nil {
			return err
		}
	}
	// codesign(1), SPECIFYING REQUIREMENTS: a leading "=" marks inline
	// source. Without it, -R treats the requirement text as a file path.
	// This command has no credentials, so show Apple's diagnostics.
	args := []string{"--verify", "--strict", "-R", `=certificate leaf = H"` + id + `"`, path}
	return x.Run("Verifying "+label+" uses the Coffer signing identity", "/usr/bin/codesign", args, nil, true, nil)
}
