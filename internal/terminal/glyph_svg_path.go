package terminal

import (
	"math"
	"strconv"
)

type svgPathScanner struct {
	s   string
	pos int
}

func (sc *svgPathScanner) skipSep() {
	for sc.pos < len(sc.s) {
		c := sc.s[sc.pos]
		if c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == ',' {
			sc.pos++
		} else {
			break
		}
	}
}

func (sc *svgPathScanner) hasMore() bool {
	sc.skipSep()
	return sc.pos < len(sc.s)
}

func (sc *svgPathScanner) peekByte() byte {
	sc.skipSep()
	if sc.pos >= len(sc.s) {
		return 0
	}
	return sc.s[sc.pos]
}

func isSVGPathCmdByte(b byte) bool {
	switch b {
	case 'M', 'm', 'L', 'l', 'H', 'h', 'V', 'v',
		'C', 'c', 'S', 's', 'Q', 'q', 'T', 't',
		'A', 'a', 'Z', 'z':
		return true
	default:
		return false
	}
}

func (sc *svgPathScanner) nextNumber() (float64, error) {
	sc.skipSep()
	if sc.pos >= len(sc.s) {
		return 0, errMalformedVG
	}
	start := sc.pos
	if sc.s[sc.pos] == '+' || sc.s[sc.pos] == '-' {
		sc.pos++
	}
	hasDigit := false
	for sc.pos < len(sc.s) && sc.s[sc.pos] >= '0' && sc.s[sc.pos] <= '9' {
		hasDigit = true
		sc.pos++
	}
	if sc.pos < len(sc.s) && sc.s[sc.pos] == '.' {
		sc.pos++
		for sc.pos < len(sc.s) && sc.s[sc.pos] >= '0' && sc.s[sc.pos] <= '9' {
			hasDigit = true
			sc.pos++
		}
	}
	if !hasDigit {
		return 0, errMalformedVG
	}
	if sc.pos < len(sc.s) && (sc.s[sc.pos] == 'e' || sc.s[sc.pos] == 'E') {
		expPos := sc.pos
		sc.pos++
		if sc.pos < len(sc.s) && (sc.s[sc.pos] == '+' || sc.s[sc.pos] == '-') {
			sc.pos++
		}
		expDigits := false
		for sc.pos < len(sc.s) && sc.s[sc.pos] >= '0' && sc.s[sc.pos] <= '9' {
			expDigits = true
			sc.pos++
		}
		if !expDigits {
			sc.pos = expPos
		}
	}
	v, err := strconv.ParseFloat(sc.s[start:sc.pos], 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, errMalformedVG
	}
	return v, nil
}

func (sc *svgPathScanner) nextFlag() (bool, error) {
	sc.skipSep()
	if sc.pos >= len(sc.s) {
		return false, errMalformedVG
	}
	b := sc.s[sc.pos]
	sc.pos++
	switch b {
	case '0':
		return false, nil
	case '1':
		return true, nil
	default:
		return false, errMalformedVG
	}
}

