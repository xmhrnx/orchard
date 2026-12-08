//go:build windows

package trash

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"orchard/internal/tools"
)

// script sends the folder named by ORCHARD_TRASH to the Recycle Bin.
// The path travels in the environment, never in the script text, so no
// character in it can end the string and run as code.
const script = "Add-Type -AssemblyName Microsoft.VisualBasic; " +
	"[Microsoft.VisualBasic.FileIO.FileSystem]::DeleteDirectory($env:ORCHARD_TRASH, 'OnlyErrorDialogs', 'SendToRecycleBin')"

// move sends the folder to the Recycle Bin through the shell's own
// file operation, as Explorer does.
func move(abs string) error {
	cmd := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", script)
	cmd.Env = append(os.Environ(), "ORCHARD_TRASH="+abs)
	tools.HideWindow(cmd)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("%v (%s)", err, strings.TrimSpace(string(out)))
	}
	return nil
}
