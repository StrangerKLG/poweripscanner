package adapters

import "testing"

func TestIsWired(t *testing.T) {
	for _, name := range []string{"eth0", "enp3s0", "eno1", "lan0"} {
		if !isWired(name) {
			t.Errorf("%s should be wired", name)
		}
	}
	for _, name := range []string{"wlan0", "wlp2s0", "wg0", "tun0"} {
		if isWired(name) {
			t.Errorf("%s should not be wired", name)
		}
	}
}

func TestPriority(t *testing.T) {
	if priority(Network{Wired: true}) >= priority(Network{Wireless: true}) {
		t.Fatal("wired network should be preferred over wireless")
	}
	if priority(Network{Wireless: true}) >= priority(Network{}) {
		t.Fatal("wireless network should be preferred over virtual/other")
	}
}

func TestWindowsInterfaceNames(t *testing.T) {
	if !isWired("Ethernet") {
		t.Fatal("Windows Ethernet adapter should be wired")
	}
	for _, name := range []string{"Wi-Fi", "WiFi", "Wireless Network Connection"} {
		if !isWireless(name) {
			t.Fatalf("%s should be wireless", name)
		}
	}
}
