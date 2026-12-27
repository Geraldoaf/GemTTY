package vt

/*
#cgo CFLAGS: -I${SRCDIR}/../../third_party/libghostty-vt/include
#cgo LDFLAGS: -L${SRCDIR}/../../third_party/libghostty-vt/lib -lghostty-vt -Wl,-rpath,${SRCDIR}/../../third_party/libghostty-vt/lib
#include "ghostty_bridge.h"
*/
import "C"

import (
	"net/url"
	"runtime"
	"runtime/cgo"
	"strings"
	"sync"
	"unsafe"
)

// Key represents a physical key code for libghostty-vt's KeyEncoder.
type Key uint32

const (
	KeyUnidentified Key = C.GHOSTTY_KEY_UNIDENTIFIED
	KeyBackslash    Key = C.GHOSTTY_KEY_BACKSLASH
	KeyBracketLeft  Key = C.GHOSTTY_KEY_BRACKET_LEFT
	KeyBracketRight Key = C.GHOSTTY_KEY_BRACKET_RIGHT
	KeyA            Key = C.GHOSTTY_KEY_A
	KeyBackspace    Key = C.GHOSTTY_KEY_BACKSPACE
	KeyEnter        Key = C.GHOSTTY_KEY_ENTER
	KeySpace        Key = C.GHOSTTY_KEY_SPACE
	KeyTab          Key = C.GHOSTTY_KEY_TAB
	KeyDelete       Key = C.GHOSTTY_KEY_DELETE
	KeyEnd          Key = C.GHOSTTY_KEY_END
	KeyHome         Key = C.GHOSTTY_KEY_HOME
	KeyInsert       Key = C.GHOSTTY_KEY_INSERT
	KeyPageDown     Key = C.GHOSTTY_KEY_PAGE_DOWN
	KeyPageUp       Key = C.GHOSTTY_KEY_PAGE_UP
	KeyArrowDown    Key = C.GHOSTTY_KEY_ARROW_DOWN
	KeyArrowLeft    Key = C.GHOSTTY_KEY_ARROW_LEFT
	KeyArrowRight   Key = C.GHOSTTY_KEY_ARROW_RIGHT
	KeyArrowUp      Key = C.GHOSTTY_KEY_ARROW_UP
	KeyEscape       Key = C.GHOSTTY_KEY_ESCAPE
	KeyF1           Key = C.GHOSTTY_KEY_F1
	KeyF2           Key = C.GHOSTTY_KEY_F2
	KeyF3           Key = C.GHOSTTY_KEY_F3
	KeyF4           Key = C.GHOSTTY_KEY_F4
	KeyF5           Key = C.GHOSTTY_KEY_F5
	KeyF6           Key = C.GHOSTTY_KEY_F6
	KeyF7           Key = C.GHOSTTY_KEY_F7
	KeyF8           Key = C.GHOSTTY_KEY_F8
	KeyF9           Key = C.GHOSTTY_KEY_F9
	KeyF10          Key = C.GHOSTTY_KEY_F10
	KeyF11          Key = C.GHOSTTY_KEY_F11
	KeyF12          Key = C.GHOSTTY_KEY_F12
)

// KeyMod represents modifier flags for KeyEncoder.
type KeyMod uint32

const (
	ModNone  KeyMod = 0
	ModShift KeyMod = C.GHOSTTY_MODS_SHIFT
	ModCtrl  KeyMod = C.GHOSTTY_MODS_CTRL
	ModAlt   KeyMod = C.GHOSTTY_MODS_ALT
	ModSuper KeyMod = C.GHOSTTY_MODS_SUPER
)

// KeyAction represents press/repeat/release for KeyEncoder.
type KeyAction uint32

const (
	KeyRelease KeyAction = C.GHOSTTY_KEY_ACTION_RELEASE
	KeyPress   KeyAction = C.GHOSTTY_KEY_ACTION_PRESS
	KeyRepeat  KeyAction = C.GHOSTTY_KEY_ACTION_REPEAT
)

// MouseAction represents press/release/motion for MouseEncoder.
type MouseAction uint32

const (
	MousePress   MouseAction = C.GHOSTTY_MOUSE_ACTION_PRESS
	MouseRelease MouseAction = C.GHOSTTY_MOUSE_ACTION_RELEASE
	MouseMotion  MouseAction = C.GHOSTTY_MOUSE_ACTION_MOTION
)

