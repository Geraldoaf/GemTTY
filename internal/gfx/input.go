package gfx

import (
	"github.com/Geraldoaf/flange/bindings/go"
	"time"
)

func GetFrameTime() float32 {
	if g.frameTime <= 0 {
		return 1.0 / 60.0
	}
	if g.frameTime < 1.0/240.0 {
		return 1.0 / 240.0
	}
	if g.frameTime > 1.0/20.0 {
		return 1.0 / 20.0
	}
	return g.frameTime
}

func GetTime() float64 {
	return time.Since(g.startTime).Seconds()
}

func GetMousePosition() Vector2      { return g.mousePos }
func GetMouseDelta() Vector2         { return g.mouseDelta }
func GetMouseWheelMove() float32     { return g.mouseWheel }
func IsMouseButtonDown(b int32) bool { return b >= 0 && b < 3 && g.mouseDown[b] }
func IsMouseButtonPressed(b int32) bool {
	return b >= 0 && b < 3 && g.mousePressed[b]
}
func IsMouseButtonReleased(b int32) bool {
	return b >= 0 && b < 3 && g.mouseReleased[b]
}

func IsKeyDown(k int32) bool          { return g.keysDown[k] }
func IsKeyPressed(k int32) bool       { return g.keysPressed[k] }
func IsKeyPressedRepeat(k int32) bool { return g.keysRepeat[k] }

func GetCharPressed() int32 {
	if len(g.charQueue) == 0 {
		return 0
	}
	r := g.charQueue[0]
	g.charQueue = g.charQueue[1:]
	return r
}

func SetClipboardText(text string) {
	flange.SetClipboard(text)
}

func GetClipboardText() string {
	return flange.GetClipboard()
}

// SetMouseCursor maps a W3C/Ghostty mouse shape ID to the native OS cursor via libflange.
func SetMouseCursor(shape int) {
	var c flange.Cursor
	switch shape {
	case 3: // GHOSTTY_MOUSE_SHAPE_POINTER
		c = flange.CursorPointer
	case 4: // GHOSTTY_MOUSE_SHAPE_PROGRESS
		c = flange.CursorProgress
	case 5: // GHOSTTY_MOUSE_SHAPE_WAIT
		c = flange.CursorWait
	case 7: // GHOSTTY_MOUSE_SHAPE_CROSSHAIR
		c = flange.CursorCrosshair
	case 8, 9: // GHOSTTY_MOUSE_SHAPE_TEXT / VERTICAL_TEXT
		c = flange.CursorText
	case 12: // GHOSTTY_MOUSE_SHAPE_MOVE
		c = flange.CursorMove
	case 13, 14: // GHOSTTY_MOUSE_SHAPE_NO_DROP / NOT_ALLOWED
		c = flange.CursorNotAllowed
	case 18, 21, 23, 28: // COL_RESIZE / E / W / EW_RESIZE
		c = flange.CursorEWResize
	case 19, 20, 22, 29: // ROW_RESIZE / N / S / NS_RESIZE
		c = flange.CursorNSResize
	case 24, 27, 30: // NE / SW / NESW_RESIZE
		c = flange.CursorNESWResize
	case 25, 26, 31: // NW / SE / NWSE_RESIZE
		c = flange.CursorNWSEResize
	default:
		c = flange.CursorDefault
	}
	flange.SetCursor(c)
}
