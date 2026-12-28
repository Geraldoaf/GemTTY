package terminal

import (
	"bytes"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

func (m *glyphManager) handleAPC(body []byte, replyFn func([]byte)) {
	if !bytes.HasPrefix(body, []byte("25a1;")) {
		return
	}
	rest := string(body[len("25a1;"):])
	verb := rest
	tail := ""
	hasTail := false
	if idx := strings.IndexByte(rest, ';'); idx >= 0 {
		verb = rest[:idx]
		tail = rest[idx+1:]
		hasTail = true
	}

	send := func(s string) {
		if replyFn != nil && s != "" {
			replyFn([]byte(s))
		}
	}

	switch verb {
	case "s":
		send("\x1b_25a1;s;fmt=vg\x1b\\")
	case "q":
		send(m.handleQuery(tail, hasTail))
	case "r":
		send(m.handleRegister(tail, hasTail))
	case "c":
		send(m.handleClear(tail, hasTail))
	default:
		if verb != "" {
			send(fmt.Sprintf("\x1b_25a1;%s;status=1;reason=unsupported\x1b\\", verb))
		}
	}
}

func parseHexCodepoint(s string) (rune, bool) {
	if s == "" {
		return 0, false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		isHex := (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
		if !isHex {
			return 0, false
		}
	}
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil || v > 0x10FFFF {
		return 0, false
	}
	return rune(v), true
}

func (m *glyphManager) handleQuery(tail string, hasTail bool) string {
	if !hasTail || tail == "" {
		return "\x1b_25a1;q;status=1;reason=malformed_query\x1b\\"
	}
	var cpStr string
	hasCP := false
	hasGrapheme := false
	for _, field := range strings.Split(tail, ";") {
		if field == "" {
			return "\x1b_25a1;q;status=1;reason=malformed_query\x1b\\"
		}
		k, v, ok := strings.Cut(field, "=")
		if !ok {
			return "\x1b_25a1;q;status=1;reason=malformed_query\x1b\\"
		}
		switch k {
		case "cp":
			cpStr = v
			hasCP = true
		case "grapheme":
			hasGrapheme = true
		default:
			return "\x1b_25a1;q;status=1;reason=malformed_query\x1b\\"
		}
	}
	if hasGrapheme {
		return "\x1b_25a1;q;status=1;reason=unsupported\x1b\\"
	}
	if !hasCP {
		return "\x1b_25a1;q;status=1;reason=malformed_query\x1b\\"
	}
	cp, ok := parseHexCodepoint(cpStr)
	if !ok {
		return "\x1b_25a1;q;status=1;reason=malformed_query\x1b\\"
	}
	if _, registered := m.lookup(cp); registered {
		return fmt.Sprintf("\x1b_25a1;q;cp=%x;status=glossary\x1b\\", cp)
	}
	return fmt.Sprintf("\x1b_25a1;q;cp=%x;status=\x1b\\", cp)
}

func isRegisterHeaderField(field string) bool {
	if strings.ContainsAny(field, ":|") {
		return false
	}
	k, _, ok := strings.Cut(field, "=")
	if !ok {
		return false
	}
	switch k {
	case "cp", "fmt", "vb", "fit", "align", "width", "reply":
		return true
	default:
		return false
	}
}

func formatReply(verb string, hasCP bool, cp rune, replyMode int, errReason string) string {
	if replyMode == 0 {
		return ""
	}
	if errReason == "" {
		if replyMode != 2 {
			return ""
		}
		if hasCP {
			return fmt.Sprintf("\x1b_25a1;%s;cp=%x;status=0\x1b\\", verb, cp)
		}
		return fmt.Sprintf("\x1b_25a1;%s;status=0\x1b\\", verb)
	}
	if hasCP {
		return fmt.Sprintf("\x1b_25a1;%s;cp=%x;status=1;reason=%s\x1b\\", verb, cp, errReason)
	}
	return fmt.Sprintf("\x1b_25a1;%s;status=1;reason=%s\x1b\\", verb, errReason)
}

func parseReplyMode(v string) (int, bool) {
	switch v {
	case "0":
		return 0, true
	case "1":
		return 1, true
	case "2":
		return 2, true
	default:
		return 1, false
	}
}

func (m *glyphManager) handleRegister(tail string, hasTail bool) string {
	if !hasTail || tail == "" {
		return formatReply("r", false, 0, 1, "malformed_payload")
	}

	parts := strings.Split(tail, ";")
	var headerParts []string
	var payload string
	if len(parts) > 0 && isRegisterHeaderField(parts[len(parts)-1]) {
		headerParts = parts
	} else {
		headerParts = parts[:len(parts)-1]
		payload = parts[len(parts)-1]
	}

	replyMode := 1
	badReply := false
	cpStr := ""
	hasCPField := false
	fmtVal := ""
	vb := glyphViewBox{x: 0, y: 0, w: 1, h: 1}
	badVB := false
	fit := fitContain
	badFit := false
	alignX, alignY := 0.5, 0.5
	badAlign := false
	width := 1
	badWidth := false

	for _, field := range headerParts {
		if field == "" {
			return formatReply("r", false, 0, replyMode, "malformed_payload")
		}
		k, v, ok := strings.Cut(field, "=")
		if !ok {
			return formatReply("r", false, 0, replyMode, "malformed_payload")
		}
		switch k {
		case "cp":
			cpStr = v
			hasCPField = true
		case "fmt":
			fmtVal = v
		case "vb":
			parsedVB, err := parseViewBox(v)
			if err != nil {
				badVB = true
			} else {
				vb = parsedVB
			}
		case "fit":
			switch v {
			case "contain":
				fit = fitContain
			case "cover":
				fit = fitCover
			case "stretch":
				fit = fitStretch
			default:
				badFit = true
			}
		case "align":
			ax, ay, err := parseAlign(v)
			if err != nil {
				badAlign = true
			} else {
				alignX, alignY = ax, ay
			}
		case "width":
			switch v {
			case "1":
				width = 1
			case "2":
				width = 2
			default:
				badWidth = true
			}
		case "reply":
			rm, ok := parseReplyMode(v)
			if !ok {
				badReply = true
			} else {
				replyMode = rm
			}
		default:
			return formatReply("r", false, 0, replyMode, "malformed_payload")
		}
	}

	if badReply {
		return formatReply("r", false, 0, 1, "malformed_payload")
	}

	var cp rune
	hasValidCP := false
	if !hasCPField {
		return formatReply("r", false, 0, replyMode, "malformed_payload")
	}
	parsedCP, ok := parseHexCodepoint(cpStr)
	if !ok {
		return formatReply("r", false, 0, replyMode, "malformed_payload")
	}
	cp = parsedCP
	hasValidCP = true

	if !isGlyphCodepoint(cp) {
		return formatReply("r", hasValidCP, cp, replyMode, "out_of_namespace")
	}

	if fmtVal != "" && fmtVal != "vg" {
		return formatReply("r", true, cp, replyMode, "unsupported_format")
	}

	if badVB || badFit || badAlign || badWidth {
		return formatReply("r", true, cp, replyMode, "malformed_payload")
	}

	if len(payload) > maxGlyphPayloadBytes {
		return formatReply("r", true, cp, replyMode, "outline_too_large")
	}
	if strings.TrimSpace(payload) == "" {
		return formatReply("r", true, cp, replyMode, "malformed_payload")
	}

	layers, usesFG, err := parseVG(payload)
	if err != nil {
		if errors.Is(err, errOutlineTooLarge) {
			return formatReply("r", true, cp, replyMode, "outline_too_large")
		}
		return formatReply("r", true, cp, replyMode, "malformed_payload")
	}

	m.mu.Lock()
	m.nextGen++
	idx := cp - glyphNamespaceStart
	if prev := m.slots[idx]; prev != nil {
		m.evictGenLocked(prev.gen)
	}
	m.slots[idx] = &glyphEntry{
		gen:    m.nextGen,
		vb:     vb,
		fit:    fit,
		alignX: alignX,
		alignY: alignY,
		width:  width,
		layers: layers,
		usesFG: usesFG,
	}
	m.mu.Unlock()

	return formatReply("r", true, cp, replyMode, "")
}

func (m *glyphManager) handleClear(tail string, hasTail bool) string {
	replyMode := 1
	badReply := false
	hasCP := false
	cpStr := ""

	if hasTail && tail != "" {
		for _, field := range strings.Split(tail, ";") {
			if field == "" {
				return formatReply("c", false, 0, replyMode, "malformed_payload")
			}
			k, v, ok := strings.Cut(field, "=")
			if !ok {
				return formatReply("c", false, 0, replyMode, "malformed_payload")
			}
			switch k {
			case "cp":
				cpStr = v
				hasCP = true
			case "reply":
				rm, ok := parseReplyMode(v)
				if !ok {
					badReply = true
				} else {
					replyMode = rm
				}
			default:
				return formatReply("c", false, 0, replyMode, "malformed_payload")
			}
		}
	}

	if badReply {
		return formatReply("c", false, 0, 1, "malformed_payload")
	}

	if hasCP {
		cp, ok := parseHexCodepoint(cpStr)
		if !ok {
			return formatReply("c", false, 0, replyMode, "malformed_payload")
		}
		if !isGlyphCodepoint(cp) {
			return formatReply("c", true, cp, replyMode, "out_of_namespace")
		}
		m.mu.Lock()
		idx := cp - glyphNamespaceStart
		if prev := m.slots[idx]; prev != nil {
			m.evictGenLocked(prev.gen)
			m.slots[idx] = nil
		}
		m.mu.Unlock()
		return formatReply("c", true, cp, replyMode, "")
	}

	m.Clear()
	return formatReply("c", false, 0, replyMode, "")
}

func parseFiniteFloat(s string) (float64, error) {
	v, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, errMalformedVG
	}
	return v, nil
}

func parseViewBox(s string) (glyphViewBox, error) {
	parts := strings.Split(s, ",")
	if len(parts) != 4 {
		return glyphViewBox{}, errMalformedVG
	}
	var vals [4]float64
	for i, p := range parts {
		v, err := parseFiniteFloat(p)
		if err != nil {
			return glyphViewBox{}, err
		}
		vals[i] = v
	}
	if vals[2] <= 0 || vals[3] <= 0 {
		return glyphViewBox{}, errMalformedVG
	}
	return glyphViewBox{x: vals[0], y: vals[1], w: vals[2], h: vals[3]}, nil
}

func parseAlign(s string) (float64, float64, error) {
	parts := strings.Split(s, ",")
	if len(parts) != 2 {
		return 0, 0, errMalformedVG
	}
	ax, err := parseFiniteFloat(parts[0])
	if err != nil || ax < 0 || ax > 1 {
		return 0, 0, errMalformedVG
	}
	ay, err := parseFiniteFloat(parts[1])
	if err != nil || ay < 0 || ay > 1 {
		return 0, 0, errMalformedVG
	}
	return ax, ay, nil
}
