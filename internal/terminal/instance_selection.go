package terminal

import (
	"gemtty/internal/vt"
	"strings"
)

func (inst *Instance) clampCell(col, row int) CellPos {
	if col < 0 {
		col = 0
	}
	if col >= inst.Cols && inst.Cols > 0 {
		col = inst.Cols - 1
	}
	if row < 0 {
		row = 0
	}
	if row >= inst.Rows && inst.Rows > 0 {
		row = inst.Rows - 1
	}
	return CellPos{Col: col, Row: row}
}

func (inst *Instance) viewRowToAbs(viewRow int) int {
	inst.VT.Lock()
	sbLen := inst.VT.ScrollbackRows()
	scrollOff := inst.VT.ScrollOffset()
	totalRows := inst.VT.TotalRows()
	inst.VT.Unlock()

	absRow := sbLen - scrollOff + viewRow
	if absRow < 0 {
		absRow = 0
	}
	if totalRows > 0 && absRow >= totalRows {
		absRow = totalRows - 1
	}
	return absRow
}

func (inst *Instance) StartSelection(col, row, clicks int) {
	pos := inst.clampCell(col, row)
	absRow := inst.viewRowToAbs(pos.Row)
	absPos := CellPos{Col: pos.Col, Row: absRow}
	switch {
	case clicks >= 3:
		inst.selection = Selection{
			Active:   true,
			Dragging: true,
			Mode:     SelectionLine,
			Anchor:   CellPos{Col: 0, Row: absRow},
			End:      CellPos{Col: max(0, inst.Cols-1), Row: absRow},
		}
	case clicks == 2:
		inst.VT.Lock()
		rowRunes := make([]rune, inst.Cols)
		for x := 0; x < inst.Cols; x++ {
			rowRunes[x] = inst.absCellLocked(x, absRow).Char
		}
		inst.VT.Unlock()
		sCol, eCol := WordBounds(rowRunes, pos.Col)
		inst.selection = Selection{
			Active:   true,
			Dragging: true,
			Mode:     SelectionWord,
			Anchor:   CellPos{Col: sCol, Row: absRow},
			End:      CellPos{Col: eCol, Row: absRow},
		}
	default:
		inst.selection = Selection{
			Active:   true,
			Dragging: true,
			Mode:     SelectionChar,
			Anchor:   absPos,
			End:      absPos,
		}
	}
}

func (inst *Instance) UpdateSelection(col, row int) {
	if !inst.selection.Active || !inst.selection.Dragging {
		return
	}
	pos := inst.clampCell(col, row)
	absPos := CellPos{Col: pos.Col, Row: inst.viewRowToAbs(pos.Row)}
	switch inst.selection.Mode {
	case SelectionLine:
		if absPos.Row >= inst.selection.Anchor.Row {
			inst.selection.Anchor.Col = 0
			inst.selection.End = CellPos{Col: max(0, inst.Cols-1), Row: absPos.Row}
		} else {
			inst.selection.Anchor.Col = max(0, inst.Cols-1)
			inst.selection.End = CellPos{Col: 0, Row: absPos.Row}
		}
	default:
		inst.selection.End = absPos
	}
}

func (inst *Instance) FinishSelection() {
	if !inst.selection.Active {
		return
	}
	inst.selection.Dragging = false
	if inst.selection.Mode == SelectionChar && inst.selection.Anchor == inst.selection.End {
		inst.selection.Clear()
	}
}

func (inst *Instance) ClearSelection() {
	inst.selection.Clear()
}

func (inst *Instance) HasSelection() bool {
	return inst.selection.HasSelection()
}

func (inst *Instance) SelectedText() string {
	if !inst.selection.HasSelection() {
		return ""
	}
	inst.VT.Lock()
	defer inst.VT.Unlock()
	totalRows := inst.VT.TotalRows()
	return inst.selection.ExtractText(inst.Cols, totalRows, func(col, absRow int) rune {
		return inst.absCellLocked(col, absRow).Char
	})
}

func (inst *Instance) ScrollLines(delta int) {
	inst.VT.Lock()
	defer inst.VT.Unlock()
	if inst.VT.Mode()&vt.ModeAltScreen != 0 {
		return
	}
	inst.VT.ScrollViewport(-delta)
}

