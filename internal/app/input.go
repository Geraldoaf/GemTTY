package app

import (
	"gemtty/internal/layout"
	"gemtty/internal/terminal"
	"gemtty/internal/ui"
	"os/exec"
	"strings"
	"time"
	"unicode/utf8"

	rl "gemtty/internal/gfx"
)

func (app *App) copySelection(inst *terminal.Instance) bool {
	if inst == nil {
		return false
	}
	text := inst.SelectedText()
	if text == "" {
		return false
	}
	rl.SetClipboardText(text)
	app.showToast("Copiado")
	return true
}

func (app *App) mouseToCell(paneRect rl.Rectangle, mouse rl.Vector2) (int, int) {
	col := int((mouse.X - (paneRect.X + 10)) / float32(app.charWidth))
	row := int((mouse.Y - (paneRect.Y + 6)) / float32(app.charHeight))
	return col, row
}

func (app *App) handlePaneMouseInteraction() bool {
	if sb, ok := app.sessionUI.(*ui.Sidebar); ok {
		if _, dragging := sb.DraggingPane(); dragging {
			return false
		}
	}
	group := app.activeGroup()
	mouse := rl.GetMousePosition()
	termBounds := app.terminalBounds()

	if app.mouse.draggingSplit != nil {
		return app.handleSplitDrag(group, termBounds, mouse)
	}

	var panes []layout.PaneBounds
	var gaps []layout.SplitGap
	if group != nil {
		panes, gaps = group.computeLayout(termBounds, app.cfg.PaneGap, app.activePaneID)
	} else if app.activePaneID != 0 {
		panes = []layout.PaneBounds{{PaneID: app.activePaneID, Rect: termBounds}}
	}

	if app.mouse.selectingPaneID != 0 {
		return app.handleActiveSelection(panes, mouse)
	}

	app.updateMouseCursor(panes, termBounds, mouse)

	ctrlHeld := rl.IsKeyDown(rl.KeyLeftControl) || rl.IsKeyDown(rl.KeyRightControl)
	shiftHeld := rl.IsKeyDown(rl.KeyLeftShift) || rl.IsKeyDown(rl.KeyRightShift)

	if app.mouse.mouseReportPaneID != 0 {
		pane := app.paneByID[app.mouse.mouseReportPaneID]
		if pane != nil && pane.instance != nil && pane.instance.MouseReporting() {
			for _, p := range panes {
				if p.PaneID == app.mouse.mouseReportPaneID {
					col, row := app.mouseToCell(p.Rect, mouse)
					if rl.IsMouseButtonReleased(rl.MouseLeftButton) || rl.IsMouseButtonReleased(rl.MouseMiddleButton) || rl.IsMouseButtonReleased(rl.MouseRightButton) {
						pane.instance.SendMouseSGR(app.mouse.mouseReportBtn, col, row, true)
						app.mouse.mouseReportPaneID = 0
						return true
					}
					return true
				}
			}
		}
		app.mouse.mouseReportPaneID = 0
	}

	if app.handleMouseWheel(panes, termBounds, mouse, shiftHeld) {
		return true
	}
	app.updateHoverLinks(panes, termBounds, mouse, ctrlHeld, shiftHeld)

	if !rl.IsMouseButtonPressed(rl.MouseLeftButton) && !rl.IsMouseButtonPressed(rl.MouseMiddleButton) && !rl.IsMouseButtonPressed(rl.MouseRightButton) {
		return false
	}
	if !rl.CheckCollisionPointRec(mouse, termBounds) {
		return false
	}

	if group != nil && group.tiled && !group.zoomed && rl.IsMouseButtonPressed(rl.MouseLeftButton) {
		for _, gap := range gaps {
			if rl.CheckCollisionPointRec(mouse, gap.Rect) {
				app.mouse.draggingSplit = gap.Node
				return true
			}
		}
	}

	return app.handlePaneClick(panes, mouse, ctrlHeld, shiftHeld)
}

