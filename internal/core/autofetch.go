package core

import "time"

// StartAutoFetch fetches repositories in the background on the interval
// chosen in settings (off unless the user turns it on), so incoming
// commits show without asking. It only fetches, never pulls, and skips
// repositories whose host refused a login, so it never nags for
// credentials. onResult runs on the UI goroutine.
func (w *Workspace) StartAutoFetch(onResult func(Result)) {
	go func() {
		ticker := time.NewTicker(time.Minute)
		defer ticker.Stop()
		last := time.Now()
		for {
			select {
			case <-w.ctx.Done():
				return
			case now := <-ticker.C:
				w.post(func() {
					every := time.Duration(w.state.Settings.BackgroundFetchMinutes) * time.Minute
					if every <= 0 || now.Sub(last) < every {
						return
					}
					last = now
					w.Run(OpFetch, w.autoFetchable(), onResult)
				})
			}
		}
	}()
}

// autoFetchable lists the repositories a background fetch may touch.
func (w *Workspace) autoFetchable() []string {
	var ids []string
	for id, r := range w.repos {
		if !r.AuthFailed && r.Busy == "" {
			ids = append(ids, id)
		}
	}
	return ids
}
