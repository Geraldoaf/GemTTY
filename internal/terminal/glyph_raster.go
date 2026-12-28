package terminal

import (
	"math"
	"sort"
)

type vec2 struct {
	x, y float64
}

type subPath struct {
	pts    []vec2
	closed bool
}

type viewBoxTransform struct {
	vx, vy float64
	sx, sy float64
	ox, oy float64
}

func computeViewBoxTransform(vb glyphViewBox, fit glyphFitMode, alignX, alignY float64, wPx, hPx int) viewBoxTransform {
	w := float64(wPx)
	h := float64(hPx)
	switch fit {
	case fitStretch:
		return viewBoxTransform{
			vx: vb.x, vy: vb.y,
			sx: w / vb.w, sy: h / vb.h,
			ox: 0, oy: 0,
		}
	case fitCover:
		s := math.Max(w/vb.w, h/vb.h)
		return viewBoxTransform{
			vx: vb.x, vy: vb.y,
			sx: s, sy: s,
			ox: (w - vb.w*s) * alignX,
			oy: (h - vb.h*s) * alignY,
		}
	default: // fitContain
		s := math.Min(w/vb.w, h/vb.h)
		return viewBoxTransform{
			vx: vb.x, vy: vb.y,
			sx: s, sy: s,
			ox: (w - vb.w*s) * alignX,
			oy: (h - vb.h*s) * alignY,
		}
	}
}

func (vt viewBoxTransform) toPixel(x, y float64) vec2 {
	return vec2{
		x: vt.ox + (x-vt.vx)*vt.sx,
		y: vt.oy + (y-vt.vy)*vt.sy,
	}
}

func flattenCubic(p0, p1, p2, p3 vec2, tolSq float64, depth int, out *[]vec2) {
	if depth >= 10 {
		*out = append(*out, p3)
		return
	}
	dx := p3.x - p0.x
	dy := p3.y - p0.y
	d2 := math.Abs((p1.x-p3.x)*dy - (p1.y-p3.y)*dx)
	d3 := math.Abs((p2.x-p3.x)*dy - (p2.y-p3.y)*dx)
	lenSq := dx*dx + dy*dy
	if lenSq == 0 {
		if math.Hypot(p1.x-p0.x, p1.y-p0.y)+math.Hypot(p2.x-p0.x, p2.y-p0.y) <= math.Sqrt(tolSq) {
			*out = append(*out, p3)
			return
		}
	} else if (d2+d3)*(d2+d3) <= tolSq*lenSq {
		*out = append(*out, p3)
		return
	}

	m01 := vec2{(p0.x + p1.x) * 0.5, (p0.y + p1.y) * 0.5}
	m12 := vec2{(p1.x + p2.x) * 0.5, (p1.y + p2.y) * 0.5}
	m23 := vec2{(p2.x + p3.x) * 0.5, (p2.y + p3.y) * 0.5}
	m012 := vec2{(m01.x + m12.x) * 0.5, (m01.y + m12.y) * 0.5}
	m123 := vec2{(m12.x + m23.x) * 0.5, (m12.y + m23.y) * 0.5}
	m0123 := vec2{(m012.x + m123.x) * 0.5, (m012.y + m123.y) * 0.5}

	flattenCubic(p0, m01, m012, m0123, tolSq, depth+1, out)
	flattenCubic(m0123, m123, m23, p3, tolSq, depth+1, out)
}

func buildSubPaths(cmds []pathCmd, mapFn func(x, y float64) vec2, tolPx float64) []subPath {
	tolSq := tolPx * tolPx
	var paths []subPath
	var cur *subPath
	var curPt vec2

	for _, cmd := range cmds {
		switch cmd.kind {
		case cmdMoveTo:
			p := mapFn(cmd.pts[0][0], cmd.pts[0][1])
			paths = append(paths, subPath{pts: []vec2{p}})
			cur = &paths[len(paths)-1]
			curPt = p
		case cmdLineTo:
			if cur == nil {
				continue
			}
			p := mapFn(cmd.pts[0][0], cmd.pts[0][1])
			cur.pts = append(cur.pts, p)
			curPt = p
		case cmdCubicTo:
			if cur == nil {
				continue
			}
			p1 := mapFn(cmd.pts[0][0], cmd.pts[0][1])
			p2 := mapFn(cmd.pts[1][0], cmd.pts[1][1])
			p3 := mapFn(cmd.pts[2][0], cmd.pts[2][1])
			flattenCubic(curPt, p1, p2, p3, tolSq, 0, &cur.pts)
			curPt = p3
		case cmdClose:
			if cur == nil {
				continue
			}
			cur.closed = true
			if len(cur.pts) > 0 {
				curPt = cur.pts[0]
			}
		}
	}
	return paths
}

