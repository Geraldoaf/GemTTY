package terminal

import (
	"bytes"
	"fmt"
	"gemtty/internal/vt"
	"os"
	"strings"
)

func (inst *Instance) writeVT(data []byte) {
	if len(data) == 0 {
		return
	}

	// Fast path when no string terminator (BEL, ESC \, RIS) can occur in data.
	if !inst.lastByteWasEsc && bytes.IndexAny(data, "\x07\x1b") < 0 {
		inst.writeVTChunk(data)
		return
	}

	start := 0
	prevEsc := inst.lastByteWasEsc
	for i, b := range data {
		flush := b == 0x07 || (prevEsc && (b == '\\' || b == 'c'))
		prevEsc = b == 0x1b
		if flush {
			inst.lastByteWasEsc = prevEsc
			inst.writeVTChunk(data[start : i+1])
			start = i + 1
		}
	}
	inst.lastByteWasEsc = prevEsc
	if start < len(data) {
		inst.writeVTChunk(data[start:])
	}
}

func (inst *Instance) writeVTChunk(data []byte) {
	if len(data) == 0 {
		return
	}

	tailSrc := data
	if len(tailSrc) > 160 {
		tailSrc = tailSrc[len(tailSrc)-160:]
	}
	inst.promptTail += strings.ToLower(string(tailSrc))
	if len(inst.promptTail) > 160 {
		inst.promptTail = inst.promptTail[len(inst.promptTail)-160:]
	}
	if strings.Contains(inst.promptTail, "[sudo]") ||
		strings.Contains(inst.promptTail, "password:") ||
		strings.Contains(inst.promptTail, "password for") ||
		strings.Contains(inst.promptTail, "senha:") ||
		strings.Contains(inst.promptTail, "senha para") ||
		strings.Contains(inst.promptTail, "passphrase") ||
		strings.Contains(inst.promptTail, "frase secreta") {
		inst.passwordPrompt.Store(true)
	}

	inst.VT.Lock()
	altBefore := inst.VT.Mode()&vt.ModeAltScreen != 0
	_, termRows := inst.VT.Size()
	inst.VT.Unlock()

	if !inst.imgMgr.hasImages(altBefore) {
		_, _ = inst.VT.Write(data)
		inst.VT.Lock()
		altAfter := inst.VT.Mode()&vt.ModeAltScreen != 0
		inst.VT.Unlock()
		if altBefore && !altAfter {
			inst.imgMgr.clearScreen(true)
		}
		return
	}

	pos := 0
	for pos < len(data) {
		idx := bytes.IndexAny(data[pos:], "\n\x1b")
		if idx < 0 {
			_, _ = inst.VT.Write(data[pos:])
			break
		}
		if idx > 0 {
			_, _ = inst.VT.Write(data[pos : pos+idx])
			pos += idx
		}

		if data[pos] == '\n' {
			inst.VT.Lock()
			_, beforeY := inst.VT.Cursor()
			altNow := inst.VT.Mode()&vt.ModeAltScreen != 0
			_, termRows = inst.VT.Size()
			inst.VT.Unlock()

			_, _ = inst.VT.Write([]byte{'\n'})

			inst.VT.Lock()
			_, afterY := inst.VT.Cursor()
			inst.VT.Unlock()

			if beforeY >= termRows-1 && afterY >= termRows-1 {
				inst.imgMgr.scrollUp(altNow, 1)
			}
			pos++
			continue
		}

		// data[pos] == 0x1b (ESC)
		if pos+1 >= len(data) {
			_, _ = inst.VT.Write(data[pos : pos+1])
			pos++
			continue
		}

		next := data[pos+1]
		if next == 'c' {
			_, _ = inst.VT.Write(data[pos : pos+2])
			inst.VT.Lock()
			altNow := inst.VT.Mode()&vt.ModeAltScreen != 0
			inst.VT.Unlock()
			inst.imgMgr.clearScreen(altNow)
			pos += 2
			continue
		}

		if next == '[' {
			end := pos + 2
			for end < len(data) {
				b := data[end]
				end++
				if b >= 0x40 && b <= 0x7E {
					break
				}
			}
			seq := data[pos:end]
			_, _ = inst.VT.Write(seq)

			final := seq[len(seq)-1]
			if final == 'J' {
				params := string(seq[2 : len(seq)-1])
				inst.VT.Lock()
				_, curY := inst.VT.Cursor()
				altNow := inst.VT.Mode()&vt.ModeAltScreen != 0
				inst.VT.Unlock()

				switch params {
				case "", "0":
					inst.imgMgr.eraseBelow(altNow, curY)
				case "1":
					inst.imgMgr.eraseAbove(altNow, curY)
				case "2", "3":
					inst.imgMgr.clearScreen(altNow)
				}
			}
			pos = end
			continue
		}

		_, _ = inst.VT.Write(data[pos : pos+2])
		pos += 2
	}

	inst.VT.Lock()
	altAfter := inst.VT.Mode()&vt.ModeAltScreen != 0
	inst.VT.Unlock()
	if altBefore && !altAfter {
		inst.imgMgr.clearScreen(true)
	}
}