func parseSVGPath(pathStr string) ([]pathCmd, int, error) {
	sc := &svgPathScanner{s: pathStr}
	var cmds []pathCmd
	segCount := 0
	addSeg := func() error {
		segCount++
		if segCount > maxGlyphSegments {
			return errOutlineTooLarge
		}
		return nil
	}

	var curX, curY float64
	var startX, startY float64
	var lastCubicX, lastCubicY float64
	var lastQuadX, lastQuadY float64
	var prevCmd byte
	hasSubpath := false

	for sc.hasMore() {
		b := sc.peekByte()
		var cmd byte
		if isSVGPathCmdByte(b) {
			cmd = b
			sc.pos++
		} else {
			if prevCmd == 0 {
				return nil, 0, errMalformedVG
			}
			switch prevCmd {
			case 'M':
				cmd = 'L'
			case 'm':
				cmd = 'l'
			case 'Z', 'z':
				return nil, 0, errMalformedVG
			default:
				cmd = prevCmd
			}
		}

		if cmd != 'M' && cmd != 'm' && !hasSubpath {
			return nil, 0, errMalformedVG
		}

		switch cmd {
		case 'M', 'm':
			x, err := sc.nextNumber()
			if err != nil {
				return nil, 0, err
			}
			y, err := sc.nextNumber()
			if err != nil {
				return nil, 0, err
			}
			if cmd == 'm' && hasSubpath {
				x += curX
				y += curY
			}
			curX, curY = x, y
			startX, startY = x, y
			hasSubpath = true
			cmds = append(cmds, pathCmd{kind: cmdMoveTo, pts: [3][2]float64{{x, y}}})

		case 'L', 'l':
			if err := addSeg(); err != nil {
				return nil, 0, err
			}
			x, err := sc.nextNumber()
			if err != nil {
				return nil, 0, err
			}
			y, err := sc.nextNumber()
			if err != nil {
				return nil, 0, err
			}
			if cmd == 'l' {
				x += curX
				y += curY
			}
			curX, curY = x, y
			cmds = append(cmds, pathCmd{kind: cmdLineTo, pts: [3][2]float64{{x, y}}})

		case 'H', 'h':
			if err := addSeg(); err != nil {
				return nil, 0, err
			}
			x, err := sc.nextNumber()
			if err != nil {
				return nil, 0, err
			}
			if cmd == 'h' {
				x += curX
			}
			curX = x
			cmds = append(cmds, pathCmd{kind: cmdLineTo, pts: [3][2]float64{{curX, curY}}})

		case 'V', 'v':
			if err := addSeg(); err != nil {
				return nil, 0, err
			}
			y, err := sc.nextNumber()
			if err != nil {
				return nil, 0, err
			}
			if cmd == 'v' {
				y += curY
			}
			curY = y
			cmds = append(cmds, pathCmd{kind: cmdLineTo, pts: [3][2]float64{{curX, curY}}})

		case 'C', 'c':
			if err := addSeg(); err != nil {
				return nil, 0, err
			}
			x1, err := sc.nextNumber()
			if err != nil {
				return nil, 0, err
			}
			y1, err := sc.nextNumber()
			if err != nil {
				return nil, 0, err
			}
			x2, err := sc.nextNumber()
			if err != nil {
				return nil, 0, err
			}
			y2, err := sc.nextNumber()
			if err != nil {
				return nil, 0, err
			}
			x, err := sc.nextNumber()
			if err != nil {
				return nil, 0, err
			}
			y, err := sc.nextNumber()
			if err != nil {
				return nil, 0, err
			}
			if cmd == 'c' {
				x1 += curX
				y1 += curY
				x2 += curX
				y2 += curY
				x += curX
				y += curY
			}
			lastCubicX, lastCubicY = x2, y2
			curX, curY = x, y
			cmds = append(cmds, pathCmd{kind: cmdCubicTo, pts: [3][2]float64{{x1, y1}, {x2, y2}, {x, y}}})

		case 'S', 's':
			if err := addSeg(); err != nil {
				return nil, 0, err
			}
			x2, err := sc.nextNumber()
			if err != nil {
				return nil, 0, err
			}
			y2, err := sc.nextNumber()
			if err != nil {
				return nil, 0, err
			}
			x, err := sc.nextNumber()
			if err != nil {
				return nil, 0, err
			}
			y, err := sc.nextNumber()
			if err != nil {
				return nil, 0, err
			}
			if cmd == 's' {
				x2 += curX
				y2 += curY
				x += curX
				y += curY
			}
			x1, y1 := curX, curY
			if prevCmd == 'C' || prevCmd == 'c' || prevCmd == 'S' || prevCmd == 's' {
				x1 = 2*curX - lastCubicX
				y1 = 2*curY - lastCubicY
			}
			lastCubicX, lastCubicY = x2, y2
			curX, curY = x, y
			cmds = append(cmds, pathCmd{kind: cmdCubicTo, pts: [3][2]float64{{x1, y1}, {x2, y2}, {x, y}}})

		case 'Q', 'q':
			if err := addSeg(); err != nil {
				return nil, 0, err
			}
			qx, err := sc.nextNumber()
			if err != nil {
				return nil, 0, err
			}
			qy, err := sc.nextNumber()
			if err != nil {
				return nil, 0, err
			}
			x, err := sc.nextNumber()
			if err != nil {
				return nil, 0, err
			}
			y, err := sc.nextNumber()
			if err != nil {
				return nil, 0, err
			}
			if cmd == 'q' {
				qx += curX
				qy += curY
				x += curX
				y += curY
			}
			lastQuadX, lastQuadY = qx, qy
			c1x := curX + (2.0/3.0)*(qx-curX)
			c1y := curY + (2.0/3.0)*(qy-curY)
			c2x := x + (2.0/3.0)*(qx-x)
			c2y := y + (2.0/3.0)*(qy-y)
			curX, curY = x, y
			cmds = append(cmds, pathCmd{kind: cmdCubicTo, pts: [3][2]float64{{c1x, c1y}, {c2x, c2y}, {x, y}}})

		case 'T', 't':
			if err := addSeg(); err != nil {
				return nil, 0, err
			}
			x, err := sc.nextNumber()
			if err != nil {
				return nil, 0, err
			}
			y, err := sc.nextNumber()
			if err != nil {
				return nil, 0, err
			}
			if cmd == 't' {
				x += curX
				y += curY
			}
			qx, qy := curX, curY
			if prevCmd == 'Q' || prevCmd == 'q' || prevCmd == 'T' || prevCmd == 't' {
				qx = 2*curX - lastQuadX
				qy = 2*curY - lastQuadY
			}
			lastQuadX, lastQuadY = qx, qy
			c1x := curX + (2.0/3.0)*(qx-curX)
			c1y := curY + (2.0/3.0)*(qy-curY)
			c2x := x + (2.0/3.0)*(qx-x)
			c2y := y + (2.0/3.0)*(qy-y)
			curX, curY = x, y
			cmds = append(cmds, pathCmd{kind: cmdCubicTo, pts: [3][2]float64{{c1x, c1y}, {c2x, c2y}, {x, y}}})

		case 'A', 'a':
			if err := addSeg(); err != nil {
				return nil, 0, err
			}
			rx, err := sc.nextNumber()
			if err != nil {
				return nil, 0, err
			}
			ry, err := sc.nextNumber()
			if err != nil {
				return nil, 0, err
			}
			xRot, err := sc.nextNumber()
			if err != nil {
				return nil, 0, err
			}
			largeArc, err := sc.nextFlag()
			if err != nil {
				return nil, 0, err
			}
			sweep, err := sc.nextFlag()
			if err != nil {
				return nil, 0, err
			}
			x, err := sc.nextNumber()
			if err != nil {
				return nil, 0, err
			}
			y, err := sc.nextNumber()
			if err != nil {
				return nil, 0, err
			}
			if cmd == 'a' {
				x += curX
				y += curY
			}
			arcCmds := arcToCubicCmds(curX, curY, rx, ry, xRot, largeArc, sweep, x, y)
			cmds = append(cmds, arcCmds...)
			curX, curY = x, y

		case 'Z', 'z':
			if err := addSeg(); err != nil {
				return nil, 0, err
			}
			cmds = append(cmds, pathCmd{kind: cmdClose})
			curX, curY = startX, startY
		}

		prevCmd = cmd
	}

	if len(cmds) == 0 {
		return nil, 0, errMalformedVG
	}
	return cmds, segCount, nil
}

