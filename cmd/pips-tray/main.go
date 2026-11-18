package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/StrangerKLG/poweripscanner/internal/server"
	"github.com/StrangerKLG/poweripscanner/internal/tray"
)

func main() {
	address := flag.String("listen", "127.0.0.1:7070", "local web address")
	dataDir := flag.String("data-dir", "data", "snapshot directory")
	flag.Parse()
	app := &server.Server{Address: *address, DataDir: *dataDir}
	go func() {
		if err := app.Run(); err != nil {
			fmt.Fprintln(os.Stderr, "pips web:", err)
			os.Exit(1)
		}
	}()
	time.Sleep(150 * time.Millisecond)
	if err := tray.Run(server.URL(*address)); err != nil {
		fmt.Fprintln(os.Stderr, "pips tray:", err)
		os.Exit(1)
	}
}
