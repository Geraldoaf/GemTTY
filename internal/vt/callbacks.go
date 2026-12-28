package vt

/*
#cgo CFLAGS: -I${SRCDIR}/../../third_party/libghostty-vt/include
#cgo LDFLAGS: -L${SRCDIR}/../../third_party/libghostty-vt/lib -lghostty-vt -Wl,-rpath,${SRCDIR}/../../third_party/libghostty-vt/lib
#include "ghostty_bridge.h"
*/
import "C"

import (
	"net/url"
	"runtime/cgo"
	"strings"
	"unsafe"
)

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
