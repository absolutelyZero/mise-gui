//go:build !windows

package proxy

// readWindowsSystemProxy is only implemented on Windows.
func readWindowsSystemProxy() SystemProxy {
	return SystemProxy{}
}
