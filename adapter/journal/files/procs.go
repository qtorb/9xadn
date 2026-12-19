package files

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"strconv"
)

// Process states the lock check can tell apart.
const (
	procUnknown = iota // the process table cannot tell: never break
	procGone
	procRunning
)

// procs is the process table, replaced in tests.
type procs interface {
	self() Owner
	start(pid int) (uint64, int)
}

// system reads Linux's /proc. Elsewhere every answer is procUnknown and an
// orphan lock is never broken.
type system struct{}

func (system) self() Owner {
	host, _ := os.Hostname()
	start, _ := system{}.start(os.Getpid())
	return Owner{PID: os.Getpid(), Host: host, Start: start}
}

// start returns the start time of pid (field 22 of /proc/<pid>/stat).
func (system) start(pid int) (uint64, int) {
	if _, err := os.Stat("/proc/self/stat"); err != nil {
		return 0, procUnknown
	}
	raw, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	if errors.Is(err, fs.ErrNotExist) {
		return 0, procGone
	}
	if err != nil {
		return 0, procUnknown
	}
	// The command name, field 2, is in parentheses and may hold spaces.
	i := bytes.LastIndexByte(raw, ')')
	if i < 0 {
		return 0, procUnknown
	}
	f := bytes.Fields(raw[i+1:]) // fields 3, 4, …
	if len(f) < 20 {
		return 0, procUnknown
	}
	if f[0][0] == 'Z' || f[0][0] == 'X' {
		return 0, procGone // a zombie or dead process holds nothing
	}
	n, err := strconv.ParseUint(string(f[19]), 10, 64)
	if err != nil || n == 0 {
		return 0, procUnknown
	}
	return n, procRunning
}