type scanEdge struct {
	x0, y0 float64
	x1, y1 float64
	dir    int
}

type scanHit struct {
	x   float64
	dir int
}

func rasterizeFillMask(paths []subPath, rule glyphFillRule, w, h int) []uint8 {
	mask := make([]uint8, w*h)
	var edges []scanEdge
	minY := float64(h)
	maxY := 0.0

	addEdge := func(a, b vec2) {
		if a.y == b.y {
			return
		}
		dir := 1
		if a.y > b.y {
			a, b = b, a
			dir = -1
		}
		if b.y <= 0 || a.y >= float64(h) {
			return
		}
		if a.y < minY {
			minY = a.y
		}
		if b.y > maxY {
			maxY = b.y
		}
		edges = append(edges, scanEdge{x0: a.x, y0: a.y, x1: b.x, y1: b.y, dir: dir})
	}

	for _, sp := range paths {
		if len(sp.pts) < 2 {
			continue
		}
		for i := 0; i+1 < len(sp.pts); i++ {
			addEdge(sp.pts[i], sp.pts[i+1])
		}
		// Fill always closes subpaths implicitly per SVG spec
		addEdge(sp.pts[len(sp.pts)-1], sp.pts[0])
	}

	if len(edges) == 0 {
		return mask
	}

	yStart := int(math.Floor(minY))
	if yStart < 0 {
		yStart = 0
	}
	yEnd := int(math.Ceil(maxY))
	if yEnd > h {
		yEnd = h
	}

	const subSamples = 8
	rowCov := make([]float64, w)
	var hits []scanHit

	for y := yStart; y < yEnd; y++ {
		for i := range rowCov {
			rowCov[i] = 0
		}
		for s := 0; s < subSamples; s++ {
			sy := float64(y) + (float64(s)+0.5)/float64(subSamples)
			hits = hits[:0]
			for _, e := range edges {
				if e.y0 <= sy && sy < e.y1 {
					t := (sy - e.y0) / (e.y1 - e.y0)
					x := e.x0 + t*(e.x1-e.x0)
					hits = append(hits, scanHit{x: x, dir: e.dir})
				}
			}
			if len(hits) < 2 {
				continue
			}
			sort.Slice(hits, func(i, j int) bool {
				return hits[i].x < hits[j].x
			})

			winding := 0
			count := 0
			inside := false
			spanStart := 0.0

			for _, hit := range hits {
				wasInside := inside
				if rule == fillNonZero {
					winding += hit.dir
					inside = winding != 0
				} else {
					count++
					inside = (count & 1) == 1
				}
				if !wasInside && inside {
					spanStart = hit.x
				} else if wasInside && !inside {
					spanEnd := hit.x
					if spanEnd > 0 && spanStart < float64(w) {
						if spanStart < 0 {
							spanStart = 0
						}
						if spanEnd > float64(w) {
							spanEnd = float64(w)
						}
						px0 := int(math.Floor(spanStart))
						px1 := int(math.Floor(spanEnd))
						if px1 >= w {
							px1 = w - 1
						}
						for px := px0; px <= px1; px++ {
							l := math.Max(spanStart, float64(px))
							r := math.Min(spanEnd, float64(px+1))
							if r > l {
								rowCov[px] += r - l
							}
						}
					}
				}
			}
		}

		rowOff := y * w
		for px := 0; px < w; px++ {
			c := rowCov[px] / float64(subSamples)
			if c <= 0 {
				continue
			}
			if c > 1 {
				c = 1
			}
			mask[rowOff+px] = uint8(c*255.0 + 0.5)
		}
	}
	return mask
}

func pointInTri(px, py float64, a, b, c vec2) bool {
	s1 := (b.x-a.x)*(py-a.y) - (b.y-a.y)*(px-a.x)
	s2 := (c.x-b.x)*(py-b.y) - (c.y-b.y)*(px-b.x)
	s3 := (a.x-c.x)*(py-c.y) - (a.y-c.y)*(px-c.x)
	hasNeg := (s1 < 0) || (s2 < 0) || (s3 < 0)
	hasPos := (s1 > 0) || (s2 > 0) || (s3 > 0)
	return !(hasNeg && hasPos)
}

