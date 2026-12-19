# ebpf-labs

A collection of bespoke, self-contained eBPF apps written in Go with
[ebpf-go](https://github.com/cilium/ebpf). Each top-level directory is its own
app, written as a tutorial plus demo; nothing is shared between them.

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


## Kernel types: `vmlinux.h`

The BPF C code gets kernel types (`struct task_struct`, `struct sock`, …) from
`vmlinux.h`, a header dumped from the kernel's BTF rather than the kernel's own
headers. With CO-RE (Compile Once, Run Everywhere), libbpf-style loaders such as
ebpf-go fix up field offsets at load time. So the header doesn't need to match
the kernel the program runs on, only its architecture.

The headers live in `bpf/vmlinux/<arch>/vmlinux.h` and are committed. The
wrapper `bpf/vmlinux.h` picks one, and `bpf2go` compiles only for the
architecture being built. To (re)generate the header for the Docker host's
architecture:

```sh
make vmlinux
```

## Running the applications

Each app has the same `make` targets:

| Target            | What it does                                                    |
|-------------------|-----------------------------------------------------------------|
| `make run`        | Build the app and run it (pass flags via `ARGS="..."`)          |
| `make shell`      | Toolbox shell with the app plus `bpftool` and `bpftrace`        |
| `make exec`       | Shell inside the running `make run` container                   |
| `make host-shell` | Root shell in the Docker host (the Linux VM)                    |

`make run` starts the container with `--privileged` (eBPF needs `CAP_BPF`,
`CAP_PERFMON` and friends) and `--pid=host` (so later chapters can trace host
processes). It also bind-mounts the host's bpffs (`/sys/fs/bpf`) and tracefs
(`/sys/kernel/tracing`), which a privileged container doesn't get by default.
The BPF programs run in the kernel of the Docker host, which must be Linux with
BTF available (`/sys/kernel/btf/vmlinux`).

eBPF objects belong to the kernel, not to a container, so `make shell` (run with
the same privileges and mounts) sees everything the app loads. Run `make run` in
one terminal and inspect it from `make shell` in another. See an app's README
for details.
