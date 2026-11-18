package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/StrangerKLG/poweripscanner/internal/exporter"
	"github.com/StrangerKLG/poweripscanner/internal/filter"
	"github.com/StrangerKLG/poweripscanner/internal/inventory"
	"github.com/StrangerKLG/poweripscanner/internal/monitor"
	"github.com/StrangerKLG/poweripscanner/internal/scanner"
	"github.com/StrangerKLG/poweripscanner/internal/server"
	"github.com/StrangerKLG/poweripscanner/internal/winservice"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "scan":
		scan(os.Args[2:])
	case "serve":
		serve(os.Args[2:])
	case "diff":
		diff(os.Args[2:])
	case "service":
		fatal(winservice.Run())
	default:
		usage()
		os.Exit(2)
	}
}

func scan(args []string) {
	flags := flag.NewFlagSet("scan", flag.ExitOnError)
	network := flags.String("network", "192.168.1.0/24", "IPv4 CIDR")
	portsText := flags.String("ports", "22,80,443,445,3389,8123", "TCP ports")
	format := flags.String("format", "json", "json or csv")
	status := flags.String("status", "all", "all, online, offline or unknown")
	output := flags.String("output", "", "output file (stdout by default)")
	dataDir := flags.String("data-dir", "data", "snapshot directory")
	concurrency := flags.Int("concurrency", 64, "parallel probes")
	timeout := flags.Duration("timeout", 1400*time.Millisecond, "per-host timeout")
	_ = flags.Parse(args)
	ports, err := scanner.ParsePorts(*portsText)
	fatal(err)
	engine, err := scanner.New(scanner.Options{Network: *network, TCPPorts: ports, Concurrency: *concurrency, Timeout: *timeout})
	fatal(err)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()
	snapshot, err := engine.Scan(ctx)
	fatal(err)
	_, err = (inventory.Store{Directory: *dataDir}).Save(snapshot)
	fatal(err)
	snapshot.Hosts = filter.Hosts(snapshot.Hosts, *status, false)
	var out *os.File = os.Stdout
	if *output != "" {
		out, err = os.Create(*output)
		fatal(err)
		defer out.Close()
	}
	if *format == "csv" {
		fatal(exporter.CSV(out, snapshot.Hosts))
	} else {
		fatal(exporter.JSON(out, snapshot))
	}
}

func serve(args []string) {
	flags := flag.NewFlagSet("serve", flag.ExitOnError)
	address := flags.String("listen", "127.0.0.1:7070", "listen address")
	dataDir := flags.String("data-dir", "data", "snapshot directory")
	_ = flags.Parse(args)
	fmt.Printf("PowerIPScanner: http://%s\n", *address)
	fatal((&server.Server{Address: *address, DataDir: *dataDir}).Run())
}

func diff(args []string) {
	flags := flag.NewFlagSet("diff", flag.ExitOnError)
	_ = flags.Parse(args)
	if flags.NArg() != 2 {
		fatal(fmt.Errorf("diff needs BEFORE.json AFTER.json"))
	}
	before, err := inventory.Load(flags.Arg(0))
	fatal(err)
	after, err := inventory.Load(flags.Arg(1))
	fatal(err)
	fatal(exporter.ValueJSON(os.Stdout, monitor.Compare(before, after)))
}

func usage() { fmt.Fprintln(os.Stderr, "Usage: pips scan|serve|diff|service [options]") }
func fatal(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "pips:", err)
		os.Exit(1)
	}
}
