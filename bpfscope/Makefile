IMAGE   ?= bpfscope:dev
TOOLBOX ?= bpfscope-toolbox:dev
TOOLS   ?= bpfscope-tools:dev
NAME    ?= bpfscope
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
ARGS    ?=

# Allocate a TTY only when there is one (so `make run` also works from scripts/CI).
TTY := $(shell [ -t 0 ] && echo -it)

# Everything that touches eBPF runs with the same view of the kernel:
#   --privileged            CAP_BPF/CAP_PERFMON/CAP_SYS_ADMIN, writable /sys
#   --pid=host              see (and trace) processes outside the container
#   /sys/fs/bpf             the host's bpffs, so pinned objects are shared
#   /sys/kernel/tracing     tracefs, for tracepoints and trace_pipe
BPF_FLAGS := --privileged --pid=host \
	-v /sys/fs/bpf:/sys/fs/bpf \
	-v /sys/kernel/tracing:/sys/kernel/tracing

.PHONY: build tools toolbox vmlinux run shell exec host-shell clean

## build: compile the BPF object and the Go CLI inside Docker
build:
	docker build --build-arg VERSION=$(VERSION) -t $(IMAGE) .

## tools: build the image with just bpftool, bpftrace, strace, ps
tools:
	docker build --target tools -t $(TOOLS) .

## vmlinux: dump the Docker host kernel's BTF to bpf/vmlinux/<arch>/vmlinux.h
# Run once per architecture (or to pick up types from a newer kernel), then commit.
vmlinux: tools
	@set -e; \
	arch=$$(docker run --rm $(TOOLS) uname -m | sed -e 's/aarch64/arm64/' -e 's/x86_64/x86/'); \
	mkdir -p bpf/vmlinux/$$arch; \
	docker run --rm $(TOOLS) bpftool btf dump file /sys/kernel/btf/vmlinux format c > bpf/vmlinux/$$arch/vmlinux.h.tmp; \
	mv bpf/vmlinux/$$arch/vmlinux.h.tmp bpf/vmlinux/$$arch/vmlinux.h; \
	echo "wrote bpf/vmlinux/$$arch/vmlinux.h"

## toolbox: build the image with the CLI plus bpftool, bpftrace, ps
toolbox:
	docker build --build-arg VERSION=$(VERSION) --target toolbox -t $(TOOLBOX) .

## run: run the CLI (pass flags via ARGS="...")
run: build
	docker run --rm $(TTY) --name $(NAME) $(BPF_FLAGS) $(IMAGE) $(ARGS)

## shell: interactive shell with the CLI and BPF tools, same privileges as `run`
shell: toolbox
	docker run --rm -it --hostname bpfscope-toolbox $(BPF_FLAGS) $(TOOLBOX)

## exec: open a shell inside the container started by `make run`
exec:
	docker exec -it $(NAME) bash

## host-shell: root shell in the Docker host's namespaces (the Linux VM itself)
host-shell:
	docker run --rm -it --privileged --pid=host debian:trixie-slim \
		nsenter -t 1 -m -u -i -n -p -- sh

clean:
	-docker image rm $(IMAGE) $(TOOLBOX) $(TOOLS)
