// SPDX-License-Identifier: GPL-2.0
//
// Kernel side of bpfscope.
//
// For now this is a placeholder program that exists only to prove the
// toolchain works end to end: clang compiles it to BPF bytecode, bpf2go embeds
// the resulting ELF object into Go, and the Go binary can (later) load it.
// It is not loaded or attached by the CLI yet.

#include <linux/bpf.h>
#include <bpf/bpf_helpers.h>

SEC("tracepoint/syscalls/sys_enter_execve")
int noop(void *ctx)
{
	return 0;
}

// Programs that use GPL-only helpers must declare a GPL-compatible license.
char LICENSE[] SEC("license") = "GPL";
