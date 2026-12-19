# ---- build stage: clang compiles the BPF C code, Go builds the CLI ----
FROM golang:1.27-trixie AS build

RUN apt-get update \
 && apt-get install -y --no-install-recommends clang llvm libbpf-dev linux-libc-dev \
 && rm -rf /var/lib/apt/lists/* \
 # <linux/bpf.h> includes <asm/types.h>, which Debian keeps under an
 # arch-specific directory that clang's BPF target doesn't search.
 && ln -sf "/usr/include/$(uname -m)-linux-gnu/asm" /usr/include/asm

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
ARG VERSION=dev
RUN go generate ./... \
 && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o /out/bpfscope .

# ---- toolbox stage: the CLI plus tools for poking at the kernel (make shell) ----
FROM debian:trixie-slim AS toolbox
RUN apt-get update \
 && apt-get install -y --no-install-recommends bpftool bpftrace procps less \
 && rm -rf /var/lib/apt/lists/*
COPY --from=build /out/bpfscope /usr/local/bin/bpfscope
CMD ["bash"]

# ---- runtime stage (default target): just the CLI ----
FROM debian:trixie-slim
COPY --from=build /out/bpfscope /usr/local/bin/bpfscope
ENTRYPOINT ["/usr/local/bin/bpfscope"]
