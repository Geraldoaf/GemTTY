package vt

/*
#cgo CFLAGS: -I${SRCDIR}/../../third_party/libghostty-vt/include
#cgo LDFLAGS: -L${SRCDIR}/../../third_party/libghostty-vt/lib -lghostty-vt -Wl,-rpath,${SRCDIR}/../../third_party/libghostty-vt/lib
#include "ghostty_bridge.h"
*/
import "C"

import (
	"unsafe"
)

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