func rasterizeTriMax(mask []uint8, w, h int, a, b, c vec2) {
	minX := int(math.Floor(math.Min(a.x, math.Min(b.x, c.x))))
	maxX := int(math.Ceil(math.Max(a.x, math.Max(b.x, c.x))))
	minY := int(math.Floor(math.Min(a.y, math.Min(b.y, c.y))))
	maxY := int(math.Ceil(math.Max(a.y, math.Max(b.y, c.y))))

	if minX < 0 {
		minX = 0
	}
	if maxX > w {
		maxX = w
	}
	if minY < 0 {
		minY = 0
	}
	if maxY > h {
		maxY = h
	}
	if minX >= maxX || minY >= maxY {
		return
	}

	const sub = 8
	const invSub2 = 255.0 / float64(sub*sub)
	for py := minY; py < maxY; py++ {
		rowOff := py * w
		for px := minX; px < maxX; px++ {
			hits := 0
			for sy := 0; sy < sub; sy++ {
				fy := float64(py) + (float64(sy)+0.5)/float64(sub)
				for sx := 0; sx < sub; sx++ {
					fx := float64(px) + (float64(sx)+0.5)/float64(sub)
					if pointInTri(fx, fy, a, b, c) {
						hits++
					}
				}
			}
			if hits > 0 {
				val := uint8(float64(hits)*invSub2 + 0.5)
				if val > mask[rowOff+px] {
					mask[rowOff+px] = val
				}
			}
		}
	}
}

func rasterizeQuadMax(mask []uint8, w, h int, a, b, c, d vec2) {
	minX := int(math.Floor(math.Min(math.Min(a.x, b.x), math.Min(c.x, d.x))))
	maxX := int(math.Ceil(math.Max(math.Max(a.x, b.x), math.Max(c.x, d.x))))
	minY := int(math.Floor(math.Min(math.Min(a.y, b.y), math.Min(c.y, d.y))))
	maxY := int(math.Ceil(math.Max(math.Max(a.y, b.y), math.Max(c.y, d.y))))

	if minX < 0 {
		minX = 0
	}
	if maxX > w {
		maxX = w
	}
	if minY < 0 {
		minY = 0
	}
	if maxY > h {
		maxY = h
	}
	if minX >= maxX || minY >= maxY {
		return
	}

	const sub = 8
	const invSub2 = 255.0 / float64(sub*sub)
	for py := minY; py < maxY; py++ {
		rowOff := py * w
		for px := minX; px < maxX; px++ {
			hits := 0
			for sy := 0; sy < sub; sy++ {
				fy := float64(py) + (float64(sy)+0.5)/float64(sub)
				for sx := 0; sx < sub; sx++ {
					fx := float64(px) + (float64(sx)+0.5)/float64(sub)
					if pointInTri(fx, fy, a, b, c) || pointInTri(fx, fy, a, c, d) {
						hits++
					}
				}
			}
			if hits > 0 {
				val := uint8(float64(hits)*invSub2 + 0.5)
				if val > mask[rowOff+px] {
					mask[rowOff+px] = val
				}
			}
		}
	}
}

func rasterizeDiskMax(mask []uint8, w, h int, center vec2, radius float64, mapLocalToPx func(float64, float64) vec2, invLin [4]float64, hasInv bool) {
	// Bounding box from transformed cardinal axes
	p0 := mapLocalToPx(center.x-radius, center.y-radius)
	p1 := mapLocalToPx(center.x+radius, center.y-radius)
	p2 := mapLocalToPx(center.x+radius, center.y+radius)
	p3 := mapLocalToPx(center.x-radius, center.y+radius)

	minX := int(math.Floor(math.Min(math.Min(p0.x, p1.x), math.Min(p2.x, p3.x)))) - 1
	maxX := int(math.Ceil(math.Max(math.Max(p0.x, p1.x), math.Max(p2.x, p3.x)))) + 1
	minY := int(math.Floor(math.Min(math.Min(p0.y, p1.y), math.Min(p2.y, p3.y)))) - 1
	maxY := int(math.Ceil(math.Max(math.Max(p0.y, p1.y), math.Max(p2.y, p3.y)))) + 1

	if minX < 0 {
		minX = 0
	}
	if maxX > w {
		maxX = w
	}
	if minY < 0 {
		minY = 0
	}
	if maxY > h {
		maxY = h
	}
	if minX >= maxX || minY >= maxY || !hasInv {
		return
	}

	cPx := mapLocalToPx(center.x, center.y)
	rSq := radius * radius
	const sub = 8
	const invSub2 = 255.0 / float64(sub*sub)

	for py := minY; py < maxY; py++ {
		rowOff := py * w
		for px := minX; px < maxX; px++ {
			hits := 0
			for sy := 0; sy < sub; sy++ {
				dy := float64(py) + (float64(sy)+0.5)/float64(sub) - cPx.y
				for sx := 0; sx < sub; sx++ {
					dx := float64(px) + (float64(sx)+0.5)/float64(sub) - cPx.x
					lx := invLin[0]*dx + invLin[1]*dy
					ly := invLin[2]*dx + invLin[3]*dy
					if lx*lx+ly*ly <= rSq {
						hits++
					}
				}
			}
			if hits > 0 {
				val := uint8(float64(hits)*invSub2 + 0.5)
				if val > mask[rowOff+px] {
					mask[rowOff+px] = val
				}
			}
		}
	}
}

