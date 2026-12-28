package terminal

import (
	"image/color"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

func splitTopLevel(s string, sep byte) []string {
	var out []string
	depth := 0
	start := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '(':
			depth++
		case ')':
			if depth > 0 {
				depth--
			}
		case sep:
			if depth == 0 {
				out = append(out, s[start:i])
				start = i + 1
			}
		}
	}
	out = append(out, s[start:])
	return out
}

func indexTopLevelByte(s string, target byte) int {
	depth := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '(':
			depth++
		case ')':
			if depth > 0 {
				depth--
			}
		default:
			if depth == 0 && s[i] == target {
				return i
			}
		}
	}
	return -1
}

func parseVG(payload string) ([]vgLayer, bool, error) {
	rawLayers := strings.Split(payload, "|")
	if len(rawLayers) == 0 || len(rawLayers) > maxGlyphLayers {
		if len(rawLayers) > maxGlyphLayers {
			return nil, false, errOutlineTooLarge
		}
		return nil, false, errMalformedVG
	}

	layers := make([]vgLayer, 0, len(rawLayers))
	totalSegs := 0
	usesFG := false

	for _, rawLayer := range rawLayers {
		rawLayer = strings.TrimSpace(rawLayer)
		if rawLayer == "" {
			return nil, false, errMalformedVG
		}
		colonIdx := indexTopLevelByte(rawLayer, ':')
		if colonIdx <= 0 {
			return nil, false, errMalformedVG
		}
		header := rawLayer[:colonIdx]
		pathStr := strings.TrimSpace(rawLayer[colonIdx+1:])
		if pathStr == "" {
			return nil, false, errMalformedVG
		}

		layer, segCount, err := parseVGLayer(header, pathStr)
		if err != nil {
			return nil, false, err
		}
		totalSegs += segCount
		if totalSegs > maxGlyphSegments {
			return nil, false, errOutlineTooLarge
		}
		if layer.paint.usesFG() {
			usesFG = true
		}
		layers = append(layers, layer)
	}

	return layers, usesFG, nil
}

func parseVGLayer(header, pathStr string) (vgLayer, int, error) {
	args := splitTopLevel(header, ',')
	for i := range args {
		args[i] = strings.TrimSpace(args[i])
	}
	if len(args) < 2 || len(args) > 3 {
		return vgLayer{}, 0, errMalformedVG
	}

	kindSpec := args[0]
	var layer vgLayer
	layer.matrix = identityMatrix()

	switch {
	case strings.HasPrefix(kindSpec, "fill="):
		layer.kind = layerFill
		rule, err := parseFillRule(strings.TrimPrefix(kindSpec, "fill="))
		if err != nil {
			return vgLayer{}, 0, err
		}
		layer.fillRule = rule
		paint, err := parsePaint(args[1])
		if err != nil {
			return vgLayer{}, 0, err
		}
		layer.paint = paint
		if len(args) == 3 {
			mat, err := parseMatrixSpec(args[2])
			if err != nil {
				return vgLayer{}, 0, err
			}
			layer.matrix = mat
		}

	case strings.HasPrefix(kindSpec, "stroke="):
		layer.kind = layerStroke
		w, lc, lj, err := parseStrokeSpec(strings.TrimPrefix(kindSpec, "stroke="))
		if err != nil {
			return vgLayer{}, 0, err
		}
		layer.strokeWidth = w
		layer.lineCap = lc
		layer.lineJoin = lj
		paint, err := parsePaint(args[1])
		if err != nil {
			return vgLayer{}, 0, err
		}
		layer.paint = paint
		if len(args) == 3 {
			mat, err := parseMatrixSpec(args[2])
			if err != nil {
				return vgLayer{}, 0, err
			}
			layer.matrix = mat
		}

	case strings.HasPrefix(kindSpec, "clip="):
		layer.kind = layerClip
		n, err := strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(kindSpec, "clip=")))
		if err != nil || n <= 0 {
			return vgLayer{}, 0, errMalformedVG
		}
		layer.clipCount = n
		rule, err := parseFillRule(args[1])
		if err != nil {
			return vgLayer{}, 0, err
		}
		layer.fillRule = rule
		if len(args) == 3 {
			mat, err := parseMatrixSpec(args[2])
			if err != nil {
				return vgLayer{}, 0, err
			}
			layer.matrix = mat
		}

	default:
		return vgLayer{}, 0, errMalformedVG
	}

	cmds, segCount, err := parseSVGPath(pathStr)
	if err != nil {
		return vgLayer{}, 0, err
	}
	layer.cmds = cmds
	return layer, segCount, nil
}

