//go:build !linux && !windows

package tray

import "fmt"

func Run(string) error {
	return fmt.Errorf("tray integration for this platform is planned after the Linux MVP")
}
