package terminal

import (
	"image"
	"image/color"
	"math"
)

func resolvePaintColor(kind glyphPaintKind, base color.NRGBA, alphaMul float64, fg color.NRGBA) color.NRGBA {
	if kind == paintFG {
		a := float64(fg.A) * alphaMul
		if a < 0 {
			a = 0
		} else if a > 255 {
			a = 255
		}
		return color.NRGBA{R: fg.R, G: fg.G, B: fg.B, A: uint8(a + 0.5)}
	}
	return base
}

func evalGradientStops(t float64, stops []glyphGradStop, fg color.NRGBA) color.NRGBA {
	if len(stops) == 0 {
		return color.NRGBA{}
	}
	if t <= stops[0].offset || len(stops) == 1 {
		return resolvePaintColor(stops[0].kind, stops[0].color, stops[0].alpha, fg)
	}
	last := stops[len(stops)-1]
	if t >= last.offset {
		return resolvePaintColor(last.kind, last.color, last.alpha, fg)
	}
	for i := 0; i+1 < len(stops); i++ {
		s0, s1 := stops[i], stops[i+1]
		if t >= s0.offset && t <= s1.offset {
			span := s1.offset - s0.offset
			u := 0.0
			if span > 0 {
				u = (t - s0.offset) / span
			}
			c0 := resolvePaintColor(s0.kind, s0.color, s0.alpha, fg)
			c1 := resolvePaintColor(s1.kind, s1.color, s1.alpha, fg)

			// Interpolate in premultiplied space, then convert back to straight NRGBA
			a0 := float64(c0.A) / 255.0
			a1 := float64(c1.A) / 255.0
			a := a0 + (a1-a0)*u
			if a <= 1e-6 {
				return color.NRGBA{}
			}
			r := (float64(c0.R)*a0 + (float64(c1.R)*a1-float64(c0.R)*a0)*u) / a
			g := (float64(c0.G)*a0 + (float64(c1.G)*a1-float64(c0.G)*a0)*u) / a
			b := (float64(c0.B)*a0 + (float64(c1.B)*a1-float64(c0.B)*a0)*u) / a
			return color.NRGBA{
				R: clampByte(r),
				G: clampByte(g),
				B: clampByte(b),
				A: clampByte(a * 255.0),
			}
		}
	}
	return resolvePaintColor(last.kind, last.color, last.alpha, fg)
}

func clampByte(v float64) uint8 {
	if v <= 0 {
		return 0
	}
	if v >= 255 {
		return 255
	}
	return uint8(v + 0.5)
}

func blendPremulPixel(pix []byte, off int, sr, sg, sb, sa uint32) {
	if sa == 255 {
		pix[off] = uint8(sr)
		pix[off+1] = uint8(sg)
		pix[off+2] = uint8(sb)
		pix[off+3] = 255
		return
	}
	invA := 255 - sa
	dr := sr + (uint32(pix[off])*invA+127)/255
	dg := sg + (uint32(pix[off+1])*invA+127)/255
	db := sb + (uint32(pix[off+2])*invA+127)/255
	da := sa + (uint32(pix[off+3])*invA+127)/255
	if dr > 255 {
		dr = 255
	}
	if dg > 255 {
		dg = 255
	}
	if db > 255 {
		db = 255
	}
	if da > 255 {
		da = 255
	}
	pix[off] = uint8(dr)
	pix[off+1] = uint8(dg)
	pix[off+2] = uint8(db)
	pix[off+3] = uint8(da)
}

type activeClip struct {
	remaining int
	mask      []uint8
}

