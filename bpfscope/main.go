// Command bpfscope demonstrates how the components of an eBPF-powered
// application (programs, maps, links, the loader) fit together.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
)

var version = "dev"

func main() {
	showVersion := flag.Bool("version", false, "print version and exit")
	execCount := flag.Bool("exec-count", false, "count successful exec()s per command name, printing totals every second")
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "Usage: bpfscope [flags]\n\n")
		flag.PrintDefaults()
	}
	flag.Parse()

	switch {
	case *showVersion:
		fmt.Println("bpfscope", version)
	case *execCount:
		// Ctrl-C / docker stop cancel ctx; deferred Close calls then detach
		// the program and free the map.
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		if err := runExecCount(ctx); err != nil {
			fmt.Fprintln(os.Stderr, "bpfscope:", err)
			os.Exit(1)
		}
	default:
		flag.Usage()
		os.Exit(2)
	}
}
