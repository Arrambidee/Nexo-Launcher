//go:build windows

package launch

import (
	"os/exec"
	"syscall"
)

// hideWindow keeps a console from flashing if java.exe is used instead of javaw.exe.
func hideWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x08000000} // CREATE_NO_WINDOW
}