// MouseButton represents a mouse button for MouseEncoder.
type MouseButton int32

const (
	MouseButtonNone   MouseButton = -1
	MouseButtonLeft   MouseButton = C.GHOSTTY_MOUSE_BUTTON_LEFT
	MouseButtonRight  MouseButton = C.GHOSTTY_MOUSE_BUTTON_RIGHT
	MouseButtonMiddle MouseButton = C.GHOSTTY_MOUSE_BUTTON_MIDDLE
)

// ModeFlag represents active terminal mode flags.
type ModeFlag uint32

const (
	ModeAltScreen ModeFlag = 1 << iota
	ModeAppCursor
	ModeBracketedPaste
	ModeMouseButton
	ModeMouseMotion
	ModeMouseAny
	ModeMouseSGR
	ModeSyncOutput
)

type eventKind uint8

const (
	eventReply eventKind = iota
	eventClipboard
	eventAPC
	eventOSC
	eventReset
	eventBell
	eventClearScrollback
	eventProgress
	eventNotification
)

type terminalEvent struct {
	kind  eventKind
	code  int
	code2 int
	str   string
	str2  string
	data  []byte
}

// Terminal is a thread-safe VT500-compatible terminal emulator backed by libghostty-vt.
type Terminal struct {
	mu sync.Mutex

	// OnReply is an optional callback invoked with terminal responses such as
	// DSR cursor position reports and DA device attributes.
	OnReply func([]byte)

	// OnClipboard is an optional callback invoked when OSC 52 sets clipboard data.
	OnClipboard func(selection string, data []byte)

	// OnAPC is an optional callback invoked when an APC sequence (ESC _ ... ESC \) completes.
	OnAPC func(body []byte)

	// OnOSC is an optional callback invoked for custom OSC sequences (such as OSC 1337).
	OnOSC func(code int, payload string)

	// OnReset is an optional callback invoked when RIS (ESC c) resets the terminal.
	OnReset func()

	// OnBell is an optional callback invoked when BEL (0x07) is received.
	OnBell func()

	// OnClearScrollback is an optional callback invoked when CSI 3 J (ED 3)
	// requests clearing the scrollback buffer.
	OnClearScrollback func()

	// OnProgress is an optional callback invoked on OSC 9;4 progress reports.
	// state matches GhosttyTerminalProgressState (0=remove, 1=set, 2=error, 3=indeterminate, 4=pause).
	OnProgress func(state int, progress int)

	// OnNotification is an optional callback invoked on OSC 9 / OSC 777 desktop notifications.
	OnNotification func(title, body string)

	gt       C.GhosttyTerminal
	rs       C.GhosttyRenderState
	rowIter  C.GhosttyRenderStateRowIterator
	rowCells C.GhosttyRenderStateRowCells
	keyEnc   C.GhosttyKeyEncoder
	keyEv    C.GhosttyKeyEvent
	mouseEnc C.GhosttyMouseEncoder
	mouseEv  C.GhosttyMouseEvent
	handle   cgo.Handle
	closed   bool

	cols          int
	rows          int
	passwordInput bool

	title string
	cwd   string

	renderDirty bool
	cCells      []C.GemttyCell
	cells       []Cell

	scanner       escapeScanner
	pendingEvents []terminalEvent

	// OSC 8 hyperlink registry
	activeLinkID uint32
	links        []string
	linkByURI    map[string]uint32
}

