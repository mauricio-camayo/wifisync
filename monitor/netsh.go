package monitor

import "strings"

// parseNetshInterfaces extracts SSID and BSSID from `netsh wlan show interfaces`.
// Windows 11 24H2+ labels the BSSID line "AP BSSID"; older builds use "BSSID".
func parseNetshInterfaces(out string) WifiInfo {
	var info WifiInfo
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		// netsh lines have the form:  Key                   : value
		// Split on " : " to avoid mishandling colons in the BSSID value.
		idx := strings.Index(line, " : ")
		if idx < 0 {
			continue
		}
		key := strings.TrimSpace(line[:idx])
		val := strings.TrimSpace(line[idx+3:])
		switch key {
		case "SSID":
			info.SSID = val
		case "BSSID", "AP BSSID":
			info.BSSID = strings.ToLower(val)
		}
	}
	return info
}
