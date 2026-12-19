// SPDX-License-Identifier: GPL-2.0
//
// Kernel side of bpfscope: count successful exec()s per command name.
//
// The pieces, and who owns them:
//   - exec_counts (a BPF map) lives in the kernel. This program writes it;
//     the Go CLI reads it via the bpf() syscall.
//   - count_exec (a BPF program) is loaded by the Go CLI, checked by the
//     verifier, and attached to a tracepoint through a BPF link.

// vmlinux.h holds every type in the kernel (dumped from its BTF), so we never
// need the kernel's own headers. Combined with CO-RE, the program still loads
// on kernels whose struct layouts differ from the one the header came from.
#include "vmlinux.h"
#include <bpf/bpf_helpers.h>

// Command name (task->comm, at most TASK_COMM_LEN bytes incl. NUL) -> number
// of successful execs. TASK_COMM_LEN comes from vmlinux.h.
//
// A plain hash map is fine for a demo; once it holds max_entries distinct
// names, new names are silently not counted. (BPF_MAP_TYPE_LRU_HASH would
// evict old entries instead.)
struct {
	__uint(type, BPF_MAP_TYPE_HASH);
	__uint(max_entries, 10240);
	__type(key, char[TASK_COMM_LEN]);
	__type(value, __u64);
} exec_counts SEC(".maps");

// sched:sched_process_exec fires only once an exec has *succeeded* (the old
// program image is gone), whatever syscall started it: execve, execveat or
// fexecve. Tracing the execve syscall exit instead would mean filtering out
// failures ourselves. By the time this fires, the task already has its new
// comm, so bpf_get_current_comm() returns the new command name.
SEC("tracepoint/sched/sched_process_exec")
int count_exec(void *ctx)
{
	char comm[TASK_COMM_LEN] = {};
	bpf_get_current_comm(comm, sizeof(comm));

	// Common case: the name is already in the map. Several CPUs may run this
	// program at once, so the increment must be atomic.
	__u64 *count = bpf_map_lookup_elem(&exec_counts, comm);
	if (count) {
		__sync_fetch_and_add(count, 1);
		return 0;
	}

	// First exec of this name. BPF_NOEXIST makes the insert fail if another
	// CPU inserted the same name since our lookup; then we add to theirs.
	__u64 one = 1;
	if (bpf_map_update_elem(&exec_counts, comm, &one, BPF_NOEXIST) != 0) {
		count = bpf_map_lookup_elem(&exec_counts, comm);
		if (count)
			__sync_fetch_and_add(count, 1);
	}
	return 0;
}

// Programs that use GPL-only helpers must declare a GPL-compatible license.
char LICENSE[] SEC("license") = "GPL";
