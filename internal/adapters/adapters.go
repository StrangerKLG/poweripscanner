package adapters

import (
	"net"
	"sort"
	"strings"
)

type Network struct {
	Interface string `json:"interface"`
	Address   string `json:"address"`
	CIDR      string `json:"cidr"`
	MAC       string `json:"mac,omitempty"`
	Wired     bool   `json:"wired"`
	Wireless  bool   `json:"wireless"`
	Default   bool   `json:"default"`
}

func List() ([]Network, error) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil, err
	}
	var result []Network
	for _, iface := range interfaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addresses, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, address := range addresses {
			ip, network, err := net.ParseCIDR(address.String())
			if err != nil || ip.To4() == nil || ip.IsLoopback() || ip.IsLinkLocalUnicast() {
				continue
			}
			result = append(result, Network{Interface: iface.Name, Address: ip.String(), CIDR: network.String(), MAC: iface.HardwareAddr.String(), Wired: isWired(iface.Name), Wireless: isWireless(iface.Name)})
		}
	}
	sort.SliceStable(result, func(i, j int) bool {
		left, right := priority(result[i]), priority(result[j])
		if left != right {
			return left < right
		}
		return result[i].Interface < result[j].Interface
	})
	if len(result) > 0 {
		result[0].Default = true
	}
	return result, nil
}

func priority(network Network) int {
	if network.Wired {
		return 0
	}
	if network.Wireless {
		return 1
	}
	return 2
}

func isWired(name string) bool {
	name = strings.ToLower(name)
	wiredPrefixes := []string{"eth", "en", "eno", "ens", "enp", "em", "lan"}
	for _, prefix := range wiredPrefixes {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}
	return false
}

func isWireless(name string) bool {
	name = strings.ToLower(name)
	return strings.HasPrefix(name, "wl") || strings.HasPrefix(name, "wifi") || strings.HasPrefix(name, "wi-fi") || strings.Contains(name, "wireless")
}
