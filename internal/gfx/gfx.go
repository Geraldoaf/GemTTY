package gfx

import (
	"bytes"
	"gemtty/internal/version"
	"github.com/Geraldoaf/flange/bindings/go"
	"image"
	"image/draw"
	"image/png"
	"math"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"
	"unsafe"
)

const (
	initialArenaCap = 2 * 1024 * 1024
)

type fontSizeKey struct {
	fontID uint32
	size   uint32
	weight uint32
	italic bool
}

type fontEntry struct {
	handle   flange.Handle
	size     int32
	weight   uint32
	italic   bool
	family   string
	filePath string
	memData  []byte
	isLoaded bool
}

type texEntry struct {
	handle flange.Handle
	width  int32
	height int32
}

type state struct {
	ctx        *flange.Context
	cfgFlags   uint32
	targetFPS  int32
	exitKey    int32
	winW             int
	winH             int
	displayScale     float32
	resizedThisFrame bool
	shouldQuit       bool

	startTime time.Time
	lastFrame time.Time
	frameTime float32

	// Input state for the current frame
	keysDown    map[int32]bool
	keysPressed map[int32]bool
	keysRepeat  map[int32]bool
	charQueue   []rune

	mousePos      Vector2
	mouseDelta    Vector2
	mouseDown     [3]bool
	mousePressed  [3]bool
	mouseReleased [3]bool
	mouseWheel    float32

	// Resources
	nextFontID     uint32
	fonts          map[uint32]fontEntry
	fontSizeCache  map[fontSizeKey]flange.Handle
	nextTexID      uint32
	textures       map[uint32]texEntry
	nextShaderID   uint32
	activeShaderID uint32
	shaders        map[uint32]shaderEntry

	// Per-frame command batching
	bgColor      Color
	clipStack    []uint32
	clipRects    []flange.Rect // index 0 is sentinel (unused by shaders)
	clipRadii    [][4]float32  // index 0 is sentinel (all zeros)
	quads        []flange.Quad
	glyphs       []flange.Glyph
	glyphScratch []flange.Glyph
	cmds         []flange.DrawCmd
	arena        []byte
	firstFrame   bool
	wakePending  atomic.Bool
}

var g = &state{
	winW:          1000,
	winH:          600,
	displayScale:  1.0,
	startTime:     time.Now(),
	lastFrame:   time.Now(),
	keysDown:    make(map[int32]bool),
	keysPressed: make(map[int32]bool),
	keysRepeat:  make(map[int32]bool),
	fonts:         make(map[uint32]fontEntry),
	fontSizeCache: make(map[fontSizeKey]flange.Handle),
	textures:      make(map[uint32]texEntry),
	shaders:       make(map[uint32]shaderEntry),
	arena:       make([]byte, initialArenaCap),
	firstFrame:  true,
}

func toFlangeColor(c Color) flange.Color {
	return flange.Color{
		R: float32(c.R) / 255.0,
		G: float32(c.G) / 255.0,
		B: float32(c.B) / 255.0,
		A: float32(c.A) / 255.0,
	}
}

func currentClipID() uint32 {
	if len(g.clipStack) == 0 {
		return 0
	}
	return g.clipStack[len(g.clipStack)-1]
}

// SetConfigFlags configures window creation flags prior to InitWindow.
func SetConfigFlags(flags uint32) {
	g.cfgFlags = flags
}

// InitWindow initializes libflange, SDL3, and Vulkan 1.3.
func InitWindow(width, height int32, title string) {
	flange.SetAppMetadata("Gemtty", version.Version, "gemtty")

	g.winW = int(width)
	g.winH = int(height)
	g.shouldQuit = false
	g.startTime = time.Now()
	g.lastFrame = g.startTime
	g.firstFrame = true

	cfg := flange.Config{
		Title:       title,
		Width:       uint32(width),
		Height:      uint32(height),
		MaxFPS:      uint32(g.targetFPS),
		Transparent: (g.cfgFlags & FlagWindowTransparent) != 0,
	}
	ctx, err := flange.Create(cfg)
	if err != nil {
		panic("gfx: failed to initialize libflange: " + err.Error())
	}
	g.ctx = ctx
	g.nextFontID = 1
	g.nextTexID = 1
}

// CloseWindow shuts down libflange and frees tracked resources.
func CloseWindow() {
	if g.ctx == nil {
		return
	}
	for id, te := range g.textures {
		g.ctx.ImageDestroy(te.handle)
		delete(g.textures, id)
	}
	for k, h := range g.fontSizeCache {
		g.ctx.FontUnload(h)
		delete(g.fontSizeCache, k)
	}
	for id, fe := range g.fonts {
		if fe.isLoaded {
			g.ctx.FontUnload(fe.handle)
		}
		delete(g.fonts, id)
	}
	g.ctx.Destroy()
	g.ctx = nil
}

