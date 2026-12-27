//go:build windows

package monitor

import (
	"os/exec"
	"syscall"
)

// getWifiInfo reads the active Wi-Fi connection from netsh on Windows.
func getWifiInfo() WifiInfo {
	cmd := exec.Command("netsh", "wlan", "show", "interfaces")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	out, err := cmd.Output()
	if err != nil {
		return WifiInfo{}
	}
	return parseNetshInterfaces(string(out))
}
