package terminal

import (
	"errors"
	"image"
	"image/color"
	"runtime"
	"sync"

	rl "gemtty/internal/gfx"
)

const (
	glyphNamespaceStart rune = 0x100000
	glyphNamespaceEnd   rune = 0x1003FF
	glyphNamespaceSlots      = int(glyphNamespaceEnd-glyphNamespaceStart) + 1

	maxGlyphPayloadBytes = 32 * 1024
	maxGlyphLayers       = 128
	maxGlyphSegments     = 2048
	maxGlyphTexCache     = 4096
)

var (
	errOutlineTooLarge = errors.New("outline_too_large")
	errMalformedVG     = errors.New("malformed_payload")
)

type glyphFitMode uint8

const (
	fitContain glyphFitMode = iota
	fitCover
	fitStretch
)

type glyphFillRule uint8

const (
	fillNonZero glyphFillRule = iota
	fillEvenOdd
)

type glyphLineCap uint8

const (
	capButt glyphLineCap = iota
	capRound
	capSquare
)

type glyphLineJoin uint8

const (
	joinMiter glyphLineJoin = iota
	joinRound
	joinBevel
)

type glyphPaintKind uint8

const (
	paintSolid glyphPaintKind = iota
	paintFG
	paintLinearGrad
	paintRadialGrad
)

type glyphGradStop struct {
	offset float64
	kind   glyphPaintKind // paintSolid or paintFG
	color  color.NRGBA
	alpha  float64 // multiplier when kind == paintFG
}

type glyphPaint struct {
	kind  glyphPaintKind
	color color.NRGBA
	alpha float64 // used for paintFG
	x1    float64
	y1    float64
	x2    float64 // for lin: x2; for rad: radius
	y2    float64 // for lin: y2
	stops []glyphGradStop
}

func (p glyphPaint) usesFG() bool {
	if p.kind == paintFG {
		return true
	}
	for _, s := range p.stops {
		if s.kind == paintFG {
			return true
		}
	}
	return false
}

type glyphMatrix struct {
	a, b, c, d, e, f float64
}

func identityMatrix() glyphMatrix {
	return glyphMatrix{a: 1, d: 1}
}

func (m glyphMatrix) apply(x, y float64) (float64, float64) {
	return m.a*x + m.c*y + m.e, m.b*x + m.d*y + m.f
}

type glyphLayerKind uint8

const (
	layerFill glyphLayerKind = iota
	layerStroke
	layerClip
)

type pathCmdKind uint8

const (
	cmdMoveTo pathCmdKind = iota
	cmdLineTo
	cmdCubicTo
	cmdClose
)

type pathCmd struct {
	kind pathCmdKind
	pts  [3][2]float64
}

type vgLayer struct {
	kind        glyphLayerKind
	fillRule    glyphFillRule
	strokeWidth float64
	lineCap     glyphLineCap
	lineJoin    glyphLineJoin
	clipCount   int
	paint       glyphPaint
	matrix      glyphMatrix
	cmds        []pathCmd
}

type glyphViewBox struct {
	x, y, w, h float64
}

type glyphEntry struct {
	gen    uint64
	vb     glyphViewBox
	fit    glyphFitMode
	alignX float64
	alignY float64
	width  int // 1 or 2
	layers []vgLayer
	usesFG bool
}

type glyphCacheKey struct {
	gen    uint64
	width  int
	height int
	fgRGBA uint32
}

type glyphManager struct {
	mu            sync.Mutex
	slots         [glyphNamespaceSlots]*glyphEntry
	nextGen       uint64
	texCache      map[glyphCacheKey]rl.Texture2D
	pendingUnload []rl.Texture2D
}

func newGlyphManager() *glyphManager {
	return &glyphManager{
		texCache: make(map[glyphCacheKey]rl.Texture2D),
	}
}

func isGlyphCodepoint(cp rune) bool {
	return cp >= glyphNamespaceStart && cp <= glyphNamespaceEnd
}

func (m *glyphManager) lookup(cp rune) (*glyphEntry, bool) {
	if !isGlyphCodepoint(cp) {
		return nil, false
	}
	m.mu.Lock()
	entry := m.slots[cp-glyphNamespaceStart]
	m.mu.Unlock()
	if entry == nil {
		return nil, false
	}
	return entry, true
}

func (m *glyphManager) evictGenLocked(gen uint64) {
	if gen == 0 {
		return
	}
	for k, tex := range m.texCache {
		if k.gen == gen {
			if tex.ID != 0 {
				m.pendingUnload = append(m.pendingUnload, tex)
			}
			delete(m.texCache, k)
		}
	}
}

// Clear limpa todos os slots do glossary da sessão (ex.: RIS / APC 25a1;c).
// Texturas carregadas são enfileiradas para liberação segura na thread principal.
func (m *glyphManager) Clear() {
	m.mu.Lock()
	for i := range m.slots {
		m.slots[i] = nil
	}
	for k, tex := range m.texCache {
		if tex.ID != 0 {
			m.pendingUnload = append(m.pendingUnload, tex)
		}
		delete(m.texCache, k)
	}
	m.mu.Unlock()
}

