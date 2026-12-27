package monitor

import "testing"

func TestParseNetshInterfaces(t *testing.T) {
	cases := []struct {
		name, out string
		want      WifiInfo
	}{
		{"pre-24H2", "    Name                   : Wi-Fi\r\n    SSID                   : Home\r\n    BSSID                  : AA:BB:CC:00:11:22\r\n", WifiInfo{"Home", "aa:bb:cc:00:11:22"}},
		{"24H2+ AP BSSID", "    Nombre                 : Wi-Fi\r\n    SSID                   : Home\r\n    AP BSSID               : AA:BB:CC:00:11:22\r\n    Band                   : 5 GHz\r\n", WifiInfo{"Home", "aa:bb:cc:00:11:22"}},
		{"disconnected", "    Name                   : Wi-Fi\r\n    State                  : disconnected\r\n", WifiInfo{}},
	}
	for _, c := range cases {
		if got := parseNetshInterfaces(c.out); got != c.want {
			t.Errorf("%s: got %+v, want %+v", c.name, got, c.want)
		}
	}
}