func (e *glyphEntry) rasterize(w, h int, fg color.NRGBA) *image.RGBA {
	if w <= 0 || h <= 0 {
		return nil
	}
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	vt := computeViewBoxTransform(e.vb, e.fit, e.alignX, e.alignY, w, h)

	var clips []activeClip

	applyClipAndPop := func(mask []uint8) {
		if len(clips) == 0 {
			return
		}
		for _, cl := range clips {
			for i, cov := range mask {
				if cov == 0 {
					continue
				}
				m := cl.mask[i]
				if m == 0 {
					mask[i] = 0
				} else if m < 255 {
					mask[i] = uint8((uint32(cov)*uint32(m) + 127) / 255)
				}
			}
		}
		kept := clips[:0]
		for _, cl := range clips {
			cl.remaining--
			if cl.remaining > 0 {
				kept = append(kept, cl)
			}
		}
		clips = kept
	}

	for _, layer := range e.layers {
		if layer.kind == layerClip {
			paths := buildSubPaths(layer.cmds, func(x, y float64) vec2 {
				mx, my := layer.matrix.apply(x, y)
				return vt.toPixel(mx, my)
			}, 0.15)
			clipMask := rasterizeFillMask(paths, layer.fillRule, w, h)
			// Intersect with any enclosing active clips before decrementing them.
			for _, cl := range clips {
				for i, cov := range clipMask {
					if cov > 0 {
						clipMask[i] = uint8((uint32(cov)*uint32(cl.mask[i]) + 127) / 255)
					}
				}
			}
			kept := clips[:0]
			for _, cl := range clips {
				cl.remaining--
				if cl.remaining > 0 {
					kept = append(kept, cl)
				}
			}
			clips = append(kept, activeClip{remaining: layer.clipCount, mask: clipMask})
			continue
		}

		var mask []uint8
		if layer.kind == layerFill {
			paths := buildSubPaths(layer.cmds, func(x, y float64) vec2 {
				mx, my := layer.matrix.apply(x, y)
				return vt.toPixel(mx, my)
			}, 0.15)
			mask = rasterizeFillMask(paths, layer.fillRule, w, h)
		} else {
			mask = rasterizeStrokeMask(layer, vt, w, h)
		}

		applyClipAndPop(mask)

		// Composite onto img (premultiplied Porter-Duff SourceOver)
		switch layer.paint.kind {
		case paintSolid, paintFG:
			c := resolvePaintColor(layer.paint.kind, layer.paint.color, layer.paint.alpha, fg)
			if c.A == 0 {
				continue
			}
			for i, cov := range mask {
				if cov == 0 {
					continue
				}
				sa := (uint32(c.A)*uint32(cov) + 127) / 255
				if sa == 0 {
					continue
				}
				sr := (uint32(c.R)*sa + 127) / 255
				sg := (uint32(c.G)*sa + 127) / 255
				sb := (uint32(c.B)*sa + 127) / 255

				off := i * 4
				blendPremulPixel(img.Pix, off, sr, sg, sb, sa)
			}

		case paintLinearGrad:
			mx1, my1 := layer.matrix.apply(layer.paint.x1, layer.paint.y1)
			mx2, my2 := layer.matrix.apply(layer.paint.x2, layer.paint.y2)
			p1 := vt.toPixel(mx1, my1)
			p2 := vt.toPixel(mx2, my2)
			dx := p2.x - p1.x
			dy := p2.y - p1.y
			len2 := dx*dx + dy*dy
			for py := 0; py < h; py++ {
				fy := float64(py) + 0.5
				rowIdx := py * w
				for px := 0; px < w; px++ {
					cov := mask[rowIdx+px]
					if cov == 0 {
						continue
					}
					t := 0.0
					if len2 > 0 {
						fx := float64(px) + 0.5
						t = ((fx-p1.x)*dx + (fy-p1.y)*dy) / len2
					}
					c := evalGradientStops(t, layer.paint.stops, fg)
					sa := (uint32(c.A)*uint32(cov) + 127) / 255
					if sa == 0 {
						continue
					}
					sr := (uint32(c.R)*sa + 127) / 255
					sg := (uint32(c.G)*sa + 127) / 255
					sb := (uint32(c.B)*sa + 127) / 255
					blendPremulPixel(img.Pix, (rowIdx+px)*4, sr, sg, sb, sa)
				}
			}

		case paintRadialGrad:
			mcx, mcy := layer.matrix.apply(layer.paint.x1, layer.paint.y1)
			cp := vt.toPixel(mcx, mcy)
			linA := layer.matrix.a * vt.sx
			linC := layer.matrix.c * vt.sx
			linB := layer.matrix.b * vt.sy
			linD := layer.matrix.d * vt.sy
			det := linA*linD - linC*linB
			hasInv := math.Abs(det) > 1e-12 && layer.paint.x2 > 0
			var invLin [4]float64
			if hasInv {
				invDet := 1.0 / det
				invLin = [4]float64{linD * invDet, -linC * invDet, -linB * invDet, linA * invDet}
			}
			for py := 0; py < h; py++ {
				dy := float64(py) + 0.5 - cp.y
				rowIdx := py * w
				for px := 0; px < w; px++ {
					cov := mask[rowIdx+px]
					if cov == 0 {
						continue
					}
					t := 1.0
					if hasInv {
						dx := float64(px) + 0.5 - cp.x
						lx := invLin[0]*dx + invLin[1]*dy
						ly := invLin[2]*dx + invLin[3]*dy
						t = math.Hypot(lx, ly) / layer.paint.x2
					}
					c := evalGradientStops(t, layer.paint.stops, fg)
					sa := (uint32(c.A)*uint32(cov) + 127) / 255
					if sa == 0 {
						continue
					}
					sr := (uint32(c.R)*sa + 127) / 255
					sg := (uint32(c.G)*sa + 127) / 255
					sb := (uint32(c.B)*sa + 127) / 255
					blendPremulPixel(img.Pix, (rowIdx+px)*4, sr, sg, sb, sa)
				}
			}
		}
	}

	return img
}
