# ---- build stage: clang compiles the BPF C code, Go builds the CLI ----
FROM golang:1.27-trixie AS build

# libbpf-dev provides <bpf/bpf_helpers.h> and friends; kernel types come from
# the committed bpf/vmlinux.h (see `make vmlinux`).
RUN apt-get update \
 && apt-get install -y --no-install-recommends clang llvm libbpf-dev \
 && rm -rf /var/lib/apt/lists/*

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
ARG VERSION=dev
RUN go generate ./... \
 && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o /out/bpfscope .

# ---- tools stage: bpftool, bpftrace, ps (no CLI, so `make vmlinux` can use it
# before the BPF code compiles) ----
FROM debian:trixie-slim AS tools
RUN apt-get update \
 && apt-get install -y --no-install-recommends bpftool bpftrace strace procps less \
 && rm -rf /var/lib/apt/lists/*

# ---- toolbox stage: tools plus the CLI (make shell) ----
FROM tools AS toolbox
COPY --from=build /out/bpfscope /usr/local/bin/bpfscope
CMD ["bash"]

# ---- runtime stage (default target): just the CLI ----
FROM debian:trixie-slim
COPY --from=build /out/bpfscope /usr/local/bin/bpfscope
ENTRYPOINT ["/usr/local/bin/bpfscope"]
