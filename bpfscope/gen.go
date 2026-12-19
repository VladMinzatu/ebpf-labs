package main

// bpf2go compiles bpf/bpfscope.bpf.c with clang and generates Go bindings
// (bpfscope_<arch>_bpfel.go) plus the embedded ELF object (bpfscope_<arch>_bpfel.o).
// It runs inside the Docker build; the generated files are not committed.
//
//go:generate go tool bpf2go -tags linux -target amd64,arm64 bpfscope bpf/bpfscope.bpf.c -- -O2 -g -Wall
