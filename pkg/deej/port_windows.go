package deej

// portDeniedMessage explains why the port couldn't be opened. Windows denies access to a port that
// another program has open.
func portDeniedMessage(string) string {
	return "This serial port is busy, make sure to close any serial monitor or other deej instance."
}