func readCommandPayload(cmd imageCommand) ([]byte, bool) {
	decoded, err := decodeBase64Payload(cmd.Base64Data)
	if err != nil || len(decoded) == 0 {
		return nil, false
	}

	var payload []byte
	if cmd.Protocol == protoKitty {
		switch cmd.Transmission {
		case 0, 'd':
			payload = decoded
		case 'f', 't':
			path := strings.TrimRight(string(decoded), "\x00")
			if path == "" {
				return nil, false
			}
			info, err := os.Stat(path)
			if err != nil || !info.Mode().IsRegular() || info.Size() <= 0 || info.Size() > maxImagePayloadBytes {
				return nil, false
			}
			data, err := os.ReadFile(path)
			if cmd.Transmission == 't' {
				_ = os.Remove(path)
			}
			if err != nil || len(data) == 0 {
				return nil, false
			}
			payload = data
		default:
			return nil, false
		}

		if cmd.Compression == 'z' {
			decompressed, err := decompressZlib(payload)
			if err != nil || len(decompressed) == 0 {
				return nil, false
			}
			payload = decompressed
		}
	} else {
		payload = decoded
	}

	return payload, true
}

func (inst *Instance) handleImageCommand(cmd imageCommand) {
	if cmd.Protocol == protoKitty && cmd.Action == 'q' {
		if (cmd.Quiet == 0 || cmd.Quiet == 1) && inst.Session != nil {
			_, _ = inst.Session.Write([]byte(fmt.Sprintf("\x1b_Gi=%d;OK\x1b\\", cmd.ImageID)))
		}
		return
	}

	if cmd.Protocol == protoKitty && cmd.Action == 'd' {
		switch cmd.DeleteTarget {
		case 0, 'a', 'A':
			inst.imgMgr.deleteByKittyID(0)
		case 'i', 'I':
			if cmd.PlacementID > 0 {
				inst.imgMgr.deleteByPlacement(cmd.ImageID, cmd.PlacementID, cmd.DeleteTarget == 'I')
			} else {
				inst.imgMgr.deleteByKittyID(cmd.ImageID)
			}
		case 'p', 'P':
			inst.imgMgr.deleteByPlacement(cmd.ImageID, cmd.PlacementID, cmd.DeleteTarget == 'P')
		case 'c', 'C':
			inst.VT.Lock()
			curX, curY := inst.VT.Cursor()
			altScreen := inst.VT.Mode()&vt.ModeAltScreen != 0
			inst.VT.Unlock()
			inst.imgMgr.deleteAtCursor(altScreen, curX, curY, cmd.DeleteTarget == 'C')
		default:
			inst.imgMgr.deleteByKittyID(0)
		}
		return
	}

	var raw []byte
	var srcW, srcH int

	if cmd.Protocol == protoKitty && cmd.Action == 'p' {
		asset, ok := inst.imgMgr.getAsset(cmd.ImageID)
		if !ok {
			return
		}
		raw = asset.raw
		cmd.Format = asset.format
		srcW = asset.srcW
		srcH = asset.srcH
	} else {
		payload, ok := readCommandPayload(cmd)
		if !ok {
			return
		}
		w, h, ok := probeImageDimensions(payload, cmd)
		if !ok {
			return
		}
		raw = payload
		srcW = w
		srcH = h

		if cmd.Protocol == protoKitty && cmd.ImageID > 0 {
			inst.imgMgr.saveAsset(cmd.ImageID, transmittedAsset{
				raw:    raw,
				format: cmd.Format,
				srcW:   srcW,
				srcH:   srcH,
			})
		}

		if cmd.Protocol == protoKitty && cmd.Action == 't' {
			if cmd.Quiet == 0 && cmd.ImageID > 0 && inst.Session != nil {
				_, _ = inst.Session.Write([]byte(fmt.Sprintf("\x1b_Gi=%d;OK\x1b\\", cmd.ImageID)))
			}
			return
		}
	}

	if _, _, ok := effectiveCropDims(cmd, srcW, srcH); !ok {
		return
	}

	inst.VT.Lock()
	curX, curY := inst.VT.Cursor()
	altScreen := inst.VT.Mode()&vt.ModeAltScreen != 0
	termCols, termRows := inst.VT.Size()
	inst.VT.Unlock()

	cellW := int(inst.charW.Load())
	cellH := int(inst.charH.Load())

	hRows, moveCursor := inst.imgMgr.addPlacement(
		cmd, raw, srcW, srcH,
		curX, curY,
		termCols, termRows,
		cellW, cellH,
		altScreen,
	)

	if moveCursor && hRows > 0 {
		inst.writeVT(bytes.Repeat([]byte("\r\n"), hRows))
	}

	if cmd.Protocol == protoKitty && cmd.Quiet == 0 && cmd.ImageID > 0 && inst.Session != nil {
		_, _ = inst.Session.Write([]byte(fmt.Sprintf("\x1b_Gi=%d;OK\x1b\\", cmd.ImageID)))
	}
}
