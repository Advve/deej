//go:build !windows

package icon

import _ "embed"

// Icons for the tray and its menu. Outside Windows these must be PNG: the tray library can't decode
// .ico files with BMP data (the icon would be blank), and D-Bus menus only accept PNG.
// They're made from the .ico files in pkg/deej/assets.
var (
	//go:embed tray-logo.png
	TrayLogo []byte
	//go:embed tray-edit-config.png
	TrayEditConfig []byte
	//go:embed tray-refresh-sessions.png
	TrayRefreshSessions []byte
)