func vectorAngle(ux, uy, vx, vy float64) float64 {
	dot := ux*vx + uy*vy
	den := math.Hypot(ux, uy) * math.Hypot(vx, vy)
	if den == 0 {
		return 0
	}
	c := dot / den
	if c > 1 {
		c = 1
	} else if c < -1 {
		c = -1
	}
	ang := math.Acos(c)
	if ux*vy-uy*vx < 0 {
		ang = -ang
	}
	return ang
}

func arcToCubicCmds(x1, y1, rx, ry, phiDeg float64, largeArc, sweep bool, x2, y2 float64) []pathCmd {
	if x1 == x2 && y1 == y2 {
		return nil
	}
	if rx == 0 || ry == 0 {
		return []pathCmd{{kind: cmdLineTo, pts: [3][2]float64{{x2, y2}}}}
	}
	rx = math.Abs(rx)
	ry = math.Abs(ry)
	phi := phiDeg * math.Pi / 180.0
	cosPhi := math.Cos(phi)
	sinPhi := math.Sin(phi)

	dx2 := (x1 - x2) * 0.5
	dy2 := (y1 - y2) * 0.5
	x1p := cosPhi*dx2 + sinPhi*dy2
	y1p := -sinPhi*dx2 + cosPhi*dy2

	rx2 := rx * rx
	ry2 := ry * ry
	x1p2 := x1p * x1p
	y1p2 := y1p * y1p

	lambda := x1p2/rx2 + y1p2/ry2
	if lambda > 1 {
		s := math.Sqrt(lambda)
		rx *= s
		ry *= s
		rx2 = rx * rx
		ry2 = ry * ry
	}

	num := rx2*ry2 - rx2*y1p2 - ry2*x1p2
	if num < 0 {
		num = 0
	}
	den := rx2*y1p2 + ry2*x1p2
	coef := 0.0
	if den > 0 {
		coef = math.Sqrt(num / den)
	}
	if largeArc == sweep {
		coef = -coef
	}
	cxp := coef * rx * y1p / ry
	cyp := -coef * ry * x1p / rx

	cx := cosPhi*cxp - sinPhi*cyp + (x1+x2)*0.5
	cy := sinPhi*cxp + cosPhi*cyp + (y1+y2)*0.5

	ux := (x1p - cxp) / rx
	uy := (y1p - cyp) / ry
	vx := (-x1p - cxp) / rx
	vy := (-y1p - cyp) / ry

	theta1 := vectorAngle(1, 0, ux, uy)
	dtheta := vectorAngle(ux, uy, vx, vy)
	if !sweep && dtheta > 0 {
		dtheta -= 2 * math.Pi
	} else if sweep && dtheta < 0 {
		dtheta += 2 * math.Pi
	}

	nSegs := int(math.Ceil(math.Abs(dtheta) / (math.Pi * 0.5)))
	if nSegs < 1 {
		nSegs = 1
	}
	dt := dtheta / float64(nSegs)
	out := make([]pathCmd, 0, nSegs)

	mapPt := func(px, py float64) [2]float64 {
		return [2]float64{
			cx + cosPhi*rx*px - sinPhi*ry*py,
			cy + sinPhi*rx*px + cosPhi*ry*py,
		}
	}

	for i := 0; i < nSegs; i++ {
		t0 := theta1 + float64(i)*dt
		t1 := t0 + dt
		alpha := (4.0 / 3.0) * math.Tan(dt*0.25)
		c0, s0 := math.Cos(t0), math.Sin(t0)
		c1, s1 := math.Cos(t1), math.Sin(t1)

		p1 := mapPt(c0-alpha*s0, s0+alpha*c0)
		p2 := mapPt(c1+alpha*s1, s1-alpha*c1)
		p3 := mapPt(c1, s1)
		out = append(out, pathCmd{kind: cmdCubicTo, pts: [3][2]float64{p1, p2, p3}})
	}
	return out
}

// --- Pure Go Rasterizer (image.RGBA) ---
