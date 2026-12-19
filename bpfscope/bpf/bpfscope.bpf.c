// SPDX-License-Identifier: GPL-2.0
//
// Kernel side of bpfscope.
//
// For now this is a placeholder program that exists only to prove the
// toolchain works end to end: clang compiles it to BPF bytecode, bpf2go embeds
// the resulting ELF object into Go, and the Go binary can (later) load it.
// It is not loaded or attached by the CLI yet.

// vmlinux.h holds every type in the kernel (dumped from its BTF), so we never
// need the kernel's own headers. Combined with CO-RE, the program still loads
// on kernels whose struct layouts differ from the one the header came from.
#include "vmlinux.h"
#include <bpf/bpf_helpers.h>

SEC("tracepoint/syscalls/sys_enter_execve")
int noop(void *ctx)
{
	return 0;
}

// Programs that use GPL-only helpers must declare a GPL-compatible license.
char LICENSE[] SEC("license") = "GPL";