func (inst *Instance) ResetScroll() {
	inst.VT.Lock()
	inst.VT.ScrollToBottom()
	inst.VT.Unlock()
}

func (inst *Instance) ScrollOffset() int {
	inst.VT.Lock()
	off := inst.VT.ScrollOffset()
	inst.VT.Unlock()
	return off
}

func (inst *Instance) ScrollbackLen() int {
	inst.VT.Lock()
	n := inst.VT.ScrollbackRows()
	inst.VT.Unlock()
	return n
}

func (inst *Instance) absCellLocked(x, absRow int) vt.Cell {
	row := inst.VT.ScrollbackRow(absRow)
	if x >= 0 && x < len(row) {
		return row[x]
	}
	return vt.Cell{Char: ' ', FG: vt.ColorDefaultFG, BG: vt.ColorDefaultBG}
}

func (inst *Instance) visibleCellLocked(x, y int) vt.Cell {
	return inst.VT.Cell(x, y)
}

func (inst *Instance) FindMatches(query string) []SearchMatch {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return nil
	}
	qRunes := []rune(q)
	qLen := len(qRunes)

	inst.VT.Lock()
	defer inst.VT.Unlock()

	totalRows := inst.VT.TotalRows()
	var matches []SearchMatch

	for absRow := 0; absRow < totalRows; absRow++ {
		cells := inst.VT.ScrollbackRow(absRow)
		rowRunes := make([]rune, len(cells))
		for i, c := range cells {
			ch := c.Char
			if ch == 0 {
				ch = ' '
			}
			rowRunes[i] = ch
		}

		lowerLine := strings.ToLower(string(rowRunes))
		lowerRunes := []rune(lowerLine)
		for i := 0; i+qLen <= len(lowerRunes); i++ {
			if string(lowerRunes[i:i+qLen]) == q {
				matches = append(matches, SearchMatch{
					AbsRow:   absRow,
					StartCol: i,
					EndCol:   i + qLen - 1,
				})
			}
		}
	}
	return matches
}

func (inst *Instance) SetSearchHighlights(matches []SearchMatch, currentIdx int) {
	inst.searchMatches = matches
	inst.searchCurrent = currentIdx
}

func (inst *Instance) ScrollToAbsRow(absRow int) {
	inst.VT.Lock()
	defer inst.VT.Unlock()
	sbLen := inst.VT.ScrollbackRows()
	totalRows := inst.VT.TotalRows()
	if absRow < 0 || absRow >= totalRows {
		return
	}
	targetOffset := sbLen - absRow + inst.Rows/2
	if targetOffset < 0 {
		targetOffset = 0
	}
	if targetOffset > sbLen {
		targetOffset = sbLen
	}
	curOffset := inst.VT.ScrollOffset()
	inst.VT.ScrollViewport(curOffset - targetOffset)
}

func (inst *Instance) URLAt(col, row int) (string, int, int) {
	if col < 0 || col >= inst.Cols || row < 0 || row >= inst.Rows {
		return "", 0, 0
	}
	inst.VT.Lock()
	cell := inst.visibleCellLocked(col, row)
	if cell.LinkID != 0 {
		uri := inst.VT.HyperlinkURILocked(cell.LinkID)
		if uri != "" {
			startCol := col
			for startCol > 0 && inst.visibleCellLocked(startCol-1, row).LinkID == cell.LinkID {
				startCol--
			}
			endCol := col
			for endCol+1 < inst.Cols && inst.visibleCellLocked(endCol+1, row).LinkID == cell.LinkID {
				endCol++
			}
			inst.VT.Unlock()
			return uri, startCol, endCol
		}
	}
	rowRunes := make([]rune, inst.Cols)
	for x := 0; x < inst.Cols; x++ {
		ch := inst.visibleCellLocked(x, row).Char
		if ch == 0 {
			ch = ' '
		}
		rowRunes[x] = ch
	}
	inst.VT.Unlock()
	return FindURLAt(rowRunes, col)
}

func (inst *Instance) SetHoverLink(row, startCol, endCol int) {
	inst.hoverLinkOn = true
	inst.hoverLinkRow = row
	inst.hoverLinkStart = startCol
	inst.hoverLinkEnd = endCol
}

func (inst *Instance) ClearHoverLink() {
	inst.hoverLinkOn = false
}
