IMAGE   ?= bpfscope:dev
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
ARGS    ?=

# Allocate a TTY only when there is one (so `make run` also works from scripts/CI).
TTY := $(shell [ -t 0 ] && echo -it)

.PHONY: build run clean

## build: compile the BPF object and the Go CLI inside Docker
build:
	docker build --build-arg VERSION=$(VERSION) -t $(IMAGE) .

## run: run the CLI with the privileges eBPF needs (pass flags via ARGS="...")
# --privileged grants CAP_BPF/CAP_PERFMON/CAP_SYS_ADMIN and a writable /sys;
# --pid=host lets us see host processes once we start tracing them.
run: build
	docker run --rm $(TTY) --privileged --pid=host $(IMAGE) $(ARGS)

clean:
	-docker image rm $(IMAGE)
