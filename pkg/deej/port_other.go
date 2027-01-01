//go:build !windows

package deej

import (
	"fmt"
	"os"
	"os/user"
	"strconv"
	"syscall"
)

// portDeniedMessage explains why the port couldn't be opened. Here "permission denied" never means
// that another program is using it: the user just isn't allowed to open serial ports yet.
func portDeniedMessage(port string) string {
	return portDeniedMessageFor(portGroup(port))
}

func portDeniedMessageFor(group string) string {
	if group == "" {
		return "Your user isn't allowed to open this serial port. See the Linux setup steps in deej's README."
	}
	return fmt.Sprintf("Your user isn't allowed to open this serial port. "+
		"Run: sudo usermod -aG %s $USER, then log out and back in.", group)
}

// portGroup returns the group that may open the port: dialout on Debian, Ubuntu and Fedora, uucp on
// Arch. It returns "" if there's none to suggest, and never suggests root.
func portGroup(port string) string {
	info, err := os.Stat(port)
	if err != nil {
		return ""
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || stat.Gid == 0 || info.Mode().Perm()&0o060 != 0o060 {
		return ""
	}
	group, err := user.LookupGroupId(strconv.FormatUint(uint64(stat.Gid), 10))
	if err != nil {
		return ""
	}
	return group.Name
}