// SetExitKey configures the window close key (KeyNull disables ESC exit).
func SetExitKey(key int32) {
	g.exitKey = key
}

// SetTargetFPS configures frame pacing when redraws are requested.
func SetTargetFPS(fps int32) {
	if fps < 0 {
		fps = 0
	}
	g.targetFPS = fps
}

// SetWindowIcon sets the OS window icon from an RGBA8 Image via libflange/SDL3.
func SetWindowIcon(img Image) {
	if g.ctx == nil || len(img.Data) == 0 || img.Width <= 0 || img.Height <= 0 {
		return
	}
	expected := int(img.Width) * int(img.Height) * 4
	if len(img.Data) < expected {
		return
	}
	_ = g.ctx.SetWindowIcon(uint32(img.Width), uint32(img.Height), img.Data[:expected])
}

// WindowShouldClose drains libflange events for the frame and reports quit state.
func WindowShouldClose() bool {
	if g.ctx == nil {
		return true
	}

	now := time.Now()
	g.frameTime = float32(now.Sub(g.lastFrame).Seconds())
	g.lastFrame = now

	// Clear per-frame edge-triggered input state
	clear(g.keysPressed)
	clear(g.keysRepeat)
	g.charQueue = g.charQueue[:0]
	g.mousePressed = [3]bool{}
	g.mouseReleased = [3]bool{}
	g.mouseDelta = Vector2{}
	g.mouseWheel = 0
	g.resizedThisFrame = false

	// Wait for events (paced at targetFPS when RequestRedraw is active, 0% CPU when idle)
	if !g.firstFrame {
		if !g.ctx.WaitEvents() {
			g.shouldQuit = true
			return true
		}
	}
	g.wakePending.Store(false)
	g.firstFrame = false

	for {
		ev, ok := g.ctx.PollEvent()
		if !ok {
			break
		}
		switch ev.Type {
		case flange.EventQuit:
			g.shouldQuit = true
		case flange.EventResized:
			if ev.X > 32 && ev.Y > 32 {
				newW, newH := int(ev.X), int(ev.Y)
				if newW != g.winW || newH != g.winH {
					g.winW = newW
					g.winH = newH
					g.resizedThisFrame = true
				}
			}
			if ev.Scale > 0 && ev.Scale != g.displayScale {
				g.displayScale = ev.Scale
				for _, fe := range g.fonts {
					_ = g.ctx.FontSetDisplayScale(fe.handle, g.displayScale)
				}
				for k, h := range g.fontSizeCache {
					g.ctx.FontUnload(h)
					delete(g.fontSizeCache, k)
				}
				g.resizedThisFrame = true
			}
			g.ctx.RequestRedraw()
		case flange.EventKeyDown:
			k := mapSDLEventToKey(ev.Scancode, ev.Keysym)
			if k != KeyNull {
				if g.exitKey != KeyNull && k == g.exitKey {
					g.shouldQuit = true
				}
				if ev.Repeat {
					g.keysRepeat[k] = true
				} else {
					g.keysPressed[k] = true
				}
				g.keysDown[k] = true
			}
		case flange.EventKeyUp:
			k := mapSDLEventToKey(ev.Scancode, ev.Keysym)
			if k != KeyNull {
				delete(g.keysDown, k)
			}
		case flange.EventTextInput:
			for _, r := range ev.Text {
				g.charQueue = append(g.charQueue, r)
			}
		case flange.EventMouseMotion:
			g.mouseDelta.X += ev.X - g.mousePos.X
			g.mouseDelta.Y += ev.Y - g.mousePos.Y
			g.mousePos = Vector2{X: ev.X, Y: ev.Y}
		case flange.EventMouseDown:
			g.mousePos = Vector2{X: ev.X, Y: ev.Y}
			btn := sdlButtonToIndex(ev.Button)
			if btn >= 0 {
				g.mouseDown[btn] = true
				g.mousePressed[btn] = true
			}
		case flange.EventMouseUp:
			g.mousePos = Vector2{X: ev.X, Y: ev.Y}
			btn := sdlButtonToIndex(ev.Button)
			if btn >= 0 {
				g.mouseDown[btn] = false
				g.mouseReleased[btn] = true
			}
		case flange.EventMouseWheel:
			g.mouseWheel += ev.DY
		}
	}

	return g.shouldQuit
}

func sdlButtonToIndex(b uint8) int {
	switch b {
	case 1:
		return int(MouseLeftButton)
	case 2:
		return int(MouseMiddleButton)
	case 3:
		return int(MouseRightButton)
	default:
		return -1
	}
}

