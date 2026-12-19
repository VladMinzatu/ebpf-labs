# bpfscope

A small Go CLI that shows how the parts of an eBPF-powered application fit
together.

## Usage

```sh
make build              # build the image
make run                # build, then run with the privileges eBPF needs
make run ARGS=-version  # pass flags to the CLI
```