func (app *App) handleSplitDrag(group *groupState, termBounds rl.Rectangle, mouse rl.Vector2) bool {
	if group == nil || !group.tiled || group.zoomed || group.root == nil || group.root.IsLeaf() {
		app.mouse.draggingSplit = nil
		return false
	}
	if rl.IsMouseButtonDown(rl.MouseLeftButton) {
		splitArea, found := layout.FindSplitArea(group.root, app.mouse.draggingSplit, termBounds, app.cfg.PaneGap)
		if found && layout.SetSplitRatioFromPointer(layout.SplitGap{Node: app.mouse.draggingSplit, Axis: app.mouse.draggingSplit.Axis}, splitArea, mouse) {
			app.resizeAllPanes()
		}
		return true
	}
	app.mouse.draggingSplit = nil
	return false
}

func (app *App) handleActiveSelection(panes []layout.PaneBounds, mouse rl.Vector2) bool {
	pane := app.paneByID[app.mouse.selectingPaneID]
	if pane == nil || pane.instance == nil {
		app.mouse.selectingPaneID = 0
		return false
	}
	if rl.IsMouseButtonDown(rl.MouseLeftButton) {
		for _, p := range panes {
			if p.PaneID == app.mouse.selectingPaneID {
				if wheel := rl.GetMouseWheelMove(); wheel != 0 {
					pane.instance.ScrollLines(int(wheel * float32(app.cfg.ScrollMultiplier)))
				}
				if mouse.Y < p.Rect.Y {
					rl.RequestRedraw()
					if time.Since(app.mouse.lastAutoScrollTime) >= 45*time.Millisecond {
						lines := max(1, int((p.Rect.Y-mouse.Y)/float32(max(1, app.charHeight))))
						if lines > 5 {
							lines = 5
						}
						pane.instance.ScrollLines(lines)
						app.mouse.lastAutoScrollTime = time.Now()
					}
				} else if mouse.Y > p.Rect.Y+p.Rect.Height {
					rl.RequestRedraw()
					if time.Since(app.mouse.lastAutoScrollTime) >= 45*time.Millisecond {
						lines := max(1, int((mouse.Y-(p.Rect.Y+p.Rect.Height))/float32(max(1, app.charHeight))))
						if lines > 5 {
							lines = 5
						}
						pane.instance.ScrollLines(-lines)
						app.mouse.lastAutoScrollTime = time.Now()
					}
				}
				col, row := app.mouseToCell(p.Rect, mouse)
				pane.instance.UpdateSelection(col, row)
				break
			}
		}
		return true
	}
	pane.instance.FinishSelection()
	if app.cfg.IsCopyOnSelect() {
		app.copySelection(pane.instance)
	}
	app.mouse.selectingPaneID = 0
	return true
}

func (app *App) updateMouseCursor(panes []layout.PaneBounds, termBounds rl.Rectangle, mouse rl.Vector2) {
	if !rl.CheckCollisionPointRec(mouse, termBounds) {
		rl.SetMouseCursor(0)
		return
	}
	hoveredShape := 0
	for _, pane := range panes {
		if rl.CheckCollisionPointRec(mouse, pane.Rect) {
			if target := app.paneByID[pane.PaneID]; target != nil && target.instance != nil {
				hoveredShape = target.instance.MouseShape()
			}
			break
		}
	}
	rl.SetMouseCursor(hoveredShape)
}

func (app *App) handleMouseWheel(panes []layout.PaneBounds, termBounds rl.Rectangle, mouse rl.Vector2, shiftHeld bool) bool {
	wheel := rl.GetMouseWheelMove()
	if wheel == 0 || !rl.CheckCollisionPointRec(mouse, termBounds) {
		return false
	}
	for _, pane := range panes {
		if rl.CheckCollisionPointRec(mouse, pane.Rect) {
			if target := app.paneByID[pane.PaneID]; target != nil && target.instance != nil {
				if target.instance.MouseReporting() && !shiftHeld {
					col, row := app.mouseToCell(pane.Rect, mouse)
					btn := 64
					if wheel < 0 {
						btn = 65
					}
					target.instance.SendMouseSGR(btn, col, row, false)
				} else {
					target.instance.ScrollLines(int(wheel * float32(app.cfg.ScrollMultiplier)))
				}
			}
			return true
		}
	}
	return false
}