func GetScreenWidth() int   { return g.winW }
func GetScreenHeight() int  { return g.winH }
func GetRenderWidth() int   { return g.winW }
func GetRenderHeight() int  { return g.winH }
func IsWindowResized() bool { return g.resizedThisFrame }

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

func GetMousePosition() Vector2       { return g.mousePos }
func GetMouseDelta() Vector2          { return g.mouseDelta }
func GetMouseWheelMove() float32      { return g.mouseWheel }
func IsMouseButtonDown(b int32) bool  { return b >= 0 && b < 3 && g.mouseDown[b] }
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

// Wake wakes the event loop from a background goroutine (e.g. PTY reader).
func Wake() {
	if g.ctx != nil && g.wakePending.CompareAndSwap(false, true) {
		g.ctx.Wake()
	}
}

// RequestRedraw schedules a paced redraw for smooth animations.
func RequestRedraw() {
	if g.ctx != nil {
		g.ctx.RequestRedraw()
	}
}

// SetBackgroundBlur enables or disables native compositor backdrop blur (Wayland/X11) via libflange.
func SetBackgroundBlur(enabled bool, _ float32) {
	if g.ctx != nil {
		_ = g.ctx.SetBackdropBlur(enabled)
	}
}

// BeginDrawing starts a new batched frame.
func BeginDrawing() {
	g.clipStack = g.clipStack[:0]
	g.clipRects = g.clipRects[:0]
	g.clipRects = append(g.clipRects, flange.Rect{}) // sentinel at index 0
	g.clipRadii = g.clipRadii[:0]
	g.clipRadii = append(g.clipRadii, [4]float32{}) // sentinel at index 0
	g.quads = g.quads[:0]
	g.glyphs = g.glyphs[:0]
	g.cmds = g.cmds[:0]
}

// ClearBackground pushes a full-screen background quad.
func ClearBackground(c Color) {
	g.bgColor = c
	pushQuad(flange.Quad{
		Bounds:  flange.Rect{X: 0, Y: 0, W: float32(g.winW), H: float32(g.winH)},
		BgColor: toFlangeColor(c),
	})
}

// EndDrawing packs clip_rects, clip_radii, quads, and glyphs into the contiguous arena and submits.
func EndDrawing() {
	if g.ctx == nil {
		return
	}

	hasRadii := false
	for _, rad := range g.clipRadii {
		if rad[0] > 0 || rad[1] > 0 || rad[2] > 0 || rad[3] > 0 {
			hasRadii = true
			break
		}
	}

	clipBytes := uint32(len(g.clipRects) * int(unsafe.Sizeof(flange.Rect{})))
	var clipRadiiBytes uint32
	if hasRadii {
		clipRadiiBytes = uint32(len(g.clipRadii) * int(unsafe.Sizeof([4]float32{})))
	}
	quadBytes := uint32(len(g.quads) * int(unsafe.Sizeof(flange.Quad{})))
	glyphBytes := uint32(len(g.glyphs) * int(unsafe.Sizeof(flange.Glyph{})))

	clipOff := uint32(0)
	cursor := align16(clipBytes)
	clipRadiiOff := cursor
	if hasRadii {
		cursor = align16(cursor + clipRadiiBytes)
	}
	quadOff := cursor
	cursor = align16(cursor + quadBytes)
	glyphOff := cursor
	total := align16(cursor + glyphBytes)

	if int(total) > len(g.arena) {
		newCap := len(g.arena) * 2
		for newCap < int(total) {
			newCap *= 2
		}
		g.arena = make([]byte, newCap)
	}

	if clipBytes > 0 {
		src := unsafe.Slice((*byte)(unsafe.Pointer(&g.clipRects[0])), clipBytes)
		copy(g.arena[clipOff:], src)
	}
	if hasRadii && clipRadiiBytes > 0 {
		src := unsafe.Slice((*byte)(unsafe.Pointer(&g.clipRadii[0])), clipRadiiBytes)
		copy(g.arena[clipRadiiOff:], src)
	}
	if quadBytes > 0 {
		src := unsafe.Slice((*byte)(unsafe.Pointer(&g.quads[0])), quadBytes)
		copy(g.arena[quadOff:], src)
	}
	if glyphBytes > 0 {
		src := unsafe.Slice((*byte)(unsafe.Pointer(&g.glyphs[0])), glyphBytes)
		copy(g.arena[glyphOff:], src)
	}

	if hasRadii {
		_ = g.ctx.SubmitOrderedWithClipRadii(
			g.arena, total,
			quadOff, uint32(len(g.quads)),
			glyphOff, uint32(len(g.glyphs)),
			clipOff, uint32(len(g.clipRects)),
			clipRadiiOff, uint32(len(g.clipRadii)),
			g.cmds, float32(GetTime()),
		)
		return
	}

	_ = g.ctx.SubmitOrdered(
		g.arena, total,
		quadOff, uint32(len(g.quads)),
		glyphOff, uint32(len(g.glyphs)),
		clipOff, uint32(len(g.clipRects)),
		g.cmds, float32(GetTime()),
	)
}

