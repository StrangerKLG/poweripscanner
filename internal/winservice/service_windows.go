//go:build windows

package winservice

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/StrangerKLG/poweripscanner/internal/server"
	"golang.org/x/sys/windows/svc"
)

const serviceName = "PIPS"

type handler struct{}

func (handler) Execute(_ []string, requests <-chan svc.ChangeRequest, status chan<- svc.Status) (bool, uint32) {
	status <- svc.Status{State: svc.StartPending}
	dataDir := filepath.Join(os.Getenv("ProgramData"), "PIPS")
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return true, 1
	}
	failed := make(chan error, 1)
	go func() { failed <- (&server.Server{Address: "127.0.0.1:7070", DataDir: dataDir}).Run() }()
	status <- svc.Status{State: svc.Running, Accepts: svc.AcceptStop | svc.AcceptShutdown}
	for {
		select {
		case err := <-failed:
			if err != nil {
				return true, 1
			}
			return false, 0
		case request := <-requests:
			switch request.Cmd {
			case svc.Interrogate:
				status <- request.CurrentStatus
			case svc.Stop, svc.Shutdown:
				status <- svc.Status{State: svc.StopPending}
				return false, 0
			}
		}
	}
}

func Run() error {
	if err := svc.Run(serviceName, handler{}); err != nil {
		return fmt.Errorf("run Windows service: %w", err)
	}
	return nil
}
