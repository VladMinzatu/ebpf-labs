// Command bpfscope demonstrates how the components of an eBPF-powered
// application (programs, maps, links, the loader) fit together.
//
// It does nothing yet: this is the scaffold.
package main

import (
	"flag"
	"fmt"
)

var version = "dev"

func main() {
	showVersion := flag.Bool("version", false, "print version and exit")
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "Usage: bpfscope [flags]\n\n")
		flag.PrintDefaults()
	}
	flag.Parse()

	if *showVersion {
		fmt.Println("bpfscope", version)
		return
	}

	fmt.Println("bpfscope: nothing to do yet")
}
