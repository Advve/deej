//go:build !windows

package deej

import (
	"os"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestPortGroup(t *testing.T) {
	port := filepath.Join(t.TempDir(), "ttyUSB0")
	if got := portGroup(port); got != "" {
		t.Errorf("missing port: got group %q, want none", got)
	}

	if err := os.WriteFile(port, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if got := portGroup(port); got != "" {
		t.Errorf("port closed to its group: got group %q, want none", got)
	}

	if os.Getgid() == 0 {
		t.Skip("running as root, which is never suggested")
	}
	want, err := user.LookupGroupId(strconv.Itoa(os.Getgid()))
	if err != nil {
		t.Skip("the current group has no name")
	}
	if err := os.Chmod(port, 0o660); err != nil {
		t.Fatal(err)
	}
	if got := portGroup(port); got != want.Name {
		t.Errorf("got group %q, want %q", got, want.Name)
	}
}

func TestPortDeniedMessage(t *testing.T) {
	if got := portDeniedMessageFor("uucp"); !strings.Contains(got, "usermod -aG uucp $USER") {
		t.Errorf("the message doesn't say how to join the group: %q", got)
	}
	if got := portDeniedMessageFor(""); strings.Contains(got, "usermod") {
		t.Errorf("the message suggests a group when there's none: %q", got)
	}
}