func align16(n uint32) uint32 {
	return (n + 15) &^ 15
}

func pushQuad(q flange.Quad) {
	first := uint32(len(g.quads))
	g.quads = append(g.quads, q)
	if n := len(g.cmds); n > 0 && g.cmds[n-1].Kind == flange.DrawCmdQuads {
		g.cmds[n-1].Count++
		return
	}
	g.cmds = append(g.cmds, flange.DrawCmd{
		Kind:  flange.DrawCmdQuads,
		First: first,
		Count: 1,
	})
}

func pushGlyphs(gs []flange.Glyph, clipID uint32) {
	if len(gs) == 0 {
		return
	}
	first := uint32(len(g.glyphs))
	g.glyphs = append(g.glyphs, gs...)
	if n := len(g.cmds); n > 0 && g.cmds[n-1].Kind == flange.DrawCmdGlyphs && g.cmds[n-1].ClipID == clipID {
		g.cmds[n-1].Count += uint32(len(gs))
		return
	}
	g.cmds = append(g.cmds, flange.DrawCmd{
		Kind:   flange.DrawCmdGlyphs,
		First:  first,
		Count:  uint32(len(gs)),
		ClipID: clipID,
	})
}

// BeginScissorMode pushes a rectangular clip rect onto the stack.
func BeginScissorMode(x, y, width, height int32) {
	BeginRoundedScissorMode(x, y, width, height, [4]float32{})
}

// BeginRoundedScissorMode pushes a rounded clip rect (TL, TR, BR, BL radii) onto the stack.
func BeginRoundedScissorMode(x, y, width, height int32, radii [4]float32) {
	r := flange.Rect{X: float32(x), Y: float32(y), W: float32(width), H: float32(height)}
	if parent := currentClipID(); parent > 0 && int(parent) < len(g.clipRects) {
		p := g.clipRects[parent]
		x0 := maxFloat(r.X, p.X)
		y0 := maxFloat(r.Y, p.Y)
		x1 := minFloat(r.X+r.W, p.X+p.W)
		y1 := minFloat(r.Y+r.H, p.Y+p.H)
		r = flange.Rect{X: x0, Y: y0, W: maxFloat(0, x1-x0), H: maxFloat(0, y1-y0)}

		if radii == [4]float32{} && int(parent) < len(g.clipRadii) {
			pr := g.clipRadii[parent]
			if r.X <= p.X+1 && r.Y <= p.Y+1 {
				radii[0] = pr[0] // TL
			}
			if r.X+r.W >= p.X+p.W-1 && r.Y <= p.Y+1 {
				radii[1] = pr[1] // TR
			}
			if r.X+r.W >= p.X+p.W-1 && r.Y+r.H >= p.Y+p.H-1 {
				radii[2] = pr[2] // BR
			}
			if r.X <= p.X+1 && r.Y+r.H >= p.Y+p.H-1 {
				radii[3] = pr[3] // BL
			}
		}
	}
	id := uint32(len(g.clipRects))
	g.clipRects = append(g.clipRects, r)
	g.clipRadii = append(g.clipRadii, radii)
	g.clipStack = append(g.clipStack, id)
}

// EndScissorMode pops the top clip rect from the stack.
func EndScissorMode() {
	if len(g.clipStack) > 0 {
		g.clipStack = g.clipStack[:len(g.clipStack)-1]
	}
}

func maxFloat(a, b float32) float32 {
	if a > b {
		return a
	}
	return b
}

func minFloat(a, b float32) float32 {
	if a < b {
		return a
	}
	return b
}

// 2D primitives
func DrawRectangle(x, y, width, height int32, c Color) {
	pushQuad(flange.Quad{
		Bounds:  flange.Rect{X: float32(x), Y: float32(y), W: float32(width), H: float32(height)},
		BgColor: toFlangeColor(c),
		ClipID:  currentClipID(),
	})
}

func DrawRectangleRec(rec Rectangle, c Color) {
	pushQuad(flange.Quad{
		Bounds:  flange.Rect{X: rec.X, Y: rec.Y, W: rec.Width, H: rec.Height},
		BgColor: toFlangeColor(c),
		ClipID:  currentClipID(),
	})
}

