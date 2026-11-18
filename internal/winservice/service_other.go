//go:build !windows

package winservice

import "fmt"

func Run() error { return fmt.Errorf("Windows service mode is available only on Windows") }
