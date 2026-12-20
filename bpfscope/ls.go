package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"text/tabwriter"

	"github.com/cilium/ebpf"
	"github.com/cilium/ebpf/link"
)

// runLs lists every BPF program, map and link in the kernel, not just ours,
// and how they connect:
//
//   - a link attaches one program to one hook (a tracepoint, a cgroup, ...)
//   - a program uses some maps
//   - a process holds file descriptors to some of these objects
//
// Everything comes from ebpf-go's discovery APIs, plus /proc for the fds.

// users collects "who refers to object ID n" while we scan.
type users map[uint32][]string

func (u users) add(id uint32, who string) { u[id] = append(u[id], who) }

func (u users) String(id uint32) string {
	if len(u[id]) == 0 {
		return "-"
	}
	return strings.Join(u[id], ", ")
}

type progRow struct {
	id    ebpf.ProgramID
	info  *ebpf.ProgramInfo
	maps  []ebpf.MapID
	stats *ebpf.ProgramStats
}

type mapRow struct {
	id   ebpf.MapID
	info *ebpf.MapInfo
}

func runLs(w io.Writer) error {
	progs, err := listPrograms()
	if err != nil {
		return err
	}
	maps, err := listMaps()
	if err != nil {
		return err
	}
	links, err := listLinks()
	if err != nil {
		return err
	}

	// Who refers to what: links to programs, programs to maps, processes to
	// anything they hold an fd for.
	progUsers, mapUsers, linkUsers := users{}, users{}, users{}
	for _, l := range links {
		progUsers.add(uint32(l.Program), fmt.Sprintf("link %d", l.ID))
	}
	for _, p := range progs {
		for _, m := range p.maps {
			mapUsers.add(uint32(m), fmt.Sprintf("prog %d", p.id))
		}
	}
	if err := scanProcessFDs(progUsers, mapUsers, linkUsers); err != nil {
		return err
	}

	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintf(tw, "PROGRAMS (%d)\n", len(progs))
	fmt.Fprintln(tw, "ID\tTYPE\tNAME\tMAPS\tRUNS\tUSED BY")
	for _, p := range progs {
		fmt.Fprintf(tw, "%d\t%s\t%s\t%s\t%s\t%s\n", p.id, p.info.Type, orDash(p.info.Name),
			joinIDs(p.maps), runs(p.stats), progUsers.String(uint32(p.id)))
	}
	fmt.Fprintf(tw, "\t\t\t\t\t\nMAPS (%d)\n", len(maps))
	fmt.Fprintln(tw, "ID\tTYPE\tNAME\tKEY/VALUE/MAX\t\tUSED BY")
	for _, m := range maps {
		fmt.Fprintf(tw, "%d\t%s\t%s\t%d/%d/%d\t\t%s\n", m.id, m.info.Type, orDash(m.info.Name),
			m.info.KeySize, m.info.ValueSize, m.info.MaxEntries, mapUsers.String(uint32(m.id)))
	}
	fmt.Fprintf(tw, "\t\t\t\t\t\nLINKS (%d)\n", len(links))
	fmt.Fprintln(tw, "ID\tTYPE\tPROG\tATTACHED TO\t\tUSED BY")
	for _, l := range links {
		fmt.Fprintf(tw, "%d\t%s\t%d\t%s\t\t%s\n", l.ID, linkType(l.Type), l.Program,
			linkTarget(l), linkUsers.String(uint32(l.ID)))
	}
	if err := tw.Flush(); err != nil {
		return err
	}
	fmt.Fprintln(w, `
USED BY "-": nothing visible from here refers to it. Either the kernel holds
it directly (attached without a link, e.g. tc or BPF_PROG_ATTACH to a cgroup,
or part of a registered struct_ops), or a process outside our PID namespace
has it open.`)
	return nil
}

// listPrograms walks the kernel's program IDs. IDs are global: any process with
// CAP_SYS_ADMIN can turn one into a new fd for that object (NewProgramFromID),
// read its info, and close the fd again.
func listPrograms() ([]progRow, error) {
	var rows []progRow
	var id ebpf.ProgramID
	for {
		var err error
		id, err = ebpf.ProgramGetNextID(id)
		if errors.Is(err, os.ErrNotExist) {
			return rows, nil // no more IDs
		} else if err != nil {
			return nil, fmt.Errorf("next program ID: %w", err)
		}
		prog, err := ebpf.NewProgramFromID(id)
		if errors.Is(err, os.ErrNotExist) {
			continue // freed between GetNextID and here
		} else if err != nil {
			return nil, fmt.Errorf("program %d: %w", id, err)
		}
		info, err := prog.Info()
		if err != nil {
			prog.Close()
			return nil, fmt.Errorf("program %d info: %w", id, err)
		}
		maps, _ := info.MapIDs()
		// Run counts are only collected while kernel.bpf_stats_enabled=1.
		stats, _ := prog.Stats()
		prog.Close()
		rows = append(rows, progRow{id: id, info: info, maps: maps, stats: stats})
	}
}

