package session

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"github.com/creack/pty"
)

const cwdProbeInterval = 250 * time.Millisecond

type localSession struct {
	ptmx       *os.File
	cmd        *exec.Cmd
	name       string
	initialDir string

	dirMu        sync.Mutex
	cachedDir    string
	lastDirRead  time.Time
	cachedProc   string
	lastProcRead time.Time
}

func newLocalSession(rows, cols int, shell, workDir string) (*localSession, error) {
	if shell == "" {
		shell = os.Getenv("SHELL")
	}
	if shell == "" {
		shell = "/bin/bash"
	}

	initialDir := ""
	if workDir != "" {
		if info, err := os.Stat(workDir); err == nil && info.IsDir() {
			initialDir = filepath.Clean(workDir)
		}
	}
	if initialDir == "" {
		if wd, err := os.Getwd(); err == nil && wd != "" {
			initialDir = filepath.Clean(wd)
		}
	}

	cmd := exec.Command(shell)
	if initialDir != "" {
		cmd.Dir = initialDir
	}
	env := make([]string, 0, len(os.Environ())+2)
	for _, e := range os.Environ() {
		if strings.HasPrefix(e, "GESH_ACTIVE=") {
			continue
		}
		env = append(env, e)
	}
	cmd.Env = append(env, "TERM=xterm-256color", "COLORTERM=truecolor")

	ptmx, err := pty.StartWithSize(cmd, &pty.Winsize{
		Rows: uint16(rows),
		Cols: uint16(cols),
	})
	if err != nil {
		return nil, err
	}

	// Evita processos zumbis quando o shell encerrar
	go func() {
		_ = cmd.Wait()
	}()

	return &localSession{
		ptmx:       ptmx,
		cmd:        cmd,
		name:       "Local (" + shell + ")",
		initialDir: initialDir,
		cachedDir:  initialDir,
	}, nil
}

func (session *localSession) Read(buf []byte) (int, error)  { return session.ptmx.Read(buf) }
func (session *localSession) Write(buf []byte) (int, error) { return session.ptmx.Write(buf) }
func (session *localSession) Title() string { return session.name }

func (session *localSession) ForegroundProcess() string {
	session.dirMu.Lock()
	defer session.dirMu.Unlock()

	if time.Since(session.lastProcRead) < cwdProbeInterval {
		return session.cachedProc
	}
	session.lastProcRead = time.Now()
	session.cachedProc = ""

	if session.ptmx == nil || session.cmd == nil || session.cmd.Process == nil {
		return ""
	}
	shellPid := session.cmd.Process.Pid
	var pgrp int32
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, session.ptmx.Fd(), syscall.TIOCGPGRP, uintptr(unsafe.Pointer(&pgrp)))
	if errno != 0 || pgrp <= 0 || int(pgrp) == shellPid {
		if tpgid := readProcTPGID(shellPid); tpgid > 0 {
			pgrp = int32(tpgid)
		}
	}
	if pgrp <= 0 || int(pgrp) == shellPid {
		if childPid := findActiveDescendant(shellPid); childPid > 0 {
			pgrp = int32(childPid)
		} else {
			return ""
		}
	}
	comm, err := os.ReadFile(fmt.Sprintf("/proc/%d/comm", pgrp))
	if err != nil {
		return ""
	}
	proc := strings.TrimSpace(string(comm))
	if isShellProc(proc) {
		return ""
	}
	if isWrapperProc(proc) {
		if unwrapped := unwrapCmdlineProc(int(pgrp)); unwrapped != "" {
			proc = unwrapped
		}
	}
	session.cachedProc = proc
	return session.cachedProc
}

func isShellProc(name string) bool {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "sh", "bash", "zsh", "fish", "dash", "ash", "ksh", "tcsh", "csh", "nu", "gesh":
		return true
	}
	return false
}

// findActiveDescendant walks /proc/<pid>/task/<pid>/children from the shell
// root and returns the deepest/latest non-shell descendant PID, or 0 when idle.
// This handles wrapper/custom shells (like gesh) that keep child processes in
// the same process group as the shell.
func findActiveDescendant(rootPid int) int {
	active := 0
	var walk func(pid, depth int)
	walk = func(pid, depth int) {
		if depth > 6 {
			return
		}
		data, err := os.ReadFile(fmt.Sprintf("/proc/%d/task/%d/children", pid, pid))
		if err != nil {
			return
		}
		fields := strings.Fields(string(data))
		// Check children from newest (last) to oldest.
		for i := len(fields) - 1; i >= 0; i-- {
			child, err := strconv.Atoi(fields[i])
			if err != nil || child <= 0 {
				continue
			}
			commBytes, err := os.ReadFile(fmt.Sprintf("/proc/%d/comm", child))
			if err == nil {
				comm := strings.TrimSpace(string(commBytes))
				if comm != "" && !isShellProc(comm) {
					active = child
					return
				}
			}
			walk(child, depth+1)
			if active != 0 {
				return
			}
		}
	}
	walk(rootPid, 0)
	return active
}

// readProcTPGID reads the foreground process group ID (field 8, index 5 after ')')
// directly from /proc/<pid>/stat, which works reliably on Linux even when ioctl on
// the PTY master returns the shell pid.
func readProcTPGID(pid int) int {
	data, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
	if err != nil {
		return 0
	}
	s := string(data)
	closeIdx := strings.LastIndexByte(s, ')')
	if closeIdx < 0 || closeIdx+2 >= len(s) {
		return 0
	}
	fields := strings.Fields(s[closeIdx+2:])
	if len(fields) < 6 {
		return 0
	}
	tpgid, err := strconv.Atoi(fields[5])
	if err != nil {
		return 0
	}
	return tpgid
}

func isWrapperProc(name string) bool {
	switch strings.ToLower(name) {
	case "sudo", "doas", "env", "time", "watch", "nice", "ionice", "timeout":
		return true
	}
	return false
}

func unwrapCmdlineProc(pid int) string {
	data, err := os.ReadFile(fmt.Sprintf("/proc/%d/cmdline", pid))
	if err != nil || len(data) == 0 {
		return ""
	}
	parts := strings.Split(string(data), "\x00")
	// Skip argv[0] (the wrapper itself), flags, and KEY=VAL env assignments.
	for i := 1; i < len(parts); i++ {
		arg := strings.TrimSpace(parts[i])
		if arg == "" || strings.HasPrefix(arg, "-") || strings.Contains(arg, "=") {
			continue
		}
		return filepath.Base(arg)
	}
	return ""
}

func (session *localSession) WorkingDir() string {
	session.dirMu.Lock()
	defer session.dirMu.Unlock()

	if session.cachedDir != "" && time.Since(session.lastDirRead) < cwdProbeInterval {
		return session.cachedDir
	}

	session.lastDirRead = time.Now()
	if session.cmd != nil && session.cmd.Process != nil {
		procCwd := fmt.Sprintf("/proc/%d/cwd", session.cmd.Process.Pid)
		if targetDir, err := os.Readlink(procCwd); err == nil && targetDir != "" {
			session.cachedDir = filepath.Clean(targetDir)
			return session.cachedDir
		}
	}

	if session.cachedDir != "" {
		return session.cachedDir
	}
	return session.initialDir
}

func (session *localSession) Resize(rows, cols int) error {
	return pty.Setsize(session.ptmx, &pty.Winsize{
		Rows: uint16(rows),
		Cols: uint16(cols),
	})
}

func (session *localSession) Close() error {
	if session.cmd.Process != nil {
		_ = session.cmd.Process.Kill()
	}
	return session.ptmx.Close()
}
