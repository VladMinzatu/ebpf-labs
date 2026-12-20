package main

// bpf2go compiles bpf/bpfscope.bpf.c with clang and generates Go bindings
// (bpfscope_<arch>_bpfel.go) plus the embedded ELF object (bpfscope_<arch>_bpfel.o).
// It runs via `make generate` (also part of `make build`); the generated files
// are committed so they can be read alongside the C and Go code.
//
// -target $GOARCH builds only for the architecture being compiled, because
// bpf/vmlinux.h describes one architecture's kernel types (see bpf/vmlinux.h).
//
//go:generate go tool bpf2go -tags linux -target $GOARCH bpfscope bpf/bpfscope.bpf.c -- -O2 -g -Wall