func rasterizeStrokeMask(layer vgLayer, vt viewBoxTransform, w, h int) []uint8 {
	mask := make([]uint8, w*h)

	// Linear mapping from local (viewBox after layer.matrix) to pixel space
	linA := layer.matrix.a * vt.sx
	linC := layer.matrix.c * vt.sx
	linB := layer.matrix.b * vt.sy
	linD := layer.matrix.d * vt.sy
	scaleMax := math.Max(math.Hypot(linA, linB), math.Hypot(linC, linD))
	if scaleMax <= 0 {
		return mask
	}
	tolLocal := 0.15 / scaleMax
	if tolLocal < 1e-4 {
		tolLocal = 1e-4
	}

	localPaths := buildSubPaths(layer.cmds, func(x, y float64) vec2 {
		return vec2{x: x, y: y}
	}, tolLocal)

	mapLocalToPx := func(x, y float64) vec2 {
		mx, my := layer.matrix.apply(x, y)
		return vt.toPixel(mx, my)
	}

	det := linA*linD - linC*linB
	var invLin [4]float64
	hasInv := math.Abs(det) > 1e-12
	if hasInv {
		invDet := 1.0 / det
		invLin = [4]float64{linD * invDet, -linC * invDet, -linB * invDet, linA * invDet}
	}

	hw := layer.strokeWidth * 0.5
	const miterLimit = 4.0

	for _, sp := range localPaths {
		// Deduplicate consecutive identical points
		pts := make([]vec2, 0, len(sp.pts))
		for _, p := range sp.pts {
			if len(pts) == 0 || math.Hypot(p.x-pts[len(pts)-1].x, p.y-pts[len(pts)-1].y) > 1e-6 {
				pts = append(pts, p)
			}
		}
		if sp.closed && len(pts) > 1 {
			if math.Hypot(pts[len(pts)-1].x-pts[0].x, pts[len(pts)-1].y-pts[0].y) <= 1e-6 {
				pts = pts[:len(pts)-1]
			}
		}

		if len(pts) == 0 {
			continue
		}
		if len(pts) == 1 {
			switch layer.lineCap {
			case capRound:
				rasterizeDiskMax(mask, w, h, pts[0], hw, mapLocalToPx, invLin, hasInv)
			case capSquare:
				a := mapLocalToPx(pts[0].x-hw, pts[0].y-hw)
				b := mapLocalToPx(pts[0].x+hw, pts[0].y-hw)
				c := mapLocalToPx(pts[0].x+hw, pts[0].y+hw)
				d := mapLocalToPx(pts[0].x-hw, pts[0].y+hw)
				rasterizeQuadMax(mask, w, h, a, b, c, d)
			}
			continue
		}

		nSegs := len(pts) - 1
		if sp.closed {
			nSegs = len(pts)
		}

		dirs := make([]vec2, nSegs)
		norms := make([]vec2, nSegs)

		for i := 0; i < nSegs; i++ {
			p0 := pts[i]
			p1 := pts[(i+1)%len(pts)]
			dx := p1.x - p0.x
			dy := p1.y - p0.y
			l := math.Hypot(dx, dy)
			if l == 0 {
				continue
			}
			ux, uy := dx/l, dy/l
			nx, ny := -uy, ux
			dirs[i] = vec2{ux, uy}
			norms[i] = vec2{nx, ny}

			q0 := mapLocalToPx(p0.x+nx*hw, p0.y+ny*hw)
			q1 := mapLocalToPx(p1.x+nx*hw, p1.y+ny*hw)
			q2 := mapLocalToPx(p1.x-nx*hw, p1.y-ny*hw)
			q3 := mapLocalToPx(p0.x-nx*hw, p0.y-ny*hw)
			rasterizeQuadMax(mask, w, h, q0, q1, q2, q3)
		}

		// Joins
		startJoin := 1
		endJoin := len(pts) - 1
		if sp.closed {
			startJoin = 0
			endJoin = len(pts)
		}
		for i := startJoin; i < endJoin; i++ {
			prevIdx := i - 1
			if prevIdx < 0 {
				prevIdx = nSegs - 1
			}
			currIdx := i % nSegs
			d1 := dirs[prevIdx]
			d2 := dirs[currIdx]
			n1 := norms[prevIdx]
			n2 := norms[currIdx]
			p := pts[i%len(pts)]

			if layer.lineJoin == joinRound {
				rasterizeDiskMax(mask, w, h, p, hw, mapLocalToPx, invLin, hasInv)
				continue
			}

			cross := d1.x*d2.y - d1.y*d2.x
			if math.Abs(cross) < 1e-9 {
				if d1.x*d2.x+d1.y*d2.y < 0 {
					// 180-degree reversal
					if layer.lineJoin == joinRound {
						rasterizeDiskMax(mask, w, h, p, hw, mapLocalToPx, invLin, hasInv)
					}
				}
				continue
			}

			sign := 1.0
			if cross > 0 {
				sign = -1.0
			}
			o1 := vec2{p.x + n1.x*hw*sign, p.y + n1.y*hw*sign}
			o2 := vec2{p.x + n2.x*hw*sign, p.y + n2.y*hw*sign}

			pPx := mapLocalToPx(p.x, p.y)
			o1Px := mapLocalToPx(o1.x, o1.y)
			o2Px := mapLocalToPx(o2.x, o2.y)

			if layer.lineJoin == joinBevel {
				rasterizeTriMax(mask, w, h, pPx, o1Px, o2Px)
				continue
			}

			// Miter join: intersect (o1 + t*d1) and (o2 + u*d2)
			den := d1.x*d2.y - d1.y*d2.x
			dx := o2.x - o1.x
			dy := o2.y - o1.y
			t := (dx*d2.y - dy*d2.x) / den
			miterPt := vec2{o1.x + t*d1.x, o1.y + t*d1.y}
			miterLen := math.Hypot(miterPt.x-p.x, miterPt.y-p.y)
			if miterLen <= miterLimit*hw {
				mPx := mapLocalToPx(miterPt.x, miterPt.y)
				rasterizeTriMax(mask, w, h, pPx, o1Px, mPx)
				rasterizeTriMax(mask, w, h, pPx, mPx, o2Px)
			} else {
				rasterizeTriMax(mask, w, h, pPx, o1Px, o2Px)
			}
		}

		// Caps for open subpaths
		if !sp.closed {
			// Start cap at pts[0] facing -dirs[0]
			switch layer.lineCap {
			case capRound:
				rasterizeDiskMax(mask, w, h, pts[0], hw, mapLocalToPx, invLin, hasInv)
			case capSquare:
				d := dirs[0]
				n := norms[0]
				p := pts[0]
				a := mapLocalToPx(p.x+n.x*hw, p.y+n.y*hw)
				b := mapLocalToPx(p.x-d.x*hw+n.x*hw, p.y-d.y*hw+n.y*hw)
				c := mapLocalToPx(p.x-d.x*hw-n.x*hw, p.y-d.y*hw-n.y*hw)
				dd := mapLocalToPx(p.x-n.x*hw, p.y-n.y*hw)
				rasterizeQuadMax(mask, w, h, a, b, c, dd)
			}

			// End cap at pts[last] facing +dirs[nSegs-1]
			lastP := pts[len(pts)-1]
			lastD := dirs[nSegs-1]
			lastN := norms[nSegs-1]
			switch layer.lineCap {
			case capRound:
				rasterizeDiskMax(mask, w, h, lastP, hw, mapLocalToPx, invLin, hasInv)
			case capSquare:
				a := mapLocalToPx(lastP.x+lastN.x*hw, lastP.y+lastN.y*hw)
				b := mapLocalToPx(lastP.x+lastD.x*hw+lastN.x*hw, lastP.y+lastD.y*hw+lastN.y*hw)
				c := mapLocalToPx(lastP.x+lastD.x*hw-lastN.x*hw, lastP.y+lastD.y*hw-lastN.y*hw)
				dd := mapLocalToPx(lastP.x-lastN.x*hw, lastP.y-lastN.y*hw)
				rasterizeQuadMax(mask, w, h, a, b, c, dd)
			}
		}
	}

	return mask
}
