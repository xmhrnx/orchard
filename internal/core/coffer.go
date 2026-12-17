package core

import "orchard/internal/coffer"

// Only legacy local keystore passwords use the OS store.
func (w *Workspace) Coffer() *coffer.Service { return coffer.New(w.vault) }