func DrawRectangleRounded(rec Rectangle, roundness float32, _ int32, c Color) {
	r := minFloat(rec.Width, rec.Height) * 0.5 * roundness
	pushQuad(flange.Quad{
		Bounds:      flange.Rect{X: rec.X, Y: rec.Y, W: rec.Width, H: rec.Height},
		CornerRadii: [4]float32{r, r, r, r},
		BgColor:     toFlangeColor(c),
		ClipID:      currentClipID(),
	})
}

func DrawRectangleLines(x, y, width, height int32, c Color) {
	pushQuad(flange.Quad{
		Bounds:       flange.Rect{X: float32(x), Y: float32(y), W: float32(width), H: float32(height)},
		BorderWidths: [4]float32{1, 1, 1, 1},
		BgColor:      flange.Color{},
		BorderColor:  toFlangeColor(c),
		ClipID:       currentClipID(),
	})
}

func DrawRectangleLinesEx(rec Rectangle, lineThick float32, c Color) {
	pushQuad(flange.Quad{
		Bounds:       flange.Rect{X: rec.X, Y: rec.Y, W: rec.Width, H: rec.Height},
		BorderWidths: [4]float32{lineThick, lineThick, lineThick, lineThick},
		BgColor:      flange.Color{},
		BorderColor:  toFlangeColor(c),
		ClipID:       currentClipID(),
	})
}

func DrawRectangleRoundedLinesEx(rec Rectangle, roundness float32, _ int32, lineThick float32, c Color) {
	r := minFloat(rec.Width, rec.Height) * 0.5 * roundness
	pushQuad(flange.Quad{
		Bounds:       flange.Rect{X: rec.X, Y: rec.Y, W: rec.Width, H: rec.Height},
		CornerRadii:  [4]float32{r, r, r, r},
		BorderWidths: [4]float32{lineThick, lineThick, lineThick, lineThick},
		BgColor:      flange.Color{},
		BorderColor:  toFlangeColor(c),
		ClipID:       currentClipID(),
	})
}

func DrawLineEx(start, end Vector2, thick float32, c Color) {
	if thick <= 0 {
		thick = 1
	}
	if math.Abs(float64(end.Y-start.Y)) <= math.Abs(float64(end.X-start.X)) {
		x0 := minFloat(start.X, end.X)
		w := maxFloat(1, float32(math.Abs(float64(end.X-start.X))))
		y := (start.Y+end.Y)*0.5 - thick*0.5
		pushQuad(flange.Quad{
			Bounds:  flange.Rect{X: x0, Y: y, W: w, H: thick},
			BgColor: toFlangeColor(c),
			ClipID:  currentClipID(),
		})
	} else {
		y0 := minFloat(start.Y, end.Y)
		h := maxFloat(1, float32(math.Abs(float64(end.Y-start.Y))))
		x := (start.X+end.X)*0.5 - thick*0.5
		pushQuad(flange.Quad{
			Bounds:  flange.Rect{X: x, Y: y0, W: thick, H: h},
			BgColor: toFlangeColor(c),
			ClipID:  currentClipID(),
		})
	}
}

func DrawCircleV(center Vector2, radius float32, c Color) {
	d := radius * 2
	pushQuad(flange.Quad{
		Bounds:      flange.Rect{X: center.X - radius, Y: center.Y - radius, W: d, H: d},
		CornerRadii: [4]float32{radius, radius, radius, radius},
		BgColor:     toFlangeColor(c),
		ClipID:      currentClipID(),
	})
}

func DrawCircleLinesV(center Vector2, radius float32, c Color) {
	d := radius * 2
	pushQuad(flange.Quad{
		Bounds:       flange.Rect{X: center.X - radius, Y: center.Y - radius, W: d, H: d},
		CornerRadii:  [4]float32{radius, radius, radius, radius},
		BorderWidths: [4]float32{1.5, 1.5, 1.5, 1.5},
		BgColor:      flange.Color{},
		BorderColor:  toFlangeColor(c),
		ClipID:       currentClipID(),
	})
}

// Fonts & text
func familyFromPath(fileName string) string {
	base := strings.ToLower(filepath.Base(fileName))
	switch {
	case strings.Contains(base, "jetbrains"):
		return "JetBrains Mono"
	case strings.Contains(base, "fira"):
		return "Fira Code"
	case strings.Contains(base, "caskaydia") || strings.Contains(base, "cascadia"):
		return "CaskaydiaCove Nerd Font"
	case strings.Contains(base, "meslo"):
		return "MesloLGS NF"
	case strings.Contains(base, "iosevka"):
		return "Iosevka"
	case strings.Contains(base, "sourcecode"):
		return "Source Code Pro"
	case strings.Contains(base, "hack"):
		return "Hack"
	case strings.Contains(base, "dejavu"):
		return "DejaVu Sans Mono"
	case strings.Contains(base, "liberation"):
		return "Liberation Mono"
	case strings.Contains(base, "ubuntumono") || strings.Contains(base, "ubuntu-mono"):
		return "Ubuntu Mono"
	case strings.Contains(base, "robotomono") || strings.Contains(base, "roboto-mono"):
		return "Roboto Mono"
	case strings.Contains(base, "notosansmono"):
		return "Noto Sans Mono"
	case strings.Contains(base, "noto") && strings.Contains(base, "emoji"):
		return "Noto Color Emoji"
	default:
		return "monospace"
	}
}