func parseFillRule(s string) (glyphFillRule, error) {
	switch strings.TrimSpace(s) {
	case "nonzero":
		return fillNonZero, nil
	case "evenodd":
		return fillEvenOdd, nil
	default:
		return fillNonZero, errMalformedVG
	}
}

func parseStrokeSpec(s string) (float64, glyphLineCap, glyphLineJoin, error) {
	widthStr := s
	styleStr := ""
	if idx := strings.IndexByte(s, '/'); idx >= 0 {
		widthStr = s[:idx]
		styleStr = s[idx+1:]
	}
	w, err := parseFiniteFloat(widthStr)
	if err != nil || w <= 0 {
		return 0, capButt, joinMiter, errMalformedVG
	}
	lc := capButt
	lj := joinMiter
	if styleStr != "" {
		tokens := strings.FieldsFunc(styleStr, func(r rune) bool {
			return r == '/' || r == '-' || r == '+'
		})
		if len(tokens) == 0 {
			return 0, capButt, joinMiter, errMalformedVG
		}
		for _, tok := range tokens {
			switch strings.ToLower(tok) {
			case "butt":
				lc = capButt
			case "square":
				lc = capSquare
			case "round":
				lc = capRound
				lj = joinRound
			case "miter":
				lj = joinMiter
			case "bevel":
				lj = joinBevel
			default:
				return 0, capButt, joinMiter, errMalformedVG
			}
		}
	}
	return w, lc, lj, nil
}

func parseMatrixSpec(s string) (glyphMatrix, error) {
	s = strings.TrimSpace(s)
	if !strings.HasPrefix(s, "m") {
		return glyphMatrix{}, errMalformedVG
	}
	rest := strings.TrimSpace(s[1:])
	if strings.HasPrefix(rest, "(") && strings.HasSuffix(rest, ")") {
		rest = rest[1 : len(rest)-1]
	}
	fields := strings.FieldsFunc(rest, func(r rune) bool {
		return unicode.IsSpace(r) || r == ','
	})
	if len(fields) != 6 {
		return glyphMatrix{}, errMalformedVG
	}
	var v [6]float64
	for i, f := range fields {
		val, err := parseFiniteFloat(f)
		if err != nil {
			return glyphMatrix{}, err
		}
		v[i] = val
	}
	return glyphMatrix{a: v[0], b: v[1], c: v[2], d: v[3], e: v[4], f: v[5]}, nil
}

func parseHexBytePair(hi, lo byte) (uint8, bool) {
	h, ok1 := hexVal(hi)
	l, ok2 := hexVal(lo)
	if !ok1 || !ok2 {
		return 0, false
	}
	return (h << 4) | l, true
}

func hexVal(b byte) (uint8, bool) {
	switch {
	case b >= '0' && b <= '9':
		return b - '0', true
	case b >= 'a' && b <= 'f':
		return b - 'a' + 10, true
	case b >= 'A' && b <= 'F':
		return b - 'A' + 10, true
	default:
		return 0, false
	}
}

func parseSolidOrFGColor(s string) (glyphPaintKind, color.NRGBA, float64, error) {
	s = strings.TrimSpace(s)
	if s == "fg" {
		return paintFG, color.NRGBA{}, 1.0, nil
	}
	if strings.HasPrefix(s, "fg@") {
		alphaStr := strings.TrimPrefix(s, "fg@")
		var alpha float64
		var err error
		if strings.HasSuffix(alphaStr, "%") {
			pct, e := parseFiniteFloat(strings.TrimSuffix(alphaStr, "%"))
			err = e
			alpha = pct / 100.0
		} else {
			alpha, err = parseFiniteFloat(alphaStr)
		}
		if err != nil || alpha < 0 || alpha > 1 {
			return paintSolid, color.NRGBA{}, 0, errMalformedVG
		}
		return paintFG, color.NRGBA{}, alpha, nil
	}
	if strings.HasPrefix(s, "#") {
		hex := s[1:]
		if len(hex) != 6 && len(hex) != 8 {
			return paintSolid, color.NRGBA{}, 0, errMalformedVG
		}
		r, ok1 := parseHexBytePair(hex[0], hex[1])
		g, ok2 := parseHexBytePair(hex[2], hex[3])
		b, ok3 := parseHexBytePair(hex[4], hex[5])
		if !ok1 || !ok2 || !ok3 {
			return paintSolid, color.NRGBA{}, 0, errMalformedVG
		}
		a := uint8(255)
		if len(hex) == 8 {
			var ok4 bool
			a, ok4 = parseHexBytePair(hex[6], hex[7])
			if !ok4 {
				return paintSolid, color.NRGBA{}, 0, errMalformedVG
			}
		}
		return paintSolid, color.NRGBA{R: r, G: g, B: b, A: a}, 1.0, nil
	}
	return paintSolid, color.NRGBA{}, 0, errMalformedVG
}

