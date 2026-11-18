package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/StrangerKLG/poweripscanner/internal/tray"
)

func main() {
	url := flag.String("url", "http://127.0.0.1:7070", "PIPS web service URL")
	flag.Parse()
	if err := tray.Run(*url); err != nil {
		fmt.Fprintln(os.Stderr, "pips tray:", err)
		os.Exit(1)
	}
}