func resolveFontHandle(font Font, fontSize float32) (flange.Handle, bool) {
	if g.ctx == nil {
		return flange.Handle{}, false
	}
	fe, ok := g.fonts[font.Texture.ID]
	if !ok {
		return g.ctx.FontPrimary(), true
	}
	targetSize := uint32(fe.size)
	if fontSize > 0 {
		targetSize = uint32(fontSize + 0.5)
	}
	if targetSize == 0 || targetSize == uint32(fe.size) {
		return fe.handle, true
	}
	key := fontSizeKey{fontID: font.Texture.ID, size: targetSize, weight: fe.weight, italic: fe.italic}
	if cached, found := g.fontSizeCache[key]; found {
		return cached, true
	}
	scale := currentDisplayScale()
	style := flange.FontStyle{Weight: fe.weight, Italic: fe.italic}
	var (
		h   flange.Handle
		err error
	)
	switch {
	case fe.filePath != "":
		if fe.weight != 0 || fe.italic {
			h, err = g.ctx.FontLoadFileEx(fe.filePath, targetSize, scale, style)
		} else {
			h, err = g.ctx.FontLoadFile(fe.filePath, targetSize, scale)
		}
	case len(fe.memData) > 0:
		if fe.weight != 0 || fe.italic {
			h, err = g.ctx.FontLoadMemoryEx(fe.memData, targetSize, scale, style)
		} else {
			h, err = g.ctx.FontLoadMemory(fe.memData, targetSize, scale)
		}
	default:
		if fe.weight != 0 || fe.italic {
			h, err = g.ctx.FontLoadFamilyEx(fe.family, targetSize, scale, style)
		} else {
			h, err = g.ctx.FontLoadFamily(fe.family, targetSize, scale)
		}
	}
	if err != nil {
		return fe.handle, true
	}
	if g.fontSizeCache == nil {
		g.fontSizeCache = make(map[fontSizeKey]flange.Handle)
	}
	g.fontSizeCache[key] = h
	return h, true
}

func registerFont(h flange.Handle, baseSize int32, family, filePath string, memData []byte, loaded bool) Font {
	return registerFontEx(h, baseSize, 0, false, family, filePath, memData, loaded)
}

func registerFontEx(h flange.Handle, baseSize int32, weight uint32, italic bool, family, filePath string, memData []byte, loaded bool) Font {
	id := g.nextFontID
	g.nextFontID++
	g.fonts[id] = fontEntry{
		handle:   h,
		size:     baseSize,
		weight:   weight,
		italic:   italic,
		family:   family,
		filePath: filePath,
		memData:  memData,
		isLoaded: loaded,
	}
	return Font{
		BaseSize: baseSize,
		Texture:  Texture2D{ID: id},
	}
}

// LoadFontFamilyEx loads a system font family with explicit CSS weight (100..900) and italic style.
func LoadFontFamilyEx(family string, fontSize int32, weight uint32, italic bool) Font {
	if g.ctx == nil {
		return Font{BaseSize: fontSize}
	}
	scale := currentDisplayScale()
	style := flange.FontStyle{Weight: weight, Italic: italic}
	h, err := g.ctx.FontLoadFamilyEx(family, uint32(fontSize), scale, style)
	if err != nil {
		return registerFontEx(g.ctx.FontPrimary(), fontSize, weight, italic, "sans-serif", "", nil, false)
	}
	return registerFontEx(h, fontSize, weight, italic, family, "", nil, true)
}

func currentDisplayScale() float32 {
	if g.displayScale <= 0 {
		return 1.0
	}
	return g.displayScale
}

func LoadFontEx(fileName string, fontSize int32, _ []int32, _ ...int32) Font {
	if g.ctx == nil {
		return Font{BaseSize: fontSize}
	}
	scale := currentDisplayScale()
	family := familyFromPath(fileName)
	if fileName != "" {
		if h, err := g.ctx.FontLoadFile(fileName, uint32(fontSize), scale); err == nil {
			return registerFont(h, fontSize, family, fileName, nil, true)
		}
	}
	h, err := g.ctx.FontLoadFamily(family, uint32(fontSize), scale)
	if err != nil {
		return registerFont(g.ctx.FontPrimary(), fontSize, "sans-serif", "", nil, false)
	}
	return registerFont(h, fontSize, family, "", nil, true)
}

