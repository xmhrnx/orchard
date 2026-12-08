package env

import "os/exec"

// startDetached starts cmd without waiting for it, and reaps it in the
// background once it exits so it doesn't linger as a zombie process.
func startDetached(cmd *exec.Cmd) error {
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }() // its exit status isn't interesting
	return nil
}