// New creates a new Terminal with the given dimensions in columns and rows.
func New(cols, rows int) *Terminal {
	if cols < 1 {
		cols = 80
	}
	if rows < 1 {
		rows = 24
	}

	t := &Terminal{
		cols:        cols,
		rows:        rows,
		renderDirty: true,
		links:       []string{""},
		linkByURI:   make(map[string]uint32),
	}

	if res := C.ghostty_terminal_new(nil, &t.gt, C.uint16_t(cols), C.uint16_t(rows)); res != C.GHOSTTY_SUCCESS {
		panic("vt: ghostty_terminal_new failed")
	}
	if res := C.ghostty_render_state_new(nil, &t.rs); res != C.GHOSTTY_SUCCESS {
		C.ghostty_terminal_free(t.gt)
		panic("vt: ghostty_render_state_new failed")
	}
	if res := C.ghostty_render_state_row_iterator_new(nil, &t.rowIter); res != C.GHOSTTY_SUCCESS {
		C.ghostty_render_state_free(t.rs)
		C.ghostty_terminal_free(t.gt)
		panic("vt: ghostty_render_state_row_iterator_new failed")
	}
	if res := C.ghostty_render_state_row_cells_new(nil, &t.rowCells); res != C.GHOSTTY_SUCCESS {
		C.ghostty_render_state_row_iterator_free(t.rowIter)
		C.ghostty_render_state_free(t.rs)
		C.ghostty_terminal_free(t.gt)
		panic("vt: ghostty_render_state_row_cells_new failed")
	}
	_ = C.ghostty_key_encoder_new(nil, &t.keyEnc)
	_ = C.ghostty_key_event_new(nil, &t.keyEv)
	_ = C.ghostty_mouse_encoder_new(nil, &t.mouseEnc)
	_ = C.ghostty_mouse_event_new(nil, &t.mouseEv)

	t.handle = cgo.NewHandle(t)
	C.gemtty_set_callbacks(t.gt, C.uintptr_t(t.handle))
	t.ensureBuffersLocked(cols, rows)

	runtime.SetFinalizer(t, (*Terminal).Close)
	return t
}

// Close frees the underlying libghostty-vt resources. It is safe to call multiple times.
func (t *Terminal) Close() {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.closed {
		return
	}
	t.closed = true
	runtime.SetFinalizer(t, nil)

	if t.mouseEv != nil {
		C.ghostty_mouse_event_free(t.mouseEv)
		t.mouseEv = nil
	}
	if t.mouseEnc != nil {
		C.ghostty_mouse_encoder_free(t.mouseEnc)
		t.mouseEnc = nil
	}
	if t.keyEv != nil {
		C.ghostty_key_event_free(t.keyEv)
		t.keyEv = nil
	}
	if t.keyEnc != nil {
		C.ghostty_key_encoder_free(t.keyEnc)
		t.keyEnc = nil
	}
	if t.rowCells != nil {
		C.ghostty_render_state_row_cells_free(t.rowCells)
		t.rowCells = nil
	}
	if t.rowIter != nil {
		C.ghostty_render_state_row_iterator_free(t.rowIter)
		t.rowIter = nil
	}
	if t.rs != nil {
		C.ghostty_render_state_free(t.rs)
		t.rs = nil
	}
	if t.gt != nil {
		C.ghostty_terminal_free(t.gt)
		t.gt = nil
	}
	if t.handle != 0 {
		t.handle.Delete()
		t.handle = 0
	}
}

// Lock acquires the terminal's mutex. Callers must hold the lock when reading
// screen state via Size, Cell, Cursor, CursorVisible, Title, CWD, or Mode.
func (t *Terminal) Lock() { t.mu.Lock() }

// Unlock releases the terminal's mutex.
func (t *Terminal) Unlock() { t.mu.Unlock() }

// Size returns the current terminal width (cols) and height (rows). Caller must hold Lock().
func (t *Terminal) Size() (cols, rows int) {
	return t.cols, t.rows
}

// Cursor returns the current 0-based cursor position (x, y). Caller must hold Lock().
func (t *Terminal) Cursor() (x, y int) {
	if t.closed || t.gt == nil {
		return 0, 0
	}
	var cx, cy C.uint16_t
	var vis C.bool
	C.gemtty_get_cursor(t.gt, &cx, &cy, &vis)
	return int(cx), int(cy)
}

// CursorVisible reports whether the cursor is currently visible (DECTCEM). Caller must hold Lock().
func (t *Terminal) CursorVisible() bool {
	if t.closed || t.gt == nil {
		return false
	}
	var cx, cy C.uint16_t
	var vis C.bool
	C.gemtty_get_cursor(t.gt, &cx, &cy, &vis)
	return bool(vis)
}

// Title returns the window title set by OSC 0 or OSC 2. Caller must hold Lock().
func (t *Terminal) Title() string {
	return t.title
}

// CWD returns the current working directory set by OSC 7. Caller must hold Lock().
func (t *Terminal) CWD() string {
	return t.cwd
}

// Mode returns the active terminal mode flags. Caller must hold Lock().
func (t *Terminal) Mode() ModeFlag {
	if t.closed || t.gt == nil {
		return 0
	}
	return ModeFlag(C.gemtty_get_mode_flags(t.gt))
}

