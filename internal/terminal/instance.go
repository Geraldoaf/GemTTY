package terminal

import (
	"bytes"
	"fmt"
	"gemtty/internal/session"
	"gemtty/internal/vt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	rl "gemtty/internal/gfx"
)

type SearchMatch struct {
	AbsRow   int
	StartCol int
	EndCol   int
}

type CursorConfig struct {
	Style   string
	Blink   bool
	Focused bool
}

type resolvedCell struct {
	ch                rune
	grapheme          string
	fg                rl.Color
	bg                rl.Color
	underline         bool
	underlineStyle    uint8
	underlineColor    rl.Color
	hasUnderlineColor bool
	strikethrough     bool
	bold              bool
	italic            bool
	wide              bool
}

type Instance struct {
	Session        session.Stream
	VT             *vt.Terminal
	Cols           int
	Rows           int
	charW          atomic.Int32
	charH          atomic.Int32
	lineBuilder    strings.Builder
	rowBuf         []resolvedCell
	parser         *streamParser
	imgMgr         *imageManager
	glyphMgr       *glyphManager
	lastByteWasEsc bool
	exited         atomic.Bool
	resizeMu       sync.Mutex
	resizeTimer    *time.Timer
	pendingRows    int
	pendingCols    int
	resizeClosed   bool
	passwordPrompt atomic.Bool
	promptTail     string
	selection      Selection

	searchMatches []SearchMatch
	searchCurrent int

	hoverLinkRow   int
	hoverLinkStart int
	hoverLinkEnd   int
	hoverLinkOn    bool

	cursorCfg CursorConfig
	bellAt    atomic.Int64

	progressState  atomic.Int32
	progressValue  atomic.Int32
	OnNotification func(title, body string)
}

func NewInstance(sess session.Stream, cols, rows int) *Instance {
	inst := &Instance{
		Session:   sess,
		VT:        vt.New(cols, rows),
		Cols:      cols,
		Rows:      rows,
		rowBuf:    make([]resolvedCell, cols),
		parser:    newStreamParser(),
		imgMgr:    newImageManager(),
		glyphMgr:  newGlyphManager(),
		cursorCfg: CursorConfig{Style: "block", Blink: true, Focused: true},
	}
	inst.attachVTCallbacks()
	inst.charW.Store(10)
	inst.charH.Store(20)

	go func() {
		defer func() {
			inst.exited.Store(true)
			rl.Wake()
		}()
		buf := make([]byte, 32*1024)
		for {
			n, err := inst.Session.Read(buf)
			if err != nil {
				return
			}
			inst.writeVT(buf[:n])
			rl.Wake()
		}
	}()

	return inst
}

func (inst *Instance) attachVTCallbacks() {
	inst.VT.OnReply = func(b []byte) {
		if inst.Session != nil {
			_, _ = inst.Session.Write(b)
		}
	}
	inst.VT.OnAPC = func(body []byte) {
		if len(body) > 0 && body[0] == 'G' {
			inst.parser.handleKittyAPC(body[1:], inst.handleImageCommand)
			return
		}
		if bytes.HasPrefix(body, []byte("25a1;")) && inst.glyphMgr != nil {
			inst.glyphMgr.handleAPC(body, func(resp []byte) {
				if inst.Session != nil {
					_, _ = inst.Session.Write(resp)
				}
			})
		}
	}
	inst.VT.OnOSC = func(code int, payload string) {
		if code == 1337 && strings.HasPrefix(payload, "File=") {
			parseOSC1337File([]byte(payload[len("File="):]), inst.handleImageCommand)
		}
	}
	inst.VT.OnReset = func() {
		inst.parser.resetKittyChunk()
		inst.imgMgr.deleteAll()
		if inst.glyphMgr != nil {
			inst.glyphMgr.Clear()
		}
	}
	inst.VT.OnClearScrollback = func() {
		inst.selection.Clear()
	}
	inst.VT.OnBell = func() {
		inst.bellAt.Store(time.Now().UnixMilli())
	}
	inst.VT.OnProgress = func(state, progress int) {
		inst.progressState.Store(int32(state))
		inst.progressValue.Store(int32(progress))
	}
	inst.VT.OnNotification = func(title, body string) {
		if inst.OnNotification != nil {
			inst.OnNotification(title, body)
		}
	}
}

func (inst *Instance) Progress() (state int, percent int) {
	return int(inst.progressState.Load()), int(inst.progressValue.Load())
}

func (inst *Instance) MouseShape() int {
	if inst.VT == nil {
		return 0
	}
	inst.VT.Lock()
	shape := inst.VT.MouseShape()
	inst.VT.Unlock()
	return shape
}

func (inst *Instance) ScrollPrompt(delta int) {
	if inst.VT == nil {
		return
	}
	inst.VT.Lock()
	if inst.VT.Mode()&vt.ModeAltScreen == 0 {
		inst.VT.ScrollPrompt(delta)
	}
	inst.VT.Unlock()
}

func (inst *Instance) SendFocus(focused bool) {
	if inst.Session == nil || inst.VT == nil {
		return
	}
	if seq := vt.EncodeFocus(focused); len(seq) > 0 {
		_, _ = inst.Session.Write(seq)
	}
}

