package main

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"time"

	"github.com/cilium/ebpf"
	"github.com/cilium/ebpf/link"
	"github.com/cilium/ebpf/rlimit"
)

// runExecCount loads the BPF objects, attaches count_exec to the
// sched_process_exec tracepoint and prints the exec_counts map every second
// until ctx is cancelled.
func runExecCount(ctx context.Context) error {
	// Kernels before 5.11 charge BPF memory to RLIMIT_MEMLOCK, which is tiny
	// by default. On newer kernels this is a no-op.
	if err := rlimit.RemoveMemlock(); err != nil {
		return fmt.Errorf("removing memlock rlimit: %w", err)
	}

	// Load: parse the embedded ELF object, create the map, then load the
	// program (the verifier checks it here), with map references fixed up to
	// the new map. Both are file descriptors owned by this process.
	var objs bpfscopeObjects
	if err := loadBpfscopeObjects(&objs, nil); err != nil {
		var verr *ebpf.VerifierError
		if errors.As(err, &verr) {
			return fmt.Errorf("loading BPF objects: %+v", verr) // full verifier log
		}
		return fmt.Errorf("loading BPF objects: %w", err)
	}
	defer objs.Close()

	// Attach: a loaded program does nothing until it's attached to a hook.
	// The link is the attachment; closing it (or exiting) detaches the program.
	tp, err := link.Tracepoint("sched", "sched_process_exec", objs.CountExec, nil)
	if err != nil {
		return fmt.Errorf("attaching tracepoint: %w", err)
	}
	defer tp.Close()

	clear := isTerminal(os.Stdout)
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil
		case now := <-ticker.C:
			counts, err := readExecCounts(objs.ExecCounts)
			if err != nil {
				return err
			}
			if clear {
				fmt.Print("\033[H\033[2J") // cursor home, clear screen
			}
			printExecCounts(os.Stdout, now, counts)
		}
	}
}

type execCount struct {
	comm  string
	count uint64
}

// readExecCounts walks the whole map from user space. The BPF program keeps
// writing while we iterate, so this is a near-consistent snapshot, not an
// atomic one.
func readExecCounts(m *ebpf.Map) ([]execCount, error) {
	var (
		key    [16]byte // char[TASK_COMM_LEN]
		value  uint64
		counts []execCount
	)
	iter := m.Iterate()
	for iter.Next(&key, &value) {
		counts = append(counts, execCount{comm: commString(key[:]), count: value})
	}
	if err := iter.Err(); err != nil {
		return nil, fmt.Errorf("reading exec_counts: %w", err)
	}

	slices.SortFunc(counts, func(a, b execCount) int {
		return cmp.Or(cmp.Compare(b.count, a.count), cmp.Compare(a.comm, b.comm))
	})
	return counts, nil
}

func printExecCounts(w io.Writer, now time.Time, counts []execCount) {
	var total uint64
	for _, c := range counts {
		total += c.count
	}
	fmt.Fprintf(w, "%s  %d execs, %d commands (Ctrl-C to stop)\n\n",
		now.Format(time.TimeOnly), total, len(counts))

	fmt.Fprintf(w, "%8s  %s\n", "COUNT", "COMMAND")
	for _, c := range counts {
		fmt.Fprintf(w, "%8d  %s\n", c.count, c.comm)
	}
	fmt.Fprintln(w)
}

// commString converts a NUL-padded C string to a Go string.
func commString(b []byte) string {
	if i := bytes.IndexByte(b, 0); i >= 0 {
		b = b[:i]
	}
	return string(b)
}

func isTerminal(f *os.File) bool {
	fi, err := f.Stat()
	return err == nil && fi.Mode()&os.ModeCharDevice != 0
}