// syncAndUnload libera na thread principal texturas pendentes de slots limpos/substituídos.
func (m *glyphManager) syncAndUnload() {
	m.mu.Lock()
	if len(m.pendingUnload) == 0 {
		m.mu.Unlock()
		return
	}
	toUnload := m.pendingUnload
	m.pendingUnload = nil
	m.mu.Unlock()

	for _, tex := range toUnload {
		if tex.ID != 0 {
			rl.UnloadTexture(tex)
		}
	}
}

// UnloadAll descarrega todas as texturas GPU gerenciadas (chamar na thread principal em Instance.Close).
func (m *glyphManager) UnloadAll() {
	m.mu.Lock()
	for i := range m.slots {
		m.slots[i] = nil
	}
	toUnload := make([]rl.Texture2D, 0, len(m.texCache)+len(m.pendingUnload))
	for k, tex := range m.texCache {
		if tex.ID != 0 {
			toUnload = append(toUnload, tex)
		}
		delete(m.texCache, k)
	}
	toUnload = append(toUnload, m.pendingUnload...)
	m.pendingUnload = nil
	m.mu.Unlock()

	for _, tex := range toUnload {
		if tex.ID != 0 {
			rl.UnloadTexture(tex)
		}
	}
}

// getOrCreateTexture retorna ou rasteriza/envia à GPU (na thread principal) a textura do glifo.
func (m *glyphManager) getOrCreateTexture(cp rune, widthPx, heightPx int, fg rl.Color) (rl.Texture2D, bool) {
	if !isGlyphCodepoint(cp) || widthPx <= 0 || heightPx <= 0 {
		return rl.Texture2D{}, false
	}

	m.mu.Lock()
	entry := m.slots[cp-glyphNamespaceStart]
	if entry == nil {
		m.mu.Unlock()
		return rl.Texture2D{}, false
	}
	var fgKey uint32
	if entry.usesFG {
		fgKey = (uint32(fg.R) << 24) | (uint32(fg.G) << 16) | (uint32(fg.B) << 8) | uint32(fg.A)
	}
	key := glyphCacheKey{
		gen:    entry.gen,
		width:  widthPx,
		height: heightPx,
		fgRGBA: fgKey,
	}
	if tex, ok := m.texCache[key]; ok {
		m.mu.Unlock()
		return tex, true
	}
	m.mu.Unlock()

	rgba := entry.rasterize(widthPx, heightPx, color.NRGBA{R: fg.R, G: fg.G, B: fg.B, A: fg.A})
	if rgba == nil {
		return rl.Texture2D{}, false
	}
	pixels := rgbaPremulToStraightBytes(rgba)

	rlImg := rl.NewImage(pixels, int32(widthPx), int32(heightPx), 1, rl.UncompressedR8g8b8a8)
	tex := rl.LoadTextureFromImage(rlImg)
	rl.SetTextureFilter(tex, rl.FilterBilinear)
	runtime.KeepAlive(pixels)

	m.mu.Lock()
	cur := m.slots[cp-glyphNamespaceStart]
	if cur == nil || cur.gen != entry.gen {
		m.mu.Unlock()
		if tex.ID != 0 {
			rl.UnloadTexture(tex)
		}
		return rl.Texture2D{}, false
	}
	if existing, ok := m.texCache[key]; ok {
		m.mu.Unlock()
		if tex.ID != 0 {
			rl.UnloadTexture(tex)
		}
		return existing, true
	}
	if len(m.texCache) >= maxGlyphTexCache {
		for k, oldTex := range m.texCache {
			if oldTex.ID != 0 {
				m.pendingUnload = append(m.pendingUnload, oldTex)
			}
			delete(m.texCache, k)
			break
		}
	}
	m.texCache[key] = tex
	m.mu.Unlock()
	return tex, true
}

func rgbaPremulToStraightBytes(img *image.RGBA) []byte {
	n := len(img.Pix)
	out := make([]byte, n)
	for i := 0; i < n; i += 4 {
		a := img.Pix[i+3]
		if a == 0 {
			continue
		}
		if a == 255 {
			out[i] = img.Pix[i]
			out[i+1] = img.Pix[i+1]
			out[i+2] = img.Pix[i+2]
			out[i+3] = 255
			continue
		}
		a32 := uint32(a)
		r := (uint32(img.Pix[i])*255 + a32/2) / a32
		g := (uint32(img.Pix[i+1])*255 + a32/2) / a32
		b := (uint32(img.Pix[i+2])*255 + a32/2) / a32
		if r > 255 {
			r = 255
		}
		if g > 255 {
			g = 255
		}
		if b > 255 {
			b = 255
		}
		out[i] = uint8(r)
		out[i+1] = uint8(g)
		out[i+2] = uint8(b)
		out[i+3] = a
	}
	return out
}
