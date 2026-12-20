# ebpf-labs

A collection of eBPF apps in Go. Each app is a tutorial plus a demo.

## Goal of each app

- Pick one or two narrow eBPF concepts (e.g. ring buffers, CO-RE, kprobes vs
  fentry, map pinning) and go deep on them by building a practical application.
  Don't survey many features shallowly.
- Code and READMEs should teach: explain *why* things are done a certain way
  and how the kernel and user-space parts interact, not just what the code does.

## Repo structure

- The root `README.md` describes the patterns every app shares (build
  pipeline, generated files, vmlinux.h, make targets). Each app's README covers
  only what is specific to that app and links to the root for the rest.

- One top-level directory per app. Nothing is shared between apps (no common
  Go module, Makefile include or Dockerfile). Duplication is intentional.
- When adding an app, add a row to the apps table in the root `README.md`.
- `bpfscope/` is the reference layout for new apps:
  - `bpf/*.bpf.c`: kernel side (C)
  - `gen.go`: the `go:generate` directive for bpf2go
  - `main.go` (and friends): user side (Go)
  - `Dockerfile`, `Makefile`, `README.md`

## Stack

- Go with [cilium/ebpf](https://github.com/cilium/ebpf) (ebpf-go).
- `bpf2go` is pinned as a Go tool in each app's `go.mod` and run as
  `go tool bpf2go`.
- Its generated `*_bpfel.go` and `*_bpfel.o` files are committed together (the
  `.go` file embeds the `.o`), so readers can study them. Every app's
  `Makefile` has a `generate` target that writes them; `make build` runs it
  first. The Docker build compiles the committed files and never regenerates
  them. After changing BPF C code, commit the regenerated files with it.

## Docker only

- Everything builds and runs in Docker. Don't assume Go, clang or bpftool on
  the host. Run Go commands such as `go mod tidy` in a `golang` container with
  the app directory mounted.
- Keep code and docs host-agnostic: the Docker host is "a Linux kernel with
  BTF". Don't mention a specific VM or OS.
- Each app's `Makefile` has the same targets: `build`, `run` (with
  `ARGS="..."`), `generate`, `shell` (toolbox with the app plus bpftool,
  bpftrace and strace), `exec`, `host-shell`, `vmlinux`, `clean`.
- `run` and `shell` share the same flags: `--privileged --pid=host` plus bind
  mounts of `/sys/fs/bpf` and `/sys/kernel/tracing`. A privileged container
  doesn't get those two mounts by default.

## Kernel types and CO-RE

- BPF C code includes `"vmlinux.h"`, never the kernel's own headers
  (`<linux/*.h>`).
- The `bpf/vmlinux.h` wrapper picks `bpf/vmlinux/<arch>/vmlinux.h`, which comes
  from `make vmlinux`. These headers are committed.
- bpf2go compiles only for the architecture being built (`-target $GOARCH`),
  because vmlinux.h is specific to one architecture.

## Testing and inspection

- eBPF objects live in the kernel, not in a container. To inspect a running
  app, use `make run` in one terminal and `make shell` in another (for example
  `bpftool prog list`, `bpftool map dump`, or reading `trace_pipe`).
- Tests that load BPF programs need privileges. Run them with `docker run`
  (same flags as `run`), never inside `docker build`.