// ScrollbackRows returns the number of scrollback rows stored natively by libghostty-vt.
// Caller must hold Lock().
func (t *Terminal) ScrollbackRows() int {
	if t.closed || t.gt == nil {
		return 0
	}
	return int(C.gemtty_get_scrollback_rows(t.gt))
}

// TotalRows returns the total number of rows (scrollback + viewport) in libghostty-vt.
// Caller must hold Lock().
func (t *Terminal) TotalRows() int {
	if t.closed || t.gt == nil {
		return 0
	}
	return int(C.gemtty_get_total_rows(t.gt))
}

// ScrollOffset returns the number of lines currently scrolled up from the bottom
// (0 means pinned to the live bottom). Caller must hold Lock().
func (t *Terminal) ScrollOffset() int {
	if t.closed || t.gt == nil {
		return 0
	}
	return int(C.gemtty_get_scroll_offset(t.gt))
}

// ScrollViewport scrolls libghostty-vt's native viewport by delta rows
// (negative = up into scrollback, positive = down toward bottom).
// Caller must hold Lock().
func (t *Terminal) ScrollViewport(delta int) {
	if t.closed || t.gt == nil || delta == 0 {
		return
	}
	C.gemtty_scroll_viewport_delta(t.gt, C.intptr_t(delta))
	t.renderDirty = true
}

// ScrollToBottom pins the viewport to the live bottom. Caller must hold Lock().
func (t *Terminal) ScrollToBottom() {
	if t.closed || t.gt == nil {
		return
	}
	C.gemtty_scroll_viewport_bottom(t.gt)
	t.renderDirty = true
}

// ScrollToTop scrolls the viewport to the top of scrollback. Caller must hold Lock().
func (t *Terminal) ScrollToTop() {
	if t.closed || t.gt == nil {
		return
	}
	C.gemtty_scroll_viewport_top(t.gt)
	t.renderDirty = true
}

// ScrollPrompt scrolls the viewport by delta semantic prompts (OSC 133).
// Negative delta jumps up to previous prompts; positive jumps down.
// Caller must hold Lock().
func (t *Terminal) ScrollPrompt(delta int) {
	if t.closed || t.gt == nil || delta == 0 {
		return
	}
	C.gemtty_scroll_viewport_prompt(t.gt, C.intptr_t(delta))
	t.renderDirty = true
}

// SetScrollbackMaxLines configures libghostty-vt's native scrollback line limit.
// Thread-safe.
func (t *Terminal) SetScrollbackMaxLines(lines int) {
	if lines < 0 {
		lines = 0
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.closed || t.gt == nil {
		return
	}
	C.gemtty_set_scrollback_max_lines(t.gt, C.size_t(lines))
}

// PasswordInput reports whether libghostty-vt detects password input mode
// (e.g. echoed input disabled). Caller must hold Lock().
func (t *Terminal) PasswordInput() bool {
	if t.closed || t.gt == nil {
		return false
	}
	if t.renderDirty {
		t.syncRenderStateLocked()
	}
	return t.passwordInput
}

// MouseShape returns the active W3C/Ghostty mouse pointer shape (GhosttyMouseShape).
// Caller must hold Lock().
func (t *Terminal) MouseShape() int {
	if t.closed || t.gt == nil {
		return 0
	}
	return int(C.gemtty_get_mouse_shape(t.gt))
}

// FormatPlain returns the terminal's active screen formatted as plain text
// via libghostty-vt's native formatter. Thread-safe.
func (t *Terminal) FormatPlain() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.closed || t.gt == nil {
		return ""
	}
	var ptr *C.uint8_t
	var length C.size_t
	if C.gemtty_format_plain(t.gt, &ptr, &length) != 0 || ptr == nil {
		return ""
	}
	defer C.gemtty_free_buf(unsafe.Pointer(ptr))
	if length == 0 {
		return ""
	}
	return C.GoStringN((*C.char)(unsafe.Pointer(ptr)), C.int(length))
}

