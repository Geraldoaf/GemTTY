package session

import (
	"fmt"
	"os"
	"strings"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

func TestForegroundProcessDetection(t *testing.T) {
	ls, err := newLocalSession(24, 80, "/bin/bash", "")
	if err != nil {
		t.Fatalf("newLocalSession failed: %v", err)
	}
	defer ls.Close()

	shellPid := ls.cmd.Process.Pid
	t.Logf("shellPid=%d", shellPid)

	// Wait briefly for bash prompt
	time.Sleep(300 * time.Millisecond)
	if _, err := ls.Write([]byte("sleep 2\n")); err != nil {
		t.Fatalf("Write failed: %v", err)
	}
	time.Sleep(400 * time.Millisecond)

	// Inspect raw kernel values
	var pgrp int32
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, ls.ptmx.Fd(), syscall.TIOCGPGRP, uintptr(unsafe.Pointer(&pgrp)))
	tpgid := readProcTPGID(shellPid)
	childrenBytes, _ := os.ReadFile(fmt.Sprintf("/proc/%d/task/%d/children", shellPid, shellPid))
	t.Logf("ioctl pgrp=%d errno=%v, readProcTPGID=%d, children=%q", pgrp, errno, tpgid, strings.TrimSpace(string(childrenBytes)))

	if pgrp > 0 {
		c, _ := os.ReadFile(fmt.Sprintf("/proc/%d/comm", pgrp))
		t.Logf("comm(pgrp=%d)=%q", pgrp, strings.TrimSpace(string(c)))
	}
	if tpgid > 0 {
		c, _ := os.ReadFile(fmt.Sprintf("/proc/%d/comm", tpgid))
		t.Logf("comm(tpgid=%d)=%q", tpgid, strings.TrimSpace(string(c)))
	}
	for _, f := range strings.Fields(string(childrenBytes)) {
		c, _ := os.ReadFile(fmt.Sprintf("/proc/%s/comm", f))
		t.Logf("comm(child=%s)=%q", f, strings.TrimSpace(string(c)))
	}

	got := ls.ForegroundProcess()
	t.Logf("ForegroundProcess()=%q", got)
	if got != "sleep" {
		t.Fatalf("expected %q, got %q", "sleep", got)
	}
}
