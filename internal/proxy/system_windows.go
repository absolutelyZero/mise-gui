//go:build windows

package proxy

import "golang.org/x/sys/windows/registry"

const internetSettingsKey = `Software\Microsoft\Windows\CurrentVersion\Internet Settings`

// readWindowsSystemProxy reads the current user's Internet Settings registry values.
// Any registry read error yields a zero SystemProxy so callers fall back to env proxies.
func readWindowsSystemProxy() SystemProxy {
	key, err := registry.OpenKey(registry.CURRENT_USER, internetSettingsKey, registry.QUERY_VALUE)
	if err != nil {
		return SystemProxy{}
	}
	defer key.Close()

	proxyEnable := false
	if v, _, err := key.GetIntegerValue("ProxyEnable"); err == nil && v != 0 {
		proxyEnable = true
	}
	proxyServer, _, _ := key.GetStringValue("ProxyServer")
	proxyOverride, _, _ := key.GetStringValue("ProxyOverride")
	autoConfigURL, _, _ := key.GetStringValue("AutoConfigURL")
	return parseWindowsProxy(proxyEnable, proxyServer, proxyOverride, autoConfigURL)
}