// Search runs libghostty-vt's native search for query and returns the total match count.
// Thread-safe.
func (t *Terminal) Search(query string) int {
	if query == "" {
		return 0
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.closed || t.gt == nil {
		return 0
	}
	b := []byte(query)
	return int(C.gemtty_search_count(t.gt, (*C.char)(unsafe.Pointer(&b[0])), C.size_t(len(b))))
}

// EncodeMouse encodes a mouse event using libghostty-vt's MouseEncoder synced
// from this terminal's active mouse tracking/format modes. Thread-safe.
func (t *Terminal) EncodeMouse(
	action MouseAction,
	button MouseButton,
	mods KeyMod,
	xPx, yPx float32,
	screenW, screenH, cellW, cellH uint32,
	anyButtonPressed bool,
) []byte {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.closed || t.gt == nil || t.mouseEnc == nil || t.mouseEv == nil {
		return nil
	}
	var out [64]C.uint8_t
	n := C.gemtty_encode_mouse(
		t.mouseEnc,
		t.mouseEv,
		t.gt,
		C.uint32_t(action),
		C.int32_t(button),
		C.uint32_t(mods),
		C.float(xPx),
		C.float(yPx),
		C.uint32_t(screenW),
		C.uint32_t(screenH),
		C.uint32_t(cellW),
		C.uint32_t(cellH),
		C.bool(anyButtonPressed),
		&out[0],
		C.size_t(len(out)),
	)
	if n == 0 {
		return nil
	}
	return C.GoBytes(unsafe.Pointer(&out[0]), C.int(n))
}

// PasteIsSafe reports whether data is safe to paste without confirmation
// (no embedded newlines or bracketed-paste end escapes).
func PasteIsSafe(data string) bool {
	if len(data) == 0 {
		return true
	}
	b := []byte(data)
	return bool(C.gemtty_paste_is_safe((*C.char)(unsafe.Pointer(&b[0])), C.size_t(len(b))))
}

// EncodePaste encodes text for pasting into a PTY using libghostty-vt,
// wrapping in bracketed paste escapes when bracketed is true.
func EncodePaste(data string, bracketed bool) []byte {
	if len(data) == 0 {
		return nil
	}
	b := []byte(data)
	outCap := len(b) + 32
	out := make([]byte, outCap)
	n := C.gemtty_paste_encode(
		(*C.char)(unsafe.Pointer(&b[0])),
		C.size_t(len(b)),
		C.bool(bracketed),
		(*C.uint8_t)(unsafe.Pointer(&out[0])),
		C.size_t(len(out)),
	)
	if n == 0 {
		return nil
	}
	return out[:n]
}

// EncodeFocus encodes a focus gained (CSI I) or lost (CSI O) sequence.
func EncodeFocus(focused bool) []byte {
	var out [16]C.uint8_t
	n := C.gemtty_focus_encode(C.bool(focused), &out[0], C.size_t(len(out)))
	if n == 0 {
		return nil
	}
	return C.GoBytes(unsafe.Pointer(&out[0]), C.int(n))
}

// EncodeColorScheme encodes a dark/light color scheme report (CSI ? 997 ; 1/2 n).
func EncodeColorScheme(dark bool) []byte {
	var out [32]C.uint8_t
	n := C.gemtty_color_scheme_encode(C.bool(dark), &out[0], C.size_t(len(out)))
	if n == 0 {
		return nil
	}
	return C.GoBytes(unsafe.Pointer(&out[0]), C.int(n))
}

// ScrollbackRow returns the cells of absolute row absRow in [0, TotalRows()),
// where 0 is the oldest scrollback row and TotalRows()-1 is the bottom active row.
// Caller must hold Lock().
func (t *Terminal) ScrollbackRow(absRow int) []Cell {
	if t.closed || t.gt == nil || absRow < 0 || t.cols <= 0 {
		return nil
	}
	total := t.TotalRows()
	if absRow >= total {
		return nil
	}
	cBuf := make([]C.GemttyCell, t.cols)
	if C.gemtty_read_screen_row(t.gt, C.uint32_t(absRow), C.uint16_t(t.cols), &cBuf[0]) != 0 {
		return nil
	}
	out := make([]Cell, t.cols)
	for i := 0; i < t.cols; i++ {
		cc := cBuf[i]
		var linkID uint32
		if cc.has_hyperlink != 0 && len(t.links) > 1 {
			linkID = uint32(len(t.links) - 1)
		}
		out[i] = Cell{
			Char:   rune(cc.codepoint),
			FG:     Color(cc.fg),
			BG:     Color(cc.bg),
			Attr:   Attr(cc.attr),
			LinkID: linkID,
		}
	}
	return out
}

// EncodeKey encodes a key event using libghostty-vt's KeyEncoder synced from
// this terminal's active modes (including Kitty Keyboard Protocol flags,
// DECCKM application cursor mode, etc.). Thread-safe.
func (t *Terminal) EncodeKey(key Key, mods KeyMod, action KeyAction, unshifted rune, utf8Text string) []byte {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.closed || t.gt == nil || t.keyEnc == nil || t.keyEv == nil {
		return nil
	}
	var out [128]C.uint8_t
	var utf8Ptr *C.char
	var utf8Len C.size_t
	if len(utf8Text) > 0 {
		b := []byte(utf8Text)
		utf8Ptr = (*C.char)(unsafe.Pointer(&b[0]))
		utf8Len = C.size_t(len(b))
	}
	n := C.gemtty_encode_key(
		t.keyEnc,
		t.keyEv,
		t.gt,
		C.uint32_t(key),
		C.uint32_t(mods),
		C.uint32_t(action),
		C.uint32_t(unshifted),
		utf8Ptr,
		utf8Len,
		&out[0],
		C.size_t(len(out)),
	)
	if n == 0 {
		return nil
	}
	return C.GoBytes(unsafe.Pointer(&out[0]), C.int(n))
}

// HyperlinkURI returns the URI associated with an OSC 8 LinkID.
func (t *Terminal) HyperlinkURI(id uint32) string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.HyperlinkURILocked(id)
}

