package core

import "orchard/internal/coffer"

// Coffer shares Orchard's OS credential store, not its repository state file.
func (w *Workspace) Coffer() *coffer.Service { return coffer.New(w.vault) }
