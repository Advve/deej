//go:build !windows

package icon

import (
	"bytes"
	"image/png"
	"testing"
)

func TestTrayIconsArePNG(t *testing.T) {
	for name, data := range map[string][]byte{
		"TrayLogo":            TrayLogo,
		"TrayEditConfig":      TrayEditConfig,
		"TrayRefreshSessions": TrayRefreshSessions,
	} {
		if _, err := png.Decode(bytes.NewReader(data)); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}