func (app *App) updateHoverLinks(panes []layout.PaneBounds, termBounds rl.Rectangle, mouse rl.Vector2, ctrlHeld, shiftHeld bool) {
	if ctrlHeld && !shiftHeld && rl.CheckCollisionPointRec(mouse, termBounds) {
		for _, pane := range panes {
			if rl.CheckCollisionPointRec(mouse, pane.Rect) {
				if target := app.paneByID[pane.PaneID]; target != nil && target.instance != nil {
					col, row := app.mouseToCell(pane.Rect, mouse)
					if url, sCol, eCol := target.instance.URLAt(col, row); url != "" {
						target.instance.SetHoverLink(row, sCol, eCol)
					} else {
						target.instance.ClearHoverLink()
					}
				}
			}
		}
		return
	}
	for _, p := range app.panes {
		if p.instance != nil {
			p.instance.ClearHoverLink()
		}
	}
}

func (app *App) handlePaneClick(panes []layout.PaneBounds, mouse rl.Vector2, ctrlHeld, shiftHeld bool) bool {
	for _, pane := range panes {
		if !rl.CheckCollisionPointRec(mouse, pane.Rect) {
			continue
		}
		app.focusPane(pane.PaneID)
		target := app.paneByID[pane.PaneID]
		if target == nil || target.instance == nil {
			return false
		}
		col, row := app.mouseToCell(pane.Rect, mouse)

		if ctrlHeld && !shiftHeld && rl.IsMouseButtonPressed(rl.MouseLeftButton) {
			if url, _, _ := target.instance.URLAt(col, row); url != "" {
				_ = exec.Command("xdg-open", url).Start()
				return true
			}
		}

		if target.instance.MouseReporting() && !shiftHeld {
			btn := 0
			if rl.IsMouseButtonPressed(rl.MouseMiddleButton) {
				btn = 1
			} else if rl.IsMouseButtonPressed(rl.MouseRightButton) {
				btn = 2
			}
			target.instance.SendMouseSGR(btn, col, row, false)
			app.mouse.mouseReportPaneID = pane.PaneID
			app.mouse.mouseReportBtn = btn
			return true
		}

		if !rl.IsMouseButtonPressed(rl.MouseLeftButton) {
			return false
		}
		now := time.Now()
		if now.Sub(app.mouse.lastClickTime) <= 400*time.Millisecond && col == app.mouse.lastClickCol && row == app.mouse.lastClickRow {
			app.mouse.clickCount++
		} else {
			app.mouse.clickCount = 1
		}
		app.mouse.lastClickTime = now
		app.mouse.lastClickCol = col
		app.mouse.lastClickRow = row
		target.instance.StartSelection(col, row, app.mouse.clickCount)
		app.mouse.selectingPaneID = pane.PaneID
		app.mouse.lastAutoScrollTime = time.Time{}
		return true
	}
	return false
}

func (app *App) handleTilingShortcuts(ctrlHeld, shiftHeld, altHeld bool) bool {
	group := app.activeGroup()
	if group == nil {
		return false
	}
	area := app.gridBounds()

	if ctrlHeld && shiftHeld && !altHeld && rl.IsKeyPressed(rl.KeyG) {
		app.createCustomGroup()
		return true
	}
	if ctrlHeld && shiftHeld && !altHeld && rl.IsKeyPressed(rl.KeyL) {
		app.toggleGroupTiling(group.key)
		return true
	}
	if ctrlHeld && shiftHeld && !altHeld && (rl.IsKeyPressed(rl.KeyEnter) || rl.IsKeyPressed(rl.KeyKpEnter) || rl.IsKeyPressed(rl.KeyD)) {
		app.splitActiveGroupDwindle()
		return true
	}
	if ctrlHeld && shiftHeld && !altHeld && rl.IsKeyPressed(rl.KeyE) {
		if group.tiled && !group.zoomed && layout.ToggleParentAxis(group.root, app.activePaneID) {
			app.resizeAllPanes()
		}
		return true
	}
	if ctrlHeld && shiftHeld && !altHeld && rl.IsKeyPressed(rl.KeyX) {
		if group.tiled && !group.zoomed && layout.SwapParentChildren(group.root, app.activePaneID) {
			app.resizeAllPanes()
			app.showToast("Ordem do split invertida")
		}
		return true
	}
	if ctrlHeld && shiftHeld && !altHeld && rl.IsKeyPressed(rl.KeyZ) {
		members := app.groupMembers[group.key]
		if group.tiled && len(members) > 1 {
			group.zoomed = !group.zoomed
			app.resizeAllPanes()
			if group.zoomed {
				app.showToast("Painel em zoom (Ctrl+Shift+Z para restaurar)")
			} else {
				app.showToast("Tiling restaurado")
			}
		}
		return true
	}

	dir, hasDir := pressedDirectionKey()
	if !hasDir {
		return false
	}
	if ctrlHeld && altHeld && !shiftHeld {
		if group.tiled && !group.zoomed {
			panes, _ := group.computeLayout(area, app.cfg.PaneGap, app.activePaneID)
			if nextID, found := layout.FindNeighbor(panes, app.activePaneID, dir); found {
				app.focusPane(nextID)
			}
		} else {
			app.cycleMemberInActiveGroup(dir == layout.DirRight || dir == layout.DirDown)
		}
		return true
	}
	if ctrlHeld && altHeld && shiftHeld {
		if group.tiled && !group.zoomed && layout.AdjustSplitRatio(group.root, app.activePaneID, dir, 0.05) {
			app.resizeAllPanes()
		}
		return true
	}
	if !ctrlHeld && altHeld && shiftHeld {
		if group.tiled && !group.zoomed {
			panes, _ := group.computeLayout(area, app.cfg.PaneGap, app.activePaneID)
			if neighborID, found := layout.FindNeighbor(panes, app.activePaneID, dir); found {
				if layout.SwapPanes(group.root, app.activePaneID, neighborID) {
					app.resizeAllPanes()
				}
			}
		}
		return true
	}
	return false
}

