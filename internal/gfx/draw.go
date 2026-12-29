package gfx

import (
	"github.com/Geraldoaf/flange/bindings/go"
	"math"
	"unsafe"
)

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

// BeginPostRegion starts a regional post-processing block so active shaders
// execute strictly inside rect on an offscreen target before compositing back.
func BeginPostRegion(rect Rectangle) {
	if g.ctx == nil || rect.Width <= 0 || rect.Height <= 0 {
		return
	}
	g.cmds = append(g.cmds, flange.BeginPostRegionCmd(rect.X, rect.Y, rect.Width, rect.Height))
}

// BeginPostRegionWithEffect starts a regional post-processing block using a
// dedicated post-effect handle created by CreatePostEffectFromShader.
func BeginPostRegionWithEffect(rect Rectangle, effectID uint32) {
	if g.ctx == nil || rect.Width <= 0 || rect.Height <= 0 || effectID == 0 {
		return
	}
	h, ok := postEffects[effectID]
	if !ok {
		return
	}
	g.cmds = append(g.cmds, flange.BeginPostRegionWithEffectCmd(rect.X, rect.Y, rect.Width, rect.Height, h))
}

// EndPostRegion closes a regional post-processing block started by BeginPostRegion.
func EndPostRegion() {
	if g.ctx == nil {
		return
	}
	g.cmds = append(g.cmds, flange.EndPostRegionCmd())
}