// listMaps is the same walk for maps.
func listMaps() ([]mapRow, error) {
	var rows []mapRow
	var id ebpf.MapID
	for {
		var err error
		id, err = ebpf.MapGetNextID(id)
		if errors.Is(err, os.ErrNotExist) {
			return rows, nil
		} else if err != nil {
			return nil, fmt.Errorf("next map ID: %w", err)
		}
		m, err := ebpf.NewMapFromID(id)
		if errors.Is(err, os.ErrNotExist) {
			continue
		} else if err != nil {
			return nil, fmt.Errorf("map %d: %w", id, err)
		}
		info, err := m.Info()
		m.Close()
		if err != nil {
			return nil, fmt.Errorf("map %d info: %w", id, err)
		}
		rows = append(rows, mapRow{id: id, info: info})
	}
}

// listLinks uses link.Iterator, which wraps the same GetNextID + NewFromID loop.
func listLinks() ([]*link.Info, error) {
	var rows []*link.Info
	var it link.Iterator
	defer it.Close()
	for it.Next() {
		info, err := it.Link.Info()
		if err != nil {
			return nil, fmt.Errorf("link %d info: %w", it.ID, err)
		}
		rows = append(rows, info)
	}
	return rows, it.Err()
}

// scanProcessFDs finds BPF objects held open by processes. A BPF fd is an
// anonymous inode: /proc/<pid>/fd/<n> links to "anon_inode:bpf-prog",
// "anon_inode:bpf-map" or "anon_inode:bpf_link", and /proc/<pid>/fdinfo/<n>
// has the object's ID. (ebpf-go uses the same readlink trick on its own fds
// to tell what kind of object an fd is.) We only see processes in our PID
// namespace, which is why the Makefile runs us with --pid=host.
func scanProcessFDs(progs, maps, links users) error {
	procs, err := os.ReadDir("/proc")
	if err != nil {
		return err
	}
	self := os.Getpid()
	for _, p := range procs {
		pid, err := strconv.Atoi(p.Name())
		if err != nil || pid == self {
			continue
		}
		fdDir := filepath.Join("/proc", p.Name(), "fd")
		fds, err := os.ReadDir(fdDir)
		if err != nil {
			continue // exited, or not ours to read
		}
		comm := ""
		for _, fd := range fds {
			target, err := os.Readlink(filepath.Join(fdDir, fd.Name()))
			if err != nil {
				continue
			}
			var key string
			var u users
			switch target {
			case "anon_inode:bpf-prog":
				key, u = "prog_id", progs
			case "anon_inode:bpf-map":
				key, u = "map_id", maps
			case "anon_inode:bpf_link":
				key, u = "link_id", links
			default:
				continue
			}
			id, ok := fdinfoField(filepath.Join("/proc", p.Name(), "fdinfo", fd.Name()), key)
			if !ok {
				continue
			}
			if comm == "" {
				b, _ := os.ReadFile(filepath.Join("/proc", p.Name(), "comm"))
				comm = strings.TrimSpace(string(b))
			}
			u.add(id, fmt.Sprintf("%s[%d] fd %s", comm, pid, fd.Name()))
		}
	}
	return nil
}

// fdinfoField reads "key:\tvalue" from a /proc/<pid>/fdinfo/<fd> file.
func fdinfoField(path, key string) (uint32, bool) {
	f, err := os.Open(path)
	if err != nil {
		return 0, false
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		k, v, ok := strings.Cut(sc.Text(), ":")
		if ok && k == key {
			n, err := strconv.ParseUint(strings.TrimSpace(v), 10, 32)
			return uint32(n), err == nil
		}
	}
	return 0, false
}

// linkTarget describes the hook a link attaches its program to. Link.Info()
// returns type-specific details for each kind of link.
func linkTarget(info *link.Info) string {
	switch {
	case info.PerfEvent() != nil && info.PerfEvent().Tracepoint() != nil:
		return "tracepoint " + info.PerfEvent().Tracepoint().Tracepoint
	case info.Tracing() != nil:
		return fmt.Sprintf("btf type %d", info.Tracing().TargetBtfId)
	case info.Cgroup() != nil:
		return fmt.Sprintf("cgroup %d", info.Cgroup().CgroupId)
	case info.NetNs() != nil:
		return fmt.Sprintf("netns %d", info.NetNs().NetnsInode)
	}
	return "-"
}

func linkType(t link.Type) string {
	if s, ok := linkTypeNames[t]; ok {
		return s
	}
	return strconv.Itoa(int(t))
}

var linkTypeNames = map[link.Type]string{
	link.UnspecifiedType:   "unspec",
	link.RawTracepointType: "raw_tracepoint",
	link.TracingType:       "tracing",
	link.CgroupType:        "cgroup",
	link.IterType:          "iter",
	link.NetNsType:         "netns",
	link.XDPType:           "xdp",
	link.PerfEventType:     "perf_event",
	link.KprobeMultiType:   "kprobe_multi",
	link.TCXType:           "tcx",
	link.UprobeMultiType:   "uprobe_multi",
	link.NetfilterType:     "netfilter",
	link.NetkitType:        "netkit",
	link.StructOpsType:     "struct_ops",
}

func runs(s *ebpf.ProgramStats) string {
	if s == nil || s.RunCount == 0 {
		return "-"
	}
	return strconv.FormatUint(s.RunCount, 10)
}

func joinIDs(ids []ebpf.MapID) string {
	if len(ids) == 0 {
		return "-"
	}
	s := make([]string, len(ids))
	for i, id := range slices.Sorted(slices.Values(ids)) {
		s[i] = strconv.Itoa(int(id))
	}
	return strings.Join(s, ",")
}

func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}
