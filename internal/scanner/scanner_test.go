package scanner

import "testing"

func TestParseNeighborMAC(t *testing.T) {
	for _, test := range []struct {
		name, output, want string
	}{
		{"linux", "192.168.1.2 dev eth0 lladdr 50:ff:20:e0:bb:b5 REACHABLE", "50:ff:20:e0:bb:b5"},
		{"windows", "  192.168.1.2          50-ff-20-e0-bb-b5     dynamic", "50:ff:20:e0:bb:b5"},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := parseNeighborMAC(test.output); got != test.want {
				t.Fatalf("got %q, want %q", got, test.want)
			}
		})
	}
}
