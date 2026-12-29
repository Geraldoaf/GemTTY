package gfx

// Key constants used across GemTty shortcuts and terminal input.
const (
	KeyNull int32 = 0

	// Alphanumeric / punctuation
	KeySpace        int32 = 32
	KeyComma        int32 = 44
	KeyMinus        int32 = 45
	KeyPeriod       int32 = 46
	KeyZero         int32 = 48
	KeyOne          int32 = 49
	KeyTwo          int32 = 50
	KeyThree        int32 = 51
	KeyFour         int32 = 52
	KeyFive         int32 = 53
	KeySix          int32 = 54
	KeySeven        int32 = 55
	KeyEight        int32 = 56
	KeyNine         int32 = 57
	KeyEqual        int32 = 61
	KeyA            int32 = 65
	KeyB            int32 = 66
	KeyC            int32 = 67
	KeyD            int32 = 68
	KeyE            int32 = 69
	KeyF            int32 = 70
	KeyG            int32 = 71
	KeyH            int32 = 72
	KeyI            int32 = 73
	KeyJ            int32 = 74
	KeyK            int32 = 75
	KeyL            int32 = 76
	KeyM            int32 = 77
	KeyN            int32 = 78
	KeyO            int32 = 79
	KeyP            int32 = 80
	KeyQ            int32 = 81
	KeyR            int32 = 82
	KeyS            int32 = 83
	KeyT            int32 = 84
	KeyU            int32 = 85
	KeyV            int32 = 86
	KeyW            int32 = 87
	KeyX            int32 = 88
	KeyY            int32 = 89
	KeyZ            int32 = 90
	KeyLeftBracket  int32 = 91
	KeyBackSlash    int32 = 92
	KeyRightBracket int32 = 93

	// Function / navigation / editing
	KeyEscape       int32 = 256
	KeyEnter        int32 = 257
	KeyTab          int32 = 258
	KeyBackspace    int32 = 259
	KeyInsert       int32 = 260
	KeyDelete       int32 = 261
	KeyRight        int32 = 262
	KeyLeft         int32 = 263
	KeyDown         int32 = 264
	KeyUp           int32 = 265
	KeyPageUp       int32 = 266
	KeyPageDown     int32 = 267
	KeyHome         int32 = 268
	KeyEnd          int32 = 269
	KeyF1           int32 = 290
	KeyF2           int32 = 291
	KeyF3           int32 = 292
	KeyF4           int32 = 293
	KeyF5           int32 = 294
	KeyF6           int32 = 295
	KeyF7           int32 = 296
	KeyF8           int32 = 297
	KeyF9           int32 = 298
	KeyF10          int32 = 299
	KeyF11          int32 = 300
	KeyF12          int32 = 301
	KeyKp0          int32 = 320
	KeyKpSubtract   int32 = 333
	KeyKpAdd        int32 = 334
	KeyKpEnter      int32 = 335
	KeyLeftShift    int32 = 340
	KeyLeftControl  int32 = 341
	KeyLeftAlt      int32 = 342
	KeyRightShift   int32 = 344
	KeyRightControl int32 = 345
	KeyRightAlt     int32 = 346
)

// mapSDLEventToKey converts a libflange SDL3 scancode/keysym event into a gfx Key* code.
func mapSDLEventToKey(scancode, keysym uint32) int32 {
	// SDL3 scancodes (USB HID usage IDs)
	switch scancode {
	case 40:
		return KeyEnter
	case 41:
		return KeyEscape
	case 42:
		return KeyBackspace
	case 43:
		return KeyTab
	case 44:
		return KeySpace
	case 45:
		return KeyMinus
	case 46:
		return KeyEqual
	case 47:
		return KeyLeftBracket
	case 48:
		return KeyRightBracket
	case 49:
		return KeyBackSlash
	case 54:
		return KeyComma
	case 58:
		return KeyF1
	case 59:
		return KeyF2
	case 60:
		return KeyF3
	case 61:
		return KeyF4
	case 62:
		return KeyF5
	case 63:
		return KeyF6
	case 64:
		return KeyF7
	case 65:
		return KeyF8
	case 66:
		return KeyF9
	case 67:
		return KeyF10
	case 68:
		return KeyF11
	case 69:
		return KeyF12
	case 73:
		return KeyInsert
	case 74:
		return KeyHome
	case 75:
		return KeyPageUp
	case 76:
		return KeyDelete
	case 77:
		return KeyEnd
	case 78:
		return KeyPageDown
	case 79:
		return KeyRight
	case 80:
		return KeyLeft
	case 81:
		return KeyDown
	case 82:
		return KeyUp
	case 86:
		return KeyKpSubtract
	case 87:
		return KeyKpAdd
	case 88:
		return KeyKpEnter
	case 98:
		return KeyKp0
	case 224:
		return KeyLeftControl
	case 225:
		return KeyLeftShift
	case 226:
		return KeyLeftAlt
	case 228:
		return KeyRightControl
	case 229:
		return KeyRightShift
	case 230:
		return KeyRightAlt
	}

	// Fallback to ASCII keysym for letters/digits
	if keysym >= 'a' && keysym <= 'z' {
		return int32(keysym - 'a' + 'A')
	}
	if keysym >= 'A' && keysym <= 'Z' {
		return int32(keysym)
	}
	if keysym >= '0' && keysym <= '9' {
		return int32(keysym)
	}
	switch keysym {
	case ' ':
		return KeySpace
	case ',':
		return KeyComma
	case '-':
		return KeyMinus
	case '=':
		return KeyEqual
	case '[':
		return KeyLeftBracket
	case ']':
		return KeyRightBracket
	case '\\':
		return KeyBackSlash
	case 27:
		return KeyEscape
	case 13:
		return KeyEnter
	case 9:
		return KeyTab
	case 8:
		return KeyBackspace
	case 127:
		return KeyDelete
	}
	return KeyNull
}