// HyperlinkURILocked returns the URI associated with an OSC 8 LinkID. Caller must hold t.mu.
func (t *Terminal) HyperlinkURILocked(id uint32) string {
	if int(id) <= 0 || int(id) >= len(t.links) {
		return ""
	}
	return t.links[id]
}

func (t *Terminal) internLinkLocked(uri string) uint32 {
	if id, ok := t.linkByURI[uri]; ok {
		return id
	}
	id := uint32(len(t.links))
	t.links = append(t.links, uri)
	t.linkByURI[uri] = id
	return id
}

func (t *Terminal) ensureBuffersLocked(cols, rows int) {
	n := cols * rows
	if len(t.cCells) < n {
		t.cCells = make([]C.GemttyCell, n)
	}
	if len(t.cells) < n {
		t.cells = make([]Cell, n)
	}
}

func (t *Terminal) syncRenderStateLocked() {
	if t.closed || t.gt == nil || t.rs == nil {
		return
	}
	t.ensureBuffersLocked(t.cols, t.rows)
	var outCols, outRows C.uint16_t
	var pwInput C.bool
	var ptr *C.GemttyCell
	if len(t.cCells) > 0 {
		ptr = &t.cCells[0]
	}
	rc := C.gemtty_sync_render_state(
		t.rs,
		t.gt,
		t.rowIter,
		t.rowCells,
		ptr,
		C.uint32_t(len(t.cCells)),
		&outCols,
		&outRows,
		&pwInput,
	)
	if rc != 0 {
		return
	}
	t.passwordInput = bool(pwInput)
	cols, rows := int(outCols), int(outRows)
	if cols > 0 && rows > 0 {
		t.cols = cols
		t.rows = rows
		total := cols * rows
		if total <= len(t.cCells) && total <= len(t.cells) {
			for i := 0; i < total; i++ {
				cc := t.cCells[i]
				var linkID uint32
				if cc.has_hyperlink != 0 && len(t.links) > 1 {
					linkID = uint32(len(t.links) - 1)
				}
				var grapheme string
				if cc.grapheme_bytes > 0 {
					grapheme = C.GoStringN((*C.char)(unsafe.Pointer(&cc.grapheme_utf8[0])), C.int(cc.grapheme_bytes))
				}
				t.cells[i] = Cell{
					Char:              rune(cc.codepoint),
					Grapheme:          grapheme,
					FG:                Color(cc.fg),
					BG:                Color(cc.bg),
					Attr:              Attr(cc.attr),
					UnderlineStyle:    uint8(cc.underline_style),
					UnderlineColor:    Color(cc.underline_color),
					HasUnderlineColor: cc.has_underline_color != 0,
					LinkID:            linkID,
				}
			}
		}
	}
	t.renderDirty = false
}

