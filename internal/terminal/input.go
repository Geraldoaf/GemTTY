package terminal

import (
	"gemtty/internal/session"
	"gemtty/internal/vt"
	"strings"
	"unicode/utf8"

	rl "gemtty/internal/gfx"
)

func keyPressed(key int32) bool {
	return rl.IsKeyPressed(key) || rl.IsKeyPressedRepeat(key)
}

func keyAction(key int32) (vt.KeyAction, bool) {
	if rl.IsKeyPressed(key) {
		return vt.KeyPress, true
	}
	if rl.IsKeyPressedRepeat(key) {
		return vt.KeyRepeat, true
	}
	return vt.KeyRelease, false
}

func writeRune(sess session.Stream, ch rune, prefixEsc bool) {
	var buf [utf8.UTFMax + 1]byte
	byteCount := 0
	if prefixEsc {
		buf[0] = 0x1b
		byteCount = 1
	}
	byteCount += utf8.EncodeRune(buf[byteCount:], ch)
	_, _ = sess.Write(buf[:byteCount])
}

func HandleInput(sess session.Stream, appCursor, bracketedPaste bool, optTerm ...*vt.Terminal) bool {
	var term *vt.Terminal
	if len(optTerm) > 0 {
		term = optTerm[0]
	}

	sent := false
	writeBytes := func(b []byte) {
		if len(b) == 0 {
			return
		}
		_, _ = sess.Write(b)
		sent = true
	}

	ctrlHeld := rl.IsKeyDown(rl.KeyLeftControl) || rl.IsKeyDown(rl.KeyRightControl)
	shiftHeld := rl.IsKeyDown(rl.KeyLeftShift) || rl.IsKeyDown(rl.KeyRightShift)
	leftAlt := rl.IsKeyDown(rl.KeyLeftAlt)
	// AltGr is reported by GLFW/Raylib as the right Alt key. It is a compose
	// modifier, so it must never turn characters into Meta (ESC-prefixed)
	// sequences.
	rightAlt := rl.IsKeyDown(rl.KeyRightAlt)
	altHeld := leftAlt || rightAlt
	metaHeld := leftAlt && !rightAlt

	var mods vt.KeyMod
	if shiftHeld {
		mods |= vt.ModShift
	}
	if ctrlHeld {
		mods |= vt.ModCtrl
	}
	if metaHeld {
		mods |= vt.ModAlt
	}

	encodeOrFallback := func(rlKey int32, vtKey vt.Key, unshifted rune, fallback []byte) {
		act, ok := keyAction(rlKey)
		if !ok {
			return
		}
		if term != nil {
			if seq := term.EncodeKey(vtKey, mods, act, unshifted, ""); len(seq) > 0 {
				writeBytes(seq)
				return
			}
		}
		writeBytes(fallback)
	}

	if ctrlHeld && shiftHeld && !altHeld && rl.IsKeyPressed(rl.KeyV) {
		if text := rl.GetClipboardText(); text != "" {
			if encoded := vt.EncodePaste(text, bracketedPaste); len(encoded) > 0 {
				writeBytes(encoded)
			} else if bracketedPaste {
				text = strings.ReplaceAll(text, "\x1b[201~", "")
				writeBytes([]byte("\x1b[200~" + text + "\x1b[201~"))
			} else {
				writeBytes([]byte(text))
			}
		}
		return sent
	}

	if !ctrlHeld {
		for key := rl.GetCharPressed(); key > 0; key = rl.GetCharPressed() {
			writeRune(sess, key, metaHeld)
			sent = true
		}
	}

	if ctrlHeld && !shiftHeld && !altHeld {
		for keyCode := int32(rl.KeyA); keyCode <= int32(rl.KeyZ); keyCode++ {
			if act, ok := keyAction(keyCode); ok {
				unshifted := rune('a' + (keyCode - int32(rl.KeyA)))
				vtKey := vt.Key(uint32(vt.KeyA) + uint32(keyCode-int32(rl.KeyA)))
				if term != nil {
					if seq := term.EncodeKey(vtKey, mods, act, unshifted, ""); len(seq) > 0 {
						writeBytes(seq)
						continue
					}
				}
				ctrlByte := byte(keyCode - int32(rl.KeyA) + 1)
				writeBytes([]byte{ctrlByte})
			}
		}
		encodeOrFallback(rl.KeySpace, vt.KeySpace, ' ', []byte{0x00})
		encodeOrFallback(rl.KeyLeftBracket, vt.KeyBracketLeft, '[', []byte{0x1b})
		encodeOrFallback(rl.KeyBackSlash, vt.KeyBackslash, '\\', []byte{0x1c})
		encodeOrFallback(rl.KeyRightBracket, vt.KeyBracketRight, ']', []byte{0x1d})
	}

	arrowPrefix := "["
	if appCursor && !ctrlHeld {
		arrowPrefix = "O"
	}
	if ctrlHeld && !shiftHeld && !altHeld {
		encodeOrFallback(rl.KeyUp, vt.KeyArrowUp, 0, []byte("\x1b[1;5A"))
		encodeOrFallback(rl.KeyDown, vt.KeyArrowDown, 0, []byte("\x1b[1;5B"))
		encodeOrFallback(rl.KeyRight, vt.KeyArrowRight, 0, []byte("\x1b[1;5C"))
		encodeOrFallback(rl.KeyLeft, vt.KeyArrowLeft, 0, []byte("\x1b[1;5D"))
	} else if !ctrlHeld {
		encodeOrFallback(rl.KeyUp, vt.KeyArrowUp, 0, []byte("\x1b"+arrowPrefix+"A"))
		encodeOrFallback(rl.KeyDown, vt.KeyArrowDown, 0, []byte("\x1b"+arrowPrefix+"B"))
		encodeOrFallback(rl.KeyRight, vt.KeyArrowRight, 0, []byte("\x1b"+arrowPrefix+"C"))
		encodeOrFallback(rl.KeyLeft, vt.KeyArrowLeft, 0, []byte("\x1b"+arrowPrefix+"D"))
	}

	if !ctrlHeld {
		enterFallback := []byte{'\r'}
		if metaHeld {
			enterFallback = []byte("\x1b\r")
		}
		encodeOrFallback(rl.KeyEnter, vt.KeyEnter, '\r', enterFallback)
		encodeOrFallback(rl.KeyKpEnter, vt.KeyEnter, '\r', enterFallback)

		bsFallback := []byte{0x7f}
		if metaHeld {
			bsFallback = []byte{0x1b, 0x7f}
		}
		encodeOrFallback(rl.KeyBackspace, vt.KeyBackspace, 0, bsFallback)

		tabFallback := []byte{'\t'}
		if shiftHeld {
			tabFallback = []byte("\x1b[Z")
		}
		encodeOrFallback(rl.KeyTab, vt.KeyTab, '\t', tabFallback)
		encodeOrFallback(rl.KeyEscape, vt.KeyEscape, 0x1b, []byte{0x1b})
	}

	homeSeq := []byte("\x1b[H")
	endSeq := []byte("\x1b[F")
	if appCursor {
		homeSeq = []byte("\x1bOH")
		endSeq = []byte("\x1bOF")
	}
	encodeOrFallback(rl.KeyHome, vt.KeyHome, 0, homeSeq)
	encodeOrFallback(rl.KeyEnd, vt.KeyEnd, 0, endSeq)

	otherKeys := [16]struct {
		key   int32
		vtKey vt.Key
		seq   []byte
	}{
		{rl.KeyInsert, vt.KeyInsert, []byte("\x1b[2~")},
		{rl.KeyDelete, vt.KeyDelete, []byte("\x1b[3~")},
		{rl.KeyPageUp, vt.KeyPageUp, []byte("\x1b[5~")},
		{rl.KeyPageDown, vt.KeyPageDown, []byte("\x1b[6~")},
		{rl.KeyF1, vt.KeyF1, []byte("\x1bOP")},
		{rl.KeyF2, vt.KeyF2, []byte("\x1bOQ")},
		{rl.KeyF3, vt.KeyF3, []byte("\x1bOR")},
		{rl.KeyF4, vt.KeyF4, []byte("\x1bOS")},
		{rl.KeyF5, vt.KeyF5, []byte("\x1b[15~")},
		{rl.KeyF6, vt.KeyF6, []byte("\x1b[17~")},
		{rl.KeyF7, vt.KeyF7, []byte("\x1b[18~")},
		{rl.KeyF8, vt.KeyF8, []byte("\x1b[19~")},
		{rl.KeyF9, vt.KeyF9, []byte("\x1b[20~")},
		{rl.KeyF10, vt.KeyF10, []byte("\x1b[21~")},
		{rl.KeyF11, vt.KeyF11, []byte("\x1b[23~")},
		{rl.KeyF12, vt.KeyF12, []byte("\x1b[24~")},
	}

	for _, item := range otherKeys {
		encodeOrFallback(item.key, item.vtKey, 0, item.seq)
	}
	return sent
}
