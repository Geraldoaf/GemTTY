package terminal

import (
	"gemtty/internal/vt"

	rl "gemtty/internal/gfx"
)

func (inst *Instance) Draw(fonts FontSet, fontSize, charWidth, charHeight int, offsetX, offsetY float32) {
	inst.SetCellSize(charWidth, charHeight)
	inst.imgMgr.syncAndUpload()
	if inst.glyphMgr != nil {
		inst.glyphMgr.syncAndUnload()
	}

	inst.VT.Lock()
	altScreen := inst.VT.Mode()&vt.ModeAltScreen != 0
	termRows := inst.Rows

	// Imagens com z < 0 ficam atrás do texto
	inst.imgMgr.drawLayer(altScreen, true, termRows, charWidth, charHeight, offsetX, offsetY)

	if cap(inst.rowBuf) < inst.Cols {
		inst.rowBuf = make([]resolvedCell, inst.Cols)
	}
	row := inst.rowBuf[:inst.Cols]

	for y := 0; y < inst.Rows; y++ {
		posY := offsetY + float32(y*charHeight)
		posYInt := int32(posY)

		bgStart := 0
		activeBG := DefaultBGColor

		for x := 0; x < inst.Cols; x++ {
			cell := inst.visibleCellLocked(x, y)
			fgColor := cell.FG
			if cell.Attr&vt.AttrBold != 0 && fgColor.IsIndexed() && fgColor.Index() < 8 {
				fgColor = vt.ColorIndexed(fgColor.Index() + 8)
			}
			fg := vtColorToRaylib(fgColor, false)
			bg := vtColorToRaylib(cell.BG, true)
			if cell.Attr&vt.AttrReverse != 0 {
				fg, bg = bg, fg
			}
			if cell.Attr&vt.AttrDim != 0 {
				fg.A = uint8(float32(fg.A) * 0.6)
			}

			ch := cell.Char
			if ch == 0 || cell.Attr&vt.AttrWideContinuation != 0 || cell.Attr&vt.AttrHidden != 0 {
				ch = ' '
			}

			ulStyle := cell.UnderlineStyle
			if ulStyle == 0 && cell.Attr&vt.AttrUnderline != 0 {
				ulStyle = 1
			}
			var ulColor rl.Color
			if cell.HasUnderlineColor {
				ulColor = vtColorToRaylib(cell.UnderlineColor, false)
			}
			row[x] = resolvedCell{
				ch:                ch,
				grapheme:          cell.Grapheme,
				fg:                fg,
				bg:                bg,
				underline:         ulStyle > 0,
				underlineStyle:    ulStyle,
				underlineColor:    ulColor,
				hasUnderlineColor: cell.HasUnderlineColor,
				strikethrough:     cell.Attr&vt.AttrStrikethrough != 0,
				bold:              cell.Attr&vt.AttrBold != 0,
				italic:            cell.Attr&vt.AttrItalic != 0,
				wide:              cell.Attr&vt.AttrWide != 0,
			}

			if bg != activeBG {
				if activeBG != DefaultBGColor && x > bgStart {
					rl.DrawRectangle(
						int32(offsetX)+int32(bgStart*charWidth),
						posYInt,
						int32((x-bgStart)*charWidth),
						int32(charHeight),
						activeBG,
					)
				}
				bgStart = x
				activeBG = bg
			}
		}
		if activeBG != DefaultBGColor && inst.Cols > bgStart {
			rl.DrawRectangle(
				int32(offsetX)+int32(bgStart*charWidth),
				posYInt,
				int32((inst.Cols-bgStart)*charWidth),
				int32(charHeight),
				activeBG,
			)
		}

		x := 0
		for x < inst.Cols {
			fg := row[x].fg
			bold := row[x].bold
			italic := row[x].italic
			face, faceGlyphs, fauxBold := fonts.SelectWithGlyphs(bold, italic)
			startX := x
			inst.lineBuilder.Reset()
			hasFontGlyphs := false

			ulStart := -1
			for x < inst.Cols && row[x].fg == fg && row[x].bold == bold && row[x].italic == italic {
				ch := row[x].ch
				if row[x].grapheme != "" {
					drawFont := face
					if fb, ok := fonts.FindFallback(ch); ok {
						drawFont = fb
					}
					rl.DrawTextEx(drawFont, row[x].grapheme, rl.NewVector2(offsetX+float32(x*charWidth), posY), float32(fontSize), 0, fg)
					inst.lineBuilder.WriteByte(' ')
				} else if isGlyphCodepoint(ch) && inst.glyphMgr != nil {
					if entry, ok := inst.glyphMgr.lookup(ch); ok {
						spanCols := 1
						if entry.width == 2 && x+1 < inst.Cols {
							nextCell := inst.visibleCellLocked(x+1, y)
							if (nextCell.Char == 0 || nextCell.Char == ' ') && nextCell.Attr&vt.AttrHidden == 0 {
								spanCols = 2
							}
						}
						if tex, texOK := inst.glyphMgr.getOrCreateTexture(ch, spanCols*charWidth, charHeight, fg); texOK {
							src := rl.NewRectangle(0, 0, float32(tex.Width), float32(tex.Height))
							dest := rl.NewRectangle(offsetX+float32(x*charWidth), posY, float32(spanCols*charWidth), float32(charHeight))
							rl.DrawTexturePro(tex, src, dest, rl.Vector2{}, 0, rl.White)
						}
						inst.lineBuilder.WriteByte(' ')
					} else {
						if ch != ' ' {
							hasFontGlyphs = true
						}
						inst.lineBuilder.WriteRune(ch)
					}
				} else if isProceduralGlyph(ch) {
					drawProceduralGlyph(ch, offsetX+float32(x*charWidth), posY, charWidth, charHeight, fg)
					inst.lineBuilder.WriteByte(' ')
				} else if ch != ' ' && (ch > 127 || row[x].wide || !fonts.HasGlyph(faceGlyphs, ch)) {
					drawFont := face
					if fb, ok := fonts.FindFallback(ch); ok {
						drawFont = fb
					}
					rl.DrawTextCodepoint(drawFont, ch, rl.NewVector2(offsetX+float32(x*charWidth), posY), float32(fontSize), fg)
					if bold && fauxBold {
						rl.DrawTextCodepoint(drawFont, ch, rl.NewVector2(offsetX+float32(x*charWidth)+1, posY), float32(fontSize), fg)
					}
					inst.lineBuilder.WriteByte(' ')
				} else {
					if ch != ' ' {
						hasFontGlyphs = true
					}
					inst.lineBuilder.WriteRune(ch)
				}

				if row[x].underline {
					ulCol := fg
					if row[x].hasUnderlineColor {
						ulCol = row[x].underlineColor
					}
					drawCellUnderline(int32(offsetX)+int32(x*charWidth), posYInt, int32(charWidth), int32(charHeight), row[x].underlineStyle, ulCol)
				}
				x++
			}
			_ = ulStart

			if hasFontGlyphs {
				pos := rl.NewVector2(offsetX+float32(startX*charWidth), posY)
				rl.DrawTextEx(face, inst.lineBuilder.String(), pos, float32(fontSize), 0, fg)
				if bold && fauxBold {
					rl.DrawTextEx(face, inst.lineBuilder.String(), rl.NewVector2(pos.X+1, pos.Y), float32(fontSize), 0, fg)
				}
			}

			strikeStart := -1
			for sx := startX; sx < x; sx++ {
				if row[sx].strikethrough {
					if strikeStart == -1 {
						strikeStart = sx
					}
				} else if strikeStart != -1 {
					rl.DrawRectangle(
						int32(offsetX)+int32(strikeStart*charWidth),
						posYInt+int32(charHeight/2),
						int32((sx-strikeStart)*charWidth),
						1,
						fg,
					)
					strikeStart = -1
				}
			}
			if strikeStart != -1 {
				rl.DrawRectangle(
					int32(offsetX)+int32(strikeStart*charWidth),
					posYInt+int32(charHeight/2),
					int32((x-strikeStart)*charWidth),
					1,
					fg,
				)
			}
		}

		if len(inst.searchMatches) > 0 {
			absRow := inst.VT.ScrollbackRows() - inst.VT.ScrollOffset() + y
			for idx, m := range inst.searchMatches {
				if m.AbsRow != absRow {
					continue
				}
				c0 := max(0, m.StartCol)
				c1 := min(inst.Cols-1, m.EndCol)
				if c1 >= c0 {
					col := rl.NewColor(229, 192, 123, 95)
					if idx == inst.searchCurrent {
						col = rl.NewColor(224, 108, 117, 150)
					}
					rl.DrawRectangle(
						int32(offsetX)+int32(c0*charWidth),
						posYInt,
						int32((c1-c0+1)*charWidth),
						int32(charHeight),
						col,
					)
				}
			}
		}

		if inst.hoverLinkOn && inst.hoverLinkRow == y {
			c0 := max(0, inst.hoverLinkStart)
			c1 := min(inst.Cols-1, inst.hoverLinkEnd)
			if c1 >= c0 {
				rl.DrawRectangle(
					int32(offsetX)+int32(c0*charWidth),
					posYInt+int32(charHeight)-2,
					int32((c1-c0+1)*charWidth),
					1,
					rl.NewColor(97, 175, 239, 255),
				)
			}
		}

		if inst.selection.HasSelection() {
			absRow := inst.VT.ScrollbackRows() - inst.VT.ScrollOffset() + y
			selStart := -1
			for x := 0; x < inst.Cols; x++ {
				if inst.selection.Contains(x, absRow) {
					if selStart == -1 {
						selStart = x
					}
				} else if selStart != -1 {
					rl.DrawRectangle(
						int32(offsetX)+int32(selStart*charWidth),
						posYInt,
						int32((x-selStart)*charWidth),
						int32(charHeight),
						SelectionColor,
					)
					selStart = -1
				}
			}
			if selStart != -1 {
				rl.DrawRectangle(
					int32(offsetX)+int32(selStart*charWidth),
					posYInt,
					int32((inst.Cols-selStart)*charWidth),
					int32(charHeight),
					rl.NewColor(97, 175, 239, 100),
				)
			}
		}
	}

	cursorVisible := inst.VT.CursorVisible()
	curX, curY := inst.VT.Cursor()
	scrollOff := inst.VT.ScrollOffset()
	sbLen := inst.VT.ScrollbackRows()
	inst.VT.Unlock()

	// Imagens com z >= 0 ficam na camada frontal
	inst.imgMgr.drawLayer(altScreen, false, termRows, charWidth, charHeight, offsetX, offsetY)

	if cursorVisible && scrollOff == 0 {
		drawCursor := true
		if inst.cursorCfg.Focused && inst.cursorCfg.Blink {
			if int(rl.GetTime()*1000/530)%2 == 1 {
				drawCursor = false
			}
		}
		if drawCursor {
			cursorX := int32(offsetX) + int32(curX*charWidth)
			cursorY := int32(offsetY) + int32(curY*charHeight)
			cursorColor := CursorColor
			if !inst.cursorCfg.Focused {
				rl.DrawRectangleLines(cursorX, cursorY, int32(charWidth), int32(charHeight), cursorColor)
			} else {
				switch inst.cursorCfg.Style {
				case "bar":
					rl.DrawRectangle(cursorX, cursorY, 2, int32(charHeight), cursorColor)
				case "underline":
					rl.DrawRectangle(cursorX, cursorY+int32(charHeight)-2, int32(charWidth), 2, cursorColor)
				default:
					rl.DrawRectangle(cursorX, cursorY, int32(charWidth), int32(charHeight), cursorColor)
				}
			}
		}
	}

	if scrollOff > 0 && sbLen > 0 {
		totalH := float32(inst.Rows * charHeight)
		sbLenF := float32(sbLen)
		totalLines := sbLenF + float32(inst.Rows)
		thumbH := totalH * (float32(inst.Rows) / totalLines)
		if thumbH < 18 {
			thumbH = 18
		}
		ratio := 1.0 - (float32(scrollOff) / sbLenF)
		thumbY := offsetY + ratio*(totalH-thumbH)
		thumbX := offsetX + float32(inst.Cols*charWidth) - 4
		rl.DrawRectangleRounded(rl.NewRectangle(thumbX, thumbY, 3, thumbH), 0.5, 4, rl.NewColor(171, 178, 191, 140))
	}
}

func drawCellUnderline(x, y, w, h int32, style uint8, col rl.Color) {
	baseY := y + h - 2
	switch style {
	case 2: // double
		rl.DrawRectangle(x, baseY-1, w, 1, col)
		rl.DrawRectangle(x, baseY+1, w, 1, col)
	case 3: // curly (undercurl)
		for dx := int32(0); dx < w; dx += 2 {
			segW := int32(2)
			if dx+segW > w {
				segW = w - dx
			}
			wy := baseY
			if (dx/2)%2 == 1 {
				wy = baseY + 1
			}
			rl.DrawRectangle(x+dx, wy, segW, 1, col)
		}
	case 4: // dotted
		for dx := int32(0); dx < w; dx += 2 {
			rl.DrawRectangle(x+dx, baseY, 1, 1, col)
		}
	case 5: // dashed
		for dx := int32(0); dx < w; dx += 5 {
			segW := int32(3)
			if dx+segW > w {
				segW = w - dx
			}
			rl.DrawRectangle(x+dx, baseY, segW, 1, col)
		}
	default: // single
		rl.DrawRectangle(x, baseY, w, 1, col)
	}
}
