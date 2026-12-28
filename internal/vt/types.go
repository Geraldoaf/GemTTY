package vt

/*
#cgo CFLAGS: -I${SRCDIR}/../../third_party/libghostty-vt/include
#cgo LDFLAGS: -L${SRCDIR}/../../third_party/libghostty-vt/lib -lghostty-vt -Wl,-rpath,${SRCDIR}/../../third_party/libghostty-vt/lib
#include "ghostty_bridge.h"
*/
import "C"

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