func LoadFontFromMemory(_ string, data []byte, fontSize int32, _ []int32, _ ...int32) Font {
	if g.ctx == nil {
		return Font{BaseSize: fontSize}
	}
	scale := currentDisplayScale()
	if len(data) > 0 {
		if h, err := g.ctx.FontLoadMemory(data, uint32(fontSize), scale); err == nil {
			return registerFont(h, fontSize, "monospace", "", data, true)
		}
	}
	h, err := g.ctx.FontLoadFamily("monospace", uint32(fontSize), scale)
	if err != nil {
		return registerFont(g.ctx.FontPrimary(), fontSize, "sans-serif", "", nil, false)
	}
	return registerFont(h, fontSize, "monospace", "", nil, true)
}

func UnloadFont(font Font) {
	if g.ctx == nil || font.Texture.ID == 0 {
		return
	}
	for k, h := range g.fontSizeCache {
		if k.fontID == font.Texture.ID {
			g.ctx.FontUnload(h)
			delete(g.fontSizeCache, k)
		}
	}
	if fe, ok := g.fonts[font.Texture.ID]; ok {
		if fe.isLoaded {
			g.ctx.FontUnload(fe.handle)
		}
		delete(g.fonts, font.Texture.ID)
	}
}

func GetGlyphIndex(font Font, codepoint rune) int32 {
	if codepoint <= 0 {
		return 0
	}
	if g.ctx == nil {
		return int32(codepoint)
	}
	fe, ok := g.fonts[font.Texture.ID]
	if !ok {
		return 0
	}
	if g.ctx.FontHasGlyph(fe.handle, codepoint) {
		return int32(codepoint)
	}
	return 0
}

func MeasureTextEx(font Font, text string, fontSize float32, spacing float32) Vector2 {
	if text == "" {
		return Vector2{}
	}
	if fontSize <= 0 {
		fontSize = float32(font.BaseSize)
		if fontSize <= 0 {
			fontSize = 16
		}
	}
	if h, ok := resolveFontHandle(font, fontSize); ok {
		if spacing != 0 {
			if w, ht, okM := g.ctx.MeasureTextEx(h, text, flange.TextStyle{LetterSpacing: spacing}); okM {
				return Vector2{X: w, Y: ht}
			}
		} else if w, ht, okM := g.ctx.MeasureText(h, text); okM {
			return Vector2{X: w, Y: ht}
		}
	}
	// Deterministic fallback safe for headless unit tests
	runes := float32(len([]rune(text)))
	w := runes * fontSize * 0.6
	if spacing != 0 && runes > 1 {
		w += (runes - 1) * spacing
	}
	return Vector2{
		X: w,
		Y: fontSize * 1.2,
	}
}

func ensureGlyphScratch(minCap int) []flange.Glyph {
	if minCap < 512 {
		minCap = 512
	}
	if len(g.glyphScratch) < minCap {
		g.glyphScratch = make([]flange.Glyph, minCap)
	}
	return g.glyphScratch[:minCap]
}

func DrawTextEx(font Font, text string, position Vector2, fontSize float32, spacing float32, tint Color) {
	if g.ctx == nil || text == "" {
		return
	}
	if fontSize <= 0 {
		fontSize = float32(font.BaseSize)
		if fontSize <= 0 {
			fontSize = 16
		}
	}
	dst := ensureGlyphScratch(len(text))
	fc := toFlangeColor(tint)
	baselineY := position.Y + fontSize*0.85

	var n uint32
	if h, ok := resolveFontHandle(font, fontSize); ok {
		if ascent, descent, lineHeight, okM := g.ctx.FontMetrics(h); okM && ascent > 0 && ascent <= fontSize*1.5 && lineHeight > 0 && lineHeight <= fontSize*2.0 {
			d := descent
			if d < 0 {
				d = -d
			}
			baselineY = position.Y + (lineHeight-(ascent+d))*0.5 + ascent
		}
		if spacing != 0 {
			n = g.ctx.ShapeTextFontEx(h, text, position.X, baselineY, fc, flange.TextStyle{LetterSpacing: spacing}, dst)
		} else {
			n = g.ctx.ShapeTextFont(h, text, position.X, baselineY, fc, dst)
		}
	} else {
		n = g.ctx.ShapeText(text, position.X, baselineY, fc, dst)
	}
	if n > 0 {
		pushGlyphs(dst[:n], currentClipID())
	}
}

func DrawTextCodepoint(font Font, codepoint rune, position Vector2, fontSize float32, tint Color) {
	if codepoint == 0 {
		return
	}
	DrawTextEx(font, string(codepoint), position, fontSize, 0, tint)
}

