# ebpf-labs

A collection of bespoke, self-contained eBPF apps written in Go with
[ebpf-go](https://github.com/cilium/ebpf). Each top-level directory is its own
app, written as a tutorial plus demo; nothing is shared between them.

| App                     | What it shows                                              |
|-------------------------|------------------------------------------------------------|
| [bpfscope](bpfscope/)   | How the components of an eBPF application work together    |

## How the builds work

Everything runs in Docker, so the host needs only Docker:

1. `make generate` runs `go generate` in a toolchain container, which runs
   `bpf2go` (pinned as a Go tool in `go.mod`).
2. `bpf2go` calls clang to compile the BPF C code to BPF bytecode for the
   Docker host's architecture.
3. It writes `<app>_<arch>_bpfel.o` (the ELF object) and
   `<app>_<arch>_bpfel.go` (typed Go wrappers that embed that object) into the
   app directory. Both are committed, so you can read them next to the source.
4. `docker build` runs `go build` on the committed files and produces one
   static binary with the BPF object embedded.

`make build` (and so `make run`) runs `make generate` first. The output is
deterministic, so a diff in the generated files always means the C code
changed.

### The generated files

The two files go together. The `.go` file embeds the `.o` with `//go:embed`, so
it doesn't compile without it. They're committed so you can study them, and
so the Docker build compiles exactly what's in git:

- `<app>_<arch>_bpfel.o`: the compiled BPF programs and map definitions, as an
  ELF object. Inspect it with `llvm-objdump -d` or `bpftool`.
- `<app>_<arch>_bpfel.go`: Go bindings. They embed the object and define typed
  structs (`<app>Objects`, `<app>Programs`, `<app>Maps`) whose fields are named
  after the C symbols.

Their life cycle, from source to kernel:

1. **Generated** by `make generate` (`go generate`, then `bpf2go`, then clang).
   This happens only when you run it, never inside the Docker build or at run
   time.
2. **Embedded** by `go build`: `//go:embed` copies the ELF bytes into the
   binary. From then on the `.o` file isn't needed. The binary runs on its own.
3. **Referenced** at run time by `load<App>Objects`. It parses the embedded
   bytes into a `CollectionSpec` (programs, maps, BTF, relocations), then asks
   the kernel to create the maps and load the programs with `bpf()` syscalls.
   The verifier checks each program during this step.
4. **No longer needed** once loading returns. The kernel holds its own copies,
   and the app refers to them only by file descriptor. The spec becomes
   garbage, though the raw bytes stay in the binary. The kernel objects live as
   long as something references them: the app's fds (released by `Close()` or
   process exit), a link, or a pin in `/sys/fs/bpf`.

The generated Go file has a `//go:build <arch> && linux` constraint. A build for
another architecture therefore finds no `load<App>Objects` at all. To add an
architecture, run `make vmlinux` and `make generate` on a Docker host of that
architecture and commit the results.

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
| `make generate`   | Regenerate the bpf2go files (also run by `make build`)          |
| `make vmlinux`    | Dump the Docker host kernel's types to `bpf/vmlinux/<arch>/`    |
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
