# bpfscope

A small Go CLI that shows how the parts of an eBPF-powered application fit
together.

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

## Usage

```sh
make build              # build the image
make run                # build, then run with the privileges eBPF needs
make run ARGS=-version  # pass flags to the CLI
```

## Inspecting the environment

```sh
make shell
```

```sh
root@bpfscope-toolbox:/# uname -r
7.2.12-orbstack-00394-gbecdd6130068
```

```sh
root@bpfscope-toolbox:/# ls -l /sys/kernel/btf/vmlinux
-r--r--r-- 1 root root 5281178 Dec 19 09:44 /sys/kernel/btf/vmlinux
```

```sh
root@bpfscope-toolbox:/# mount | grep -E 'bpf|tracefs'
bpf on /sys/fs/bpf type bpf (rw,nosuid,nodev,noexec,relatime,mode=700)
tracefs on /sys/kernel/tracing type tracefs (rw,nosuid,nodev,noexec,relatime)
```

```sh
root@bpfscope-toolbox:/# ls /sys/kernel/tracing/events/sched/sched_process_exec
enable	filter	format	id  trigger
```

```sh
root@bpfscope-toolbox:/# getconf PAGESIZE
4096
root@bpfscope-toolbox:/# sysctl kernel.unprivileged_bpf_disabled
kernel.unprivileged_bpf_disabled = 2
```