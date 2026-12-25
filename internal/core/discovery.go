package core

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"orchard/internal/forge"
)

func loginKey(a forge.Account) string {
	return strings.ToLower(string(a.Kind) + "/" + a.Host + "/" + a.Username)
}

// DiscoverAccounts checks the two providers independently, so a missing
// tool or an unreachable instance cannot block the other provider.
func (w *Workspace) DiscoverAccounts(done func(int, error)) {
	pending := 2
	total := 0
	var failure error
	for _, kind := range []forge.Kind{forge.GitHub, forge.GitLab} {
		Query(w, func(ctx context.Context) ([]forge.Account, error) {
			return forge.CLILogins(ctx, kind), nil
		}, func(found []forge.Account, _ error) {
			added, err := w.importLogins(found)
			if err != nil {
				failure = err
			}
			total += added
			pending--
			if pending == 0 {
				done(total, failure)
			}
		})
	}
}

// Merge on the UI goroutine against the current state. Never overwrite
// an explicit login, or reconnect an account removed during discovery.
func (w *Workspace) importLogins(found []forge.Account) (int, error) {
	seen := make(map[string]bool)
	for _, a := range w.state.Accounts {
		seen[loginKey(a)] = true
	}
	for _, key := range w.state.IgnoredCLI {
		seen[key] = true
	}
	var added []forge.Account
	for _, a := range found {
		key := loginKey(a)
		if seen[key] {
			continue
		}
		seen[key] = true
		a.ID = fmt.Sprintf("%s-%d-%d", a.Kind, time.Now().UnixNano(), len(added))
		added = append(added, a)
	}
	if len(added) == 0 {
		return 0, nil
	}
	previous := w.state.Accounts
	w.state.Accounts = slices.Concat(previous, added)
	if err := w.save(); err != nil {
		w.state.Accounts = previous
		return 0, err
	}
	for _, a := range added {
		// The first use verifies the token belongs to this reported login.
		w.creds.registerCLI(a, "")
	}
	w.assignCredentials()
	return len(added), nil
}