// Images & Textures
func NewImage(data []byte, width, height, mipmaps, format int32) *Image {
	cp := make([]byte, len(data))
	copy(cp, data)
	return &Image{Data: cp, Width: width, Height: height, Mipmaps: mipmaps, Format: format}
}

func LoadImageFromMemory(fileType string, data []byte, dataSize int32) *Image {
	if len(data) == 0 {
		return &Image{}
	}
	if dataSize > 0 && int(dataSize) < len(data) {
		data = data[:dataSize]
	}
	if fileType != "" && !strings.EqualFold(fileType, ".png") && !strings.EqualFold(fileType, "png") {
		return &Image{}
	}
	src, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return &Image{}
	}
	bounds := src.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	if w <= 0 || h <= 0 {
		return &Image{}
	}
	rgba := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(rgba, rgba.Bounds(), src, bounds.Min, draw.Src)
	return &Image{
		Data:    rgba.Pix,
		Width:   int32(w),
		Height:  int32(h),
		Mipmaps: 1,
		Format:  UncompressedR8g8b8a8,
	}
}

func UnloadImage(img *Image) {
	if img != nil {
		img.Data = nil
	}
}

func LoadTextureFromImage(img *Image) Texture2D {
	if g.ctx == nil || img == nil || len(img.Data) == 0 || img.Width <= 0 || img.Height <= 0 {
		return Texture2D{}
	}
	h, err := g.ctx.ImageCreate(uint32(img.Width), uint32(img.Height), img.Data)
	if err != nil {
		return Texture2D{}
	}
	id := g.nextTexID
	g.nextTexID++
	g.textures[id] = texEntry{handle: h, width: img.Width, height: img.Height}
	return Texture2D{ID: id, Width: img.Width, Height: img.Height, Mipmaps: 1, Format: UncompressedR8g8b8a8}
}

func UpdateTexture(tex Texture2D, pixels []byte) {
	if g.ctx == nil || tex.ID == 0 || len(pixels) == 0 {
		return
	}
	te, ok := g.textures[tex.ID]
	if !ok || te.width <= 0 || te.height <= 0 {
		return
	}
	expected := int(te.width) * int(te.height) * 4
	if len(pixels) < expected {
		return
	}
	_ = g.ctx.ImageUpdate(te.handle, pixels[:expected])
}

func SetTextureFilter(_ Texture2D, _ int32) {}

func UnloadTexture(tex Texture2D) {
	if g.ctx == nil || tex.ID == 0 {
		return
	}
	if te, ok := g.textures[tex.ID]; ok {
		g.ctx.ImageDestroy(te.handle)
		delete(g.textures, tex.ID)
	}
}

func DrawTextureRec(tex Texture2D, source Rectangle, position Vector2, tint Color) {
	dest := Rectangle{X: position.X, Y: position.Y, Width: source.Width, Height: source.Height}
	DrawTexturePro(tex, source, dest, Vector2{}, 0, tint)
}

func DrawTexturePro(tex Texture2D, source, dest Rectangle, origin Vector2, _ float32, tint Color) {
	if g.ctx == nil || tex.ID == 0 {
		return
	}
	te, ok := g.textures[tex.ID]
	if !ok {
		return
	}
	tw := float32(te.width)
	th := float32(te.height)
	if tw <= 0 || th <= 0 {
		return
	}
	u0 := source.X / tw
	v0 := source.Y / th
	u1 := (source.X + source.Width) / tw
	v1 := (source.Y + source.Height) / th
	g.cmds = append(g.cmds, flange.DrawCmd{
		Kind:        flange.DrawCmdImages,
		Count:       1,
		ClipID:      currentClipID(),
		ImageHandle: te.handle,
		Bounds:      flange.Rect{X: dest.X - origin.X, Y: dest.Y - origin.Y, W: dest.Width, H: dest.Height},
		UV:          flange.Rect{X: u0, Y: v0, W: u1, H: v1},
		Tint:        toFlangeColor(tint),
	})
}

// Offscreen / shader / blend compatibility stubs (GemTty shader presets continue to parse & toggle cleanly)
func LoadRenderTexture(width, height int32) RenderTexture2D {
	return RenderTexture2D{Texture: Texture2D{Width: width, Height: height}}
}
func UnloadRenderTexture(_ RenderTexture2D)                                       {}
func BeginTextureMode(_ RenderTexture2D)             {}
func EndTextureMode()                                {}
func BeginBlendMode(_ int32)                         {}
func EndBlendMode()                                  {}
func SetBlendFactors(_, _, _ int32)                  {}
func SetBlendFactorsSeparate(_, _, _, _, _, _ int32) {}
