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

const usage = `Usage: bpfscope <command>

Commands:
  exec-count  count successful exec()s per command name, printing totals every second
  ls          list the BPF programs, maps and links in the kernel and how they connect
  version     print version and exit
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	cmd, args := os.Args[1], os.Args[2:]

	var err error
	switch cmd {
	case "exec-count":
		flag.NewFlagSet(cmd, flag.ExitOnError).Parse(args)
		// Ctrl-C / docker stop cancel ctx; deferred Close calls then detach
		// the program and free the map.
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		err = runExecCount(ctx)
	case "ls":
		flag.NewFlagSet(cmd, flag.ExitOnError).Parse(args)
		err = runLs(os.Stdout)
	case "version", "-version", "--version":
		fmt.Println("bpfscope", version)
	case "help", "-h", "-help", "--help":
		fmt.Print(usage)
	default:
		fmt.Fprintf(os.Stderr, "bpfscope: unknown command %q\n\n%s", cmd, usage)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "bpfscope:", err)
		os.Exit(1)
	}
}