func parsePaint(s string) (glyphPaint, error) {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "lin(") && strings.HasSuffix(s, ")") {
		return parseGradient(s[4:len(s)-1], true)
	}
	if strings.HasPrefix(s, "rad(") && strings.HasSuffix(s, ")") {
		return parseGradient(s[4:len(s)-1], false)
	}
	kind, col, alpha, err := parseSolidOrFGColor(s)
	if err != nil {
		return glyphPaint{}, err
	}
	return glyphPaint{kind: kind, color: col, alpha: alpha}, nil
}

func parseGradient(inner string, isLinear bool) (glyphPaint, error) {
	parts := splitTopLevel(inner, ',')
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
		if parts[i] == "" {
			return glyphPaint{}, errMalformedVG
		}
	}

	coordNeed := 3
	if isLinear {
		coordNeed = 4
	}
	if len(parts) < 2 {
		return glyphPaint{}, errMalformedVG
	}

	var coords []float64
	var stopParts []string

	firstFields := strings.Fields(parts[0])
	if len(firstFields) == coordNeed {
		for _, f := range firstFields {
			v, err := parseFiniteFloat(f)
			if err != nil {
				return glyphPaint{}, err
			}
			coords = append(coords, v)
		}
		stopParts = parts[1:]
	} else if len(parts) > coordNeed {
		for i := 0; i < coordNeed; i++ {
			v, err := parseFiniteFloat(parts[i])
			if err != nil {
				return glyphPaint{}, err
			}
			coords = append(coords, v)
		}
		stopParts = parts[coordNeed:]
	} else {
		return glyphPaint{}, errMalformedVG
	}

	if len(stopParts) == 0 {
		return glyphPaint{}, errMalformedVG
	}

	stops := make([]glyphGradStop, len(stopParts))
	allHaveOffset := true
	anyHasOffset := false
	for i, sp := range stopParts {
		fields := strings.Fields(sp)
		if len(fields) == 0 || len(fields) > 2 {
			return glyphPaint{}, errMalformedVG
		}
		kind, col, alpha, err := parseSolidOrFGColor(fields[0])
		if err != nil {
			return glyphPaint{}, err
		}
		stops[i] = glyphGradStop{
			kind:  kind,
			color: col,
			alpha: alpha,
		}
		if len(fields) == 2 {
			anyHasOffset = true
			offStr := fields[1]
			var off float64
			if strings.HasSuffix(offStr, "%") {
				pct, err := parseFiniteFloat(strings.TrimSuffix(offStr, "%"))
				if err != nil {
					return glyphPaint{}, err
				}
				off = pct / 100.0
			} else {
				off, err = parseFiniteFloat(offStr)
				if err != nil {
					return glyphPaint{}, err
				}
			}
			if off < 0 {
				off = 0
			} else if off > 1 {
				off = 1
			}
			stops[i].offset = off
		} else {
			allHaveOffset = false
		}
	}

	if !anyHasOffset {
		if len(stops) == 1 {
			stops[0].offset = 0
		} else {
			for i := range stops {
				stops[i].offset = float64(i) / float64(len(stops)-1)
			}
		}
	} else if !allHaveOffset {
		for i := range stops {
			if len(strings.Fields(stopParts[i])) == 1 {
				if len(stops) == 1 {
					stops[i].offset = 0
				} else {
					stops[i].offset = float64(i) / float64(len(stops)-1)
				}
			}
		}
	}

	sort.SliceStable(stops, func(i, j int) bool {
		return stops[i].offset < stops[j].offset
	})

	if isLinear {
		return glyphPaint{
			kind:  paintLinearGrad,
			x1:    coords[0],
			y1:    coords[1],
			x2:    coords[2],
			y2:    coords[3],
			stops: stops,
		}, nil
	}

	if coords[2] < 0 {
		return glyphPaint{}, errMalformedVG
	}
	return glyphPaint{
		kind:  paintRadialGrad,
		x1:    coords[0],
		y1:    coords[1],
		x2:    coords[2],
		stops: stops,
	}, nil
}

// --- SVG 2 Path Parser ---
