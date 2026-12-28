package gfx

import (
	"gemtty/internal/version"
	"github.com/Geraldoaf/flange/bindings/go"
	"sync/atomic"
	"time"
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
	ctx              *flange.Context
	cfgFlags         uint32
	targetFPS        int32
	exitKey          int32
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
	lastFrame:     time.Now(),
	keysDown:      make(map[int32]bool),
	keysPressed:   make(map[int32]bool),
	keysRepeat:    make(map[int32]bool),
	fonts:         make(map[uint32]fontEntry),
	fontSizeCache: make(map[fontSizeKey]flange.Handle),
	textures:      make(map[uint32]texEntry),
	shaders:       make(map[uint32]shaderEntry),
	arena:         make([]byte, initialArenaCap),
	firstFrame:    true,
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
		Title:             title,
		Width:             uint32(width),
		Height:            uint32(height),
		MaxFPS:            uint32(g.targetFPS),
		Transparent:       (g.cfgFlags & FlagWindowTransparent) != 0,
		Borderless:        (g.cfgFlags & FlagWindowUndecorated) != 0,
		PreferDiscreteGPU: (g.cfgFlags & FlagPreferDiscreteGPU) != 0,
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

// SetCSDHitTest registers a client-side decoration hit-test area for dragging and edge resizing.
func SetCSDHitTest(titlebarH, resizeBorder, excludeLeft, excludeRight int) {
	if g.ctx != nil {
		g.ctx.SetCSDHitTest(titlebarH, resizeBorder, excludeLeft, excludeRight)
	}
}

// MinimizeWindow minimizes the native window via libflange/SDL3.
func MinimizeWindow() {
	if g.ctx != nil {
		g.ctx.Minimize()
	}
}

// ToggleMaximizeWindow toggles maximized state of the native window via libflange/SDL3.
func ToggleMaximizeWindow() {
	if g.ctx != nil {
		g.ctx.ToggleMaximize()
	}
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

// SetBackgroundBlur enables or disables native compositor backdrop blur (Wayland/X11)
// clipped to the given logical corner radius (0 = square window) via libflange.
func SetBackgroundBlur(enabled bool, cornerRadius float32) {
	if g.ctx != nil {
		_ = g.ctx.SetBackdropBlurEx(enabled, cornerRadius)
	}
}