// Cell returns the cell at column x, row y (0-based). Out-of-bounds
// coordinates return a default blank cell. Caller must hold Lock().
func (t *Terminal) Cell(x, y int) Cell {
	if t.closed || t.gt == nil {
		return Cell{FG: ColorDefaultFG, BG: ColorDefaultBG}
	}
	if t.renderDirty {
		t.syncRenderStateLocked()
	}
	if x < 0 || x >= t.cols || y < 0 || y >= t.rows {
		return Cell{FG: ColorDefaultFG, BG: ColorDefaultBG}
	}
	idx := y*t.cols + x
	if idx < 0 || idx >= len(t.cells) {
		return Cell{FG: ColorDefaultFG, BG: ColorDefaultBG}
	}
	return t.cells[idx]
}

// Write parses and applies VT/ANSI byte stream p to the terminal.
// Write is thread-safe and invokes optional callbacks outside the lock.
func (t *Terminal) Write(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}

	t.mu.Lock()
	if t.closed || t.gt == nil {
		t.mu.Unlock()
		return len(p), nil
	}

	t.scanner.feed(t, p)
	C.ghostty_terminal_vt_write(t.gt, (*C.uint8_t)(unsafe.Pointer(&p[0])), C.size_t(len(p)))
	t.renderDirty = true

	var events []terminalEvent
	if len(t.pendingEvents) > 0 {
		events = append([]terminalEvent(nil), t.pendingEvents...)
		t.pendingEvents = t.pendingEvents[:0]
	}
	onReply := t.OnReply
	onClipboard := t.OnClipboard
	onAPC := t.OnAPC
	onOSC := t.OnOSC
	onReset := t.OnReset
	onBell := t.OnBell
	onClearScrollback := t.OnClearScrollback
	onProgress := t.OnProgress
	onNotification := t.OnNotification
	t.mu.Unlock()

	for _, ev := range events {
		switch ev.kind {
		case eventReply:
			if onReply != nil {
				onReply(ev.data)
			}
		case eventClipboard:
			if onClipboard != nil {
				onClipboard(ev.str, ev.data)
			}
		case eventAPC:
			if onAPC != nil {
				onAPC(ev.data)
			}
		case eventOSC:
			if onOSC != nil {
				onOSC(ev.code, ev.str)
			}
		case eventReset:
			if onReset != nil {
				onReset()
			}
		case eventBell:
			if onBell != nil {
				onBell()
			}
		case eventClearScrollback:
			if onClearScrollback != nil {
				onClearScrollback()
			}
		case eventProgress:
			if onProgress != nil {
				onProgress(ev.code, ev.code2)
			}
		case eventNotification:
			if onNotification != nil {
				onNotification(ev.str, ev.str2)
			}
		}
	}

	return len(p), nil
}