// directionForKey mapeia teclas de direção (setas e vim motions) para uma
// direção de navegação entre painéis.
func directionForKey(key int32) (layout.Direction, bool) {
	switch key {
	case rl.KeyLeft, rl.KeyH:
		return layout.DirLeft, true
	case rl.KeyRight, rl.KeyL:
		return layout.DirRight, true
	case rl.KeyUp, rl.KeyK:
		return layout.DirUp, true
	case rl.KeyDown, rl.KeyJ:
		return layout.DirDown, true
	default:
		return 0, false
	}
}

func pressedDirectionKey() (layout.Direction, bool) {
	for _, key := range [...]int32{
		rl.KeyLeft, rl.KeyH,
		rl.KeyRight, rl.KeyL,
		rl.KeyUp, rl.KeyK,
		rl.KeyDown, rl.KeyJ,
	} {
		if rl.IsKeyPressed(key) {
			return directionForKey(key)
		}
	}
	return 0, false
}

func (app *App) handleGroupRenameInput() bool {
	if app.rename.groupKey == "" {
		return false
	}

	for key := rl.GetCharPressed(); key > 0; key = rl.GetCharPressed() {
		if key >= 32 {
			app.rename.buffer += string(key)
		}
	}

	if rl.IsKeyPressed(rl.KeyBackspace) || rl.IsKeyPressedRepeat(rl.KeyBackspace) {
		if len(app.rename.buffer) > 0 {
			_, lastSize := utf8.DecodeLastRuneInString(app.rename.buffer)
			app.rename.buffer = app.rename.buffer[:len(app.rename.buffer)-lastSize]
		}
	}

	if rl.IsKeyPressed(rl.KeyEnter) || rl.IsKeyPressed(rl.KeyKpEnter) {
		trimmed := strings.TrimSpace(app.rename.buffer)
		if trimmed != "" {
			if group, ok := app.groups[app.rename.groupKey]; ok {
				group.customName = trimmed
			}
		}
		app.rename.groupKey = ""
		app.rename.buffer = ""
		return true
	}

	if rl.IsKeyPressed(rl.KeyEscape) {
		app.rename.groupKey = ""
		app.rename.buffer = ""
		return true
	}

	return true
}

func (app *App) handleConfirmModalInput() bool {
	if app.confirm.closePaneID == 0 && !app.confirm.quit {
		return false
	}
	if rl.IsKeyPressed(rl.KeyEscape) || rl.IsKeyPressed(rl.KeyN) {
		app.confirm.closePaneID = 0
		app.confirm.quit = false
		return true
	}
	if rl.IsKeyPressed(rl.KeyEnter) || rl.IsKeyPressed(rl.KeyKpEnter) || rl.IsKeyPressed(rl.KeyY) {
		if app.confirm.quit {
			app.confirm.quit = false
			app.shouldQuit = true
		} else if app.confirm.closePaneID != 0 {
			id := app.confirm.closePaneID
			app.confirm.closePaneID = 0
			app.closePaneByID(id)
		}
		return true
	}
	return true
}
