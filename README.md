# ebpf-labs

A collection of bespoke, self-contained eBPF apps written in Go with
[ebpf-go](https://github.com/cilium/ebpf). Each top-level directory is its own
app, written as a tutorial plus demo; nothing is shared between them.

Everything builds and runs in Docker: `cd <app> && make run`.

| App                     | What it shows                                              |
|-------------------------|------------------------------------------------------------|
| [bpfscope](bpfscope/)   | How the components of an eBPF application work together    |



## How the builds work

Everything happens inside `docker build`, so the host needs only Docker:

1. `go generate` runs `bpf2go` (pinned as a Go tool in `go.mod`).
2. `bpf2go` calls clang to compile BPF C source files to BPF bytecode, once
   per target architecture (`amd64`, `arm64`).
3. It writes `<app>_<arch>_bpfel.o` (the ELF object) and
   `<app>_<arch>_bpfel.go` (typed Go wrappers that embed that object).
4. `go build` produces one static binary with the BPF object embedded.

## Running the applications

`make run` starts the container with `--privileged` (eBPF needs `CAP_BPF`,
`CAP_PERFMON` and friends) and `--pid=host` (so later chapters can trace host
processes). The BPF programs run in the kernel of the Docker host, which must be
Linux with BTF available (`/sys/kernel/btf/vmlinux`).