// Resize resizes the terminal grid while preserving existing visible content.
// Resize is thread-safe.
func (t *Terminal) Resize(cols, rows int) {
	if cols < 1 {
		cols = 1
	}
	if rows < 1 {
		rows = 1
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.closed || t.gt == nil {
		return
	}
	if cols == t.cols && rows == t.rows {
		return
	}
	if C.ghostty_terminal_resize(t.gt, C.uint16_t(cols), C.uint16_t(rows), 0, 0) == C.GHOSTTY_SUCCESS {
		t.cols = cols
		t.rows = rows
		t.ensureBuffersLocked(cols, rows)
		t.renderDirty = true
	}
}

// CGo callback trampolines (invoked synchronously inside ghostty_terminal_vt_write while t.mu is held).

//export goOnWritePty
func goOnWritePty(handle C.uintptr_t, data *C.uint8_t, length C.size_t) {
	if handle == 0 || data == nil || length == 0 {
		return
	}
	t, ok := cgo.Handle(handle).Value().(*Terminal)
	if !ok || t == nil {
		return
	}
	cp := C.GoBytes(unsafe.Pointer(data), C.int(length))
	// When the caller handles APC (Kitty graphics) via OnAPC, suppress
	// libghostty-vt's own Kitty graphics replies to avoid duplicate responses.
	if t.OnAPC != nil && len(cp) >= 3 && cp[0] == 0x1b && cp[1] == '_' && cp[2] == 'G' {
		return
	}
	t.pendingEvents = append(t.pendingEvents, terminalEvent{
		kind: eventReply,
		data: cp,
	})
}

//export goOnBell
func goOnBell(handle C.uintptr_t) {
	if handle == 0 {
		return
	}
	t, ok := cgo.Handle(handle).Value().(*Terminal)
	if !ok || t == nil {
		return
	}
	t.pendingEvents = append(t.pendingEvents, terminalEvent{kind: eventBell})
}

//export goOnReset
func goOnReset(handle C.uintptr_t) {
	if handle == 0 {
		return
	}
	t, ok := cgo.Handle(handle).Value().(*Terminal)
	if !ok || t == nil {
		return
	}
	t.scanner.reset()
	t.activeLinkID = 0
	t.title = ""
	t.pendingEvents = append(t.pendingEvents, terminalEvent{kind: eventReset})
}

//export goOnTitleChanged
func goOnTitleChanged(handle C.uintptr_t) {
	if handle == 0 {
		return
	}
	t, ok := cgo.Handle(handle).Value().(*Terminal)
	if !ok || t == nil || t.gt == nil {
		return
	}
	var ptr *C.char
	var length C.size_t
	C.gemtty_get_title(t.gt, &ptr, &length)
	if ptr != nil && length > 0 {
		t.title = C.GoStringN(ptr, C.int(length))
	} else {
		t.title = ""
	}
}

//export goOnPwdChanged
func goOnPwdChanged(handle C.uintptr_t) {
	if handle == 0 {
		return
	}
	t, ok := cgo.Handle(handle).Value().(*Terminal)
	if !ok || t == nil || t.gt == nil {
		return
	}
	var ptr *C.char
	var length C.size_t
	C.gemtty_get_pwd(t.gt, &ptr, &length)
	if ptr != nil && length > 0 {
		raw := C.GoStringN(ptr, C.int(length))
		t.cwd = normalizeOSC7URI(raw)
	} else {
		t.cwd = ""
	}
}

//export goOnClipboardWrite
func goOnClipboardWrite(handle C.uintptr_t, location C.int, data *C.uint8_t, length C.size_t) {
	if handle == 0 {
		return
	}
	t, ok := cgo.Handle(handle).Value().(*Terminal)
	if !ok || t == nil {
		return
	}
	sel := "c"
	if location == C.GHOSTTY_CLIPBOARD_LOCATION_SELECTION {
		sel = "p"
	}
	var cp []byte
	if data != nil && length > 0 {
		cp = C.GoBytes(unsafe.Pointer(data), C.int(length))
	}
	t.pendingEvents = append(t.pendingEvents, terminalEvent{
		kind: eventClipboard,
		str:  sel,
		data: cp,
	})
}

//export goOnProgress
func goOnProgress(handle C.uintptr_t, state C.int, progress C.int) {
	if handle == 0 {
		return
	}
	t, ok := cgo.Handle(handle).Value().(*Terminal)
	if !ok || t == nil {
		return
	}
	t.pendingEvents = append(t.pendingEvents, terminalEvent{
		kind:  eventProgress,
		code:  int(state),
		code2: int(progress),
	})
}

//export goOnNotification
func goOnNotification(handle C.uintptr_t, title *C.uint8_t, titleLen C.size_t, body *C.uint8_t, bodyLen C.size_t) {
	if handle == 0 {
		return
	}
	t, ok := cgo.Handle(handle).Value().(*Terminal)
	if !ok || t == nil {
		return
	}
	var titleStr, bodyStr string
	if title != nil && titleLen > 0 {
		titleStr = C.GoStringN((*C.char)(unsafe.Pointer(title)), C.int(titleLen))
	}
	if body != nil && bodyLen > 0 {
		bodyStr = C.GoStringN((*C.char)(unsafe.Pointer(body)), C.int(bodyLen))
	}
	t.pendingEvents = append(t.pendingEvents, terminalEvent{
		kind: eventNotification,
		str:  titleStr,
		str2: bodyStr,
	})
}

func normalizeOSC7URI(raw string) string {
	// Strip file://hostname prefix and percent-decode path to match GemTty's CWD() convention.
	path := raw
	if strings.HasPrefix(path, "file://") {
		rest := path[len("file://"):]
		if idx := strings.IndexByte(rest, '/'); idx >= 0 {
			path = rest[idx:]
		}
	}
	if unescaped, err := url.PathUnescape(path); err == nil {
		return unescaped
	}
	return path
}
