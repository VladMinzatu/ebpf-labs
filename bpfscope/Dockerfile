# ---- toolchain stage: Go + clang + libbpf headers (used by `make generate`) ----
FROM golang:1.27-trixie AS toolchain

# libbpf-dev provides <bpf/bpf_helpers.h> and friends; kernel types come from
# the committed bpf/vmlinux.h (see `make vmlinux`).
RUN apt-get update \
 && apt-get install -y --no-install-recommends clang llvm libbpf-dev \
 && rm -rf /var/lib/apt/lists/*

WORKDIR /src

# ---- build stage: compile the CLI from the committed sources ----
# The bpf2go outputs (bpfscope_<arch>_bpfel.go/.o) are committed and produced by
# `make generate`, so this stage only runs `go build`: the image contains
# exactly the BPF object that's in git.
FROM toolchain AS build

COPY go.mod go.sum ./
RUN go mod download

COPY . .
ARG VERSION=dev
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o /out/bpfscope .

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