func (inst *Instance) LastBellTime() time.Time {
	ms := inst.bellAt.Load()
	if ms <= 0 {
		return time.Time{}
	}
	return time.UnixMilli(ms)
}

func (inst *Instance) Exited() bool {
	return inst.exited.Load()
}

func (inst *Instance) BracketedPaste() bool {
	inst.VT.Lock()
	mode := inst.VT.Mode()
	inst.VT.Unlock()
	return mode&vt.ModeBracketedPaste != 0
}

func (inst *Instance) MouseReporting() bool {
	inst.VT.Lock()
	mode := inst.VT.Mode()
	inst.VT.Unlock()
	return mode&(vt.ModeMouseButton|vt.ModeMouseMotion|vt.ModeMouseAny) != 0
}

func (inst *Instance) PasswordPromptActive() bool {
	if inst.VT != nil {
		inst.VT.Lock()
		pwd := inst.VT.PasswordInput()
		inst.VT.Unlock()
		if pwd {
			return true
		}
	}
	return inst.passwordPrompt.Load()
}

func (inst *Instance) ClearPasswordPrompt() {
	inst.passwordPrompt.Store(false)
	inst.promptTail = ""
}

func (inst *Instance) SendMouseSGR(btn, col, row int, release bool) {
	if inst.Session == nil {
		return
	}
	suffix := 'M'
	if release {
		suffix = 'm'
	}
	_, _ = inst.Session.Write([]byte(fmt.Sprintf("\x1b[<%d;%d;%d%c", btn, col+1, row+1, suffix)))
}

func (inst *Instance) SetCursorConfig(cfg CursorConfig) {
	inst.cursorCfg = cfg
}

func (inst *Instance) ForegroundProcess() string {
	if fp, ok := inst.Session.(interface{ ForegroundProcess() string }); ok {
		return fp.ForegroundProcess()
	}
	return ""
}

func (inst *Instance) IsBusy() bool {
	if fp, ok := inst.Session.(interface{ ForegroundProcess() string }); ok {
		return fp.ForegroundProcess() != ""
	}
	return false
}

func (inst *Instance) Title() string {
	if fp, ok := inst.Session.(interface{ ForegroundProcess() string }); ok {
		if proc := fp.ForegroundProcess(); proc != "" {
			return proc
		}
	}

	inst.VT.Lock()
	t := strings.TrimSpace(inst.VT.Title())
	inst.VT.Unlock()
	if t != "" {
		if at := strings.IndexByte(t, '@'); at >= 0 {
			if colon := strings.IndexByte(t[at:], ':'); colon >= 0 {
				pathPart := strings.TrimSpace(t[at+colon+1:])
				if pathPart == "~" || pathPart == "" {
					return "~"
				}
				return filepath.Base(pathPart)
			}
		}
		return t
	}

	if wd := inst.WorkingDir(); wd != "" {
		if home, err := os.UserHomeDir(); err == nil && wd == home {
			return "~"
		}
		return filepath.Base(wd)
	}
	if inst.Session != nil {
		return inst.Session.Title()
	}
	return "Gemtty"
}

func (inst *Instance) SetCellSize(charWidth, charHeight int) {
	if charWidth > 0 {
		inst.charW.Store(int32(charWidth))
	}
	if charHeight > 0 {
		inst.charH.Store(int32(charHeight))
	}
}

func (inst *Instance) Resize(cols, rows int) {
	if cols < 5 {
		cols = 5
	}
	if rows < 2 {
		rows = 2
	}
	if cols == inst.Cols && rows == inst.Rows {
		return
	}
	inst.Cols = cols
	inst.Rows = rows
	if cap(inst.rowBuf) < cols {
		inst.rowBuf = make([]resolvedCell, cols)
	} else {
		inst.rowBuf = inst.rowBuf[:cols]
	}
	inst.VT.Resize(cols, rows)

	const resizeDebounce = 50 * time.Millisecond
	inst.resizeMu.Lock()
	if inst.resizeClosed || inst.exited.Load() {
		inst.resizeMu.Unlock()
		return
	}
	inst.pendingRows = rows
	inst.pendingCols = cols
	if inst.resizeTimer != nil {
		inst.resizeTimer.Reset(resizeDebounce)
	} else {
		inst.resizeTimer = time.AfterFunc(resizeDebounce, func() {
			inst.resizeMu.Lock()
			if inst.resizeClosed || inst.exited.Load() {
				inst.resizeMu.Unlock()
				return
			}
			pr, pc := inst.pendingRows, inst.pendingCols
			inst.resizeTimer = nil
			inst.resizeMu.Unlock()
			if inst.Session != nil {
				_ = inst.Session.Resize(pr, pc)
			}
		})
	}
	inst.resizeMu.Unlock()
}

func (inst *Instance) WorkingDir() string {
	if inst.Session == nil {
		return ""
	}
	return inst.Session.WorkingDir()
}

func (inst *Instance) Close() {
	inst.resizeMu.Lock()
	inst.resizeClosed = true
	if inst.resizeTimer != nil {
		inst.resizeTimer.Stop()
		inst.resizeTimer = nil
	}
	inst.resizeMu.Unlock()

	_ = inst.Session.Close()
	inst.imgMgr.close()
	inst.imgMgr.unloadAll()
	if inst.glyphMgr != nil {
		inst.glyphMgr.UnloadAll()
	}
}
