package app

import (
	"gemtty/internal/config"
	"gemtty/internal/layout"
	"gemtty/internal/render"
	"gemtty/internal/terminal"
	"gemtty/internal/ui"
	"log"
	"math"
	"strings"
	"time"

	rl "gemtty/internal/gfx"
)

func (app *App) buildFrameUniforms(pane *paneState, paneRect, termBounds rl.Rectangle) render.FrameUniforms {
	var curRect rl.Rectangle
	if pane != nil && pane.instance != nil {
		pane.instance.VT.Lock()
		curVisible := pane.instance.VT.CursorVisible()
		curX, curY := pane.instance.VT.Cursor()
		pane.instance.VT.Unlock()

		if curVisible {
			curRect = rl.NewRectangle(
				paneRect.X+10+float32(curX*app.charWidth),
				paneRect.Y+6+float32(curY*app.charHeight),
				float32(app.charWidth),
				float32(app.charHeight),
			)
			if !pane.hasLastCursor {
				pane.lastCursorRect = curRect
				pane.prevCursorRect = curRect
				pane.hasLastCursor = true
			} else if curRect != pane.lastCursorRect {
				pane.prevCursorRect = pane.lastCursorRect
				pane.lastCursorRect = curRect
				pane.cursorMoveTime = float32(rl.GetTime())
			}
		}
	}

	mouse := rl.GetMousePosition()

	var prevRect rl.Rectangle
	var moveTime float32
	if pane != nil {
		prevRect = pane.prevCursorRect
		moveTime = pane.cursorMoveTime
	}

	return render.FrameUniforms{
		Cursor:         curRect,
		PrevCursor:     prevRect,
		CursorMoveTime: moveTime,
		Mouse:          mouse,
		Opacity:        app.opacity,
	}
}

func (app *App) drawPaneBorders(group *groupState, panes []layout.PaneBounds, gaps []layout.SplitGap) {
	if group == nil || (len(panes) <= 1 && !group.zoomed) {
		return
	}

	render.BeginOverlayBlend()
	defer rl.EndBlendMode()

	mouse := rl.GetMousePosition()
	for _, gap := range gaps {
		if app.mouse.draggingSplit == gap.Node || rl.CheckCollisionPointRec(mouse, gap.Rect) {
			rl.DrawRectangleRec(gap.Rect, rl.NewColor(97, 175, 239, 90))
		}
	}

	if app.cfg.PaneBorderSize <= 0 {
		return
	}

	unfocusedThickness := app.cfg.PaneBorderSize * 0.75
	if unfocusedThickness < 1 {
		unfocusedThickness = 1
	}

	for _, pane := range panes {
		isFocused := pane.PaneID == app.activePaneID
		borderColor := rl.NewColor(255, 255, 255, 22)
		thickness := unfocusedThickness
		if isFocused {
			thickness = app.cfg.PaneBorderSize
			if group.zoomed {
				borderColor = ui.Theme.Warning
			} else {
				borderColor = ui.Theme.Accent
			}
		}
		rl.DrawRectangleRoundedLinesEx(pane.Rect, 0.02, 8, thickness, borderColor)
	}
}

func (app *App) Draw() {
	rl.BeginDrawing()
	op := clampOpacity(app.opacity)
	ui.SetUIOpacity(op)
	frameBG := ui.Theme.ChromeFrame
	frameBG.A = uint8(math.Round(float64(op) * 255))

	winRadius := app.cfg.EffectiveWindowCornerRadius()
	winW := float32(rl.GetScreenWidth())
	winH := float32(rl.GetScreenHeight())
	winRect := rl.NewRectangle(0, 0, winW, winH)
	winRoundness := float32(0)
	if winRadius > 0 {
		minWin := winW
		if winH < minWin {
			minWin = winH
		}
		if minWin > 0 {
			winRoundness = (winRadius * 2) / minWin
			if winRoundness > 1 {
				winRoundness = 1
			}
		}
	}
	roundOuter := app.window.csdActive && winRadius > 0
	if roundOuter {
		rl.ClearBackground(rl.Blank)
		rl.DrawRectangleRounded(winRect, winRoundness, 10, frameBG)
		rl.BeginRoundedScissorMode(0, 0, int32(winW), int32(winH), [4]float32{winRadius, winRadius, winRadius, winRadius})
	} else {
		rl.ClearBackground(frameBG)
	}

	tiledMap := make(map[string]bool, len(app.groups))
	for groupKey, group := range app.groups {
		if group.tiled {
			tiledMap[groupKey] = true
		}
	}

	state := ui.DrawState{
		Items:            app.buildSessionItems(),
		ActivePaneID:     app.activePaneID,
		Opacity:          app.opacity,
		TiledGroups:      tiledMap,
		RenamingGroupKey: app.rename.groupKey,
		RenameBuffer:     app.rename.buffer,
		VaultEnabled:     app.cfg.IsVaultEnabled(),
	}

	uiFont := ui.FontOr(ui.Typography.Body, app.font)
	if app.window.csdActive {
		if ui.DrawTitleBar(uiFont, "Gemtty", config.NormalizeWindowButtonsPosition(app.cfg.WindowButtonsPosition)) {
			app.RequestQuit()
		}
	}
	action := app.sessionUI.Draw(uiFont, state)
	openedSettingsThisFrame := false
	if !app.settings.IsOpen {
		openedSettingsThisFrame = app.handleSessionUIAction(action)
	}

	termBounds := app.terminalBounds()
	group, paneLayouts, gaps := app.computeActivePaneLayouts(termBounds)
	paneDraws, focusedRect := app.buildPaneDraws(paneLayouts, termBounds)
	app.drawTerminalWell(uiFont, termBounds, focusedRect, group, paneLayouts, gaps, paneDraws, openedSettingsThisFrame)

	render.BeginOverlayBlend()
	if !app.settings.IsOpen && !app.vaultModal.Open {
		app.searchBar.Draw(uiFont, focusedRect)
	}
	if app.vaultModal.Open && app.vaultModal.Floating {
		vAct := app.vaultModal.DrawFloating(uiFont, termBounds, app.vault.Exists(), app.vault.IsUnlocked(), app.vault.Entries())
		app.handleVaultAction(vAct)
	}
	app.drawConfirmModal()
	app.drawDragSplitPreview(termBounds, paneLayouts)
	rl.EndBlendMode()

	app.drawToast()

	if roundOuter {
		rl.EndScissorMode()
		rl.DrawRectangleRoundedLinesEx(winRect, winRoundness, 10, 1, ui.Theme.OutlineVariant)
	}

	rl.EndDrawing()
}

func (app *App) handleSessionUIAction(action ui.UIAction) bool {
	openedSettingsThisFrame := false
	if action.OpenSettings {
		app.vaultModal.Open = false
		app.settings.Toggle()
		openedSettingsThisFrame = true
	}
	if action.OpenVault && app.cfg.IsVaultEnabled() {
		app.settings.IsOpen = false
		app.vaultModal.Toggle()
	}
	if action.SetSessionUI != "" && action.SetSessionUI != app.cfg.SessionUI {
		app.cfg.SessionUI = action.SetSessionUI
		app.sessionUI = ui.NewSessionUI(app.cfg.SessionUI)
		if sb, ok := app.sessionUI.(*ui.Sidebar); ok {
			sb.SetConfigWidth(config.ClampSidebarWidth(app.cfg.SidebarWidth))
			sb.SetDefaultState(app.cfg.SidebarDefaultState)
		}
		app.resizeAllPanes()
	}
	if action.StartRenameKey != "" {
		if group, ok := app.groups[action.StartRenameKey]; ok && group.isCustom {
			app.rename.groupKey = group.key
			app.rename.buffer = group.customName
		}
	}
	if action.ToggleTileGroup != "" {
		app.toggleGroupTiling(action.ToggleTileGroup)
	}
	if action.NewCustomGroup {
		app.createCustomGroup()
	}
	if action.NewSessionGroup != "" {
		app.spawnInGroup(action.NewSessionGroup, false)
	} else if action.NewSession {
		if err := app.spawnPane("", "", false); err != nil {
			log.Println("Erro ao criar sessao:", err)
		}
	}
	if action.SelectedPaneID != 0 && action.SelectedPaneID != app.activePaneID {
		app.focusPane(action.SelectedPaneID)
	}
	if action.ClosePaneID > 0 {
		app.requestClosePane(action.ClosePaneID)
	}
	if action.MovePaneID > 0 {
		if pane := app.paneByID[action.MovePaneID]; pane != nil {
			if action.MoveToGroupKey == "__ungroup__" {
				pane.customGroupID = ""
				pane.ungrouped = true
				app.showToast("Sessão desagrupada")
			} else if strings.HasPrefix(action.MoveToGroupKey, "custom:") {
				pane.customGroupID = action.MoveToGroupKey
				pane.ungrouped = false
				app.showToast("Sessão movida")
			}
			app.syncGroups()
			app.resizeAllPanes()
		}
	}
	if action.DropSplitPaneID > 0 {
		app.dropPaneOntoTerminal(action.DropSplitPaneID, action.DropPos)
	}
	return openedSettingsThisFrame
}

func (app *App) computeActivePaneLayouts(termBounds rl.Rectangle) (*groupState, []layout.PaneBounds, []layout.SplitGap) {
	group := app.activeGroup()
	if group != nil {
		paneLayouts, gaps := group.computeLayout(termBounds, app.cfg.PaneGap, app.activePaneID)
		return group, paneLayouts, gaps
	}
	return nil, []layout.PaneBounds{{PaneID: app.activePaneID, Rect: termBounds}}, nil
}

func (app *App) buildPaneDraws(paneLayouts []layout.PaneBounds, termBounds rl.Rectangle) ([]render.PaneDraw, rl.Rectangle) {
	paneDraws := make([]render.PaneDraw, 0, len(paneLayouts))
	focusedRect := termBounds
	for _, paneLayout := range paneLayouts {
		pane := app.paneByID[paneLayout.PaneID]
		if pane == nil || pane.instance == nil {
			continue
		}
		if paneLayout.PaneID == app.activePaneID {
			focusedRect = paneLayout.Rect
		}
		targetInst := pane.instance
		isFocused := paneLayout.PaneID == app.activePaneID
		targetInst.SetCursorConfig(terminal.CursorConfig{
			Style:   app.cfg.CursorStyle,
			Blink:   app.cfg.IsCursorBlink(),
			Focused: isFocused,
		})
		paneDraws = append(paneDraws, render.PaneDraw{
			Bounds: paneLayout.Rect,
			Draw: func(offsetX, offsetY float32) {
				targetInst.Draw(app.fonts, app.cfg.FontSize, app.charWidth, app.charHeight, offsetX, offsetY)
			},
		})
	}
	return paneDraws, focusedRect
}

func (app *App) drawTerminalWell(
	uiFont rl.Font,
	termBounds, focusedRect rl.Rectangle,
	group *groupState,
	paneLayouts []layout.PaneBounds,
	gaps []layout.SplitGap,
	paneDraws []render.PaneDraw,
	openedSettingsThisFrame bool,
) {
	wellRadius := app.cfg.EffectiveCornerRadius()
	wellRoundness := float32(0)
	minDim := termBounds.Width
	if termBounds.Height < minDim {
		minDim = termBounds.Height
	}
	if minDim > 0 {
		wellRoundness = (wellRadius * 2) / minDim
		if wellRoundness > 1 {
			wellRoundness = 1
		}
	}

	uniforms := app.buildFrameUniforms(app.activePane(), focusedRect, termBounds)
	wellBG := ui.Theme.Surface
	wellBG.A = uint8(math.Round(float64(clampOpacity(app.opacity)) * 255))
	rl.DrawRectangleRounded(termBounds, wellRoundness, 10, wellBG)
	rl.BeginRoundedScissorMode(
		int32(termBounds.X), int32(termBounds.Y),
		int32(termBounds.Width), int32(termBounds.Height),
		[4]float32{wellRadius, wellRadius, wellRadius, wellRadius},
	)
	if !app.cfg.IsVaultEnabled() {
		app.vaultModal.Open = false
	}
	if app.settings.IsOpen {
		cfgAction := app.settings.Draw(uiFont, termBounds, &app.cfg, app.opacity, app.pipeline.ActiveSummary(), app.availableFonts)
		if !openedSettingsThisFrame {
			app.handleSettingsAction(cfgAction)
		}
		app.pipeline.SyncShaders(termBounds, uniforms)
	} else if app.vaultModal.Open && !app.vaultModal.Floating {
		vAct := app.vaultModal.Draw(uiFont, termBounds, app.vault.Exists(), app.vault.IsUnlocked(), app.vault.Entries())
		app.handleVaultAction(vAct)
		app.pipeline.SyncShaders(termBounds, uniforms)
	} else {
		app.pipeline.RenderTerminalPanes(termBounds, paneDraws, uniforms)
		app.drawPaneBorders(group, paneLayouts, gaps)
		app.drawVisualBells(paneLayouts)
	}
	rl.EndScissorMode()
	rl.DrawRectangleRoundedLinesEx(termBounds, wellRoundness, 10, 1, ui.Theme.OutlineVariant)
}

func (app *App) drawVisualBells(panes []layout.PaneBounds) {
	if app.cfg.Bell == "none" {
		return
	}
	const bellDuration = 220 * time.Millisecond
	render.BeginOverlayBlend()
	defer rl.EndBlendMode()
	for _, pb := range panes {
		pane := app.paneByID[pb.PaneID]
		if pane == nil || pane.instance == nil {
			continue
		}
		lastBell := pane.instance.LastBellTime()
		if lastBell.IsZero() {
			continue
		}
		elapsed := time.Since(lastBell)
		if elapsed < 0 || elapsed >= bellDuration {
			continue
		}
		decay := 1.0 - float32(elapsed)/float32(bellDuration)
		alpha := uint8(180 * decay)
		col := rl.NewColor(ui.Theme.Accent.R, ui.Theme.Accent.G, ui.Theme.Accent.B, alpha)
		rl.DrawRectangleLinesEx(pb.Rect, 2.5, col)
	}
}

func (app *App) drawConfirmModal() {
	if app.confirm.closePaneID == 0 && !app.confirm.quit {
		return
	}
	screenW := float32(rl.GetScreenWidth())
	screenH := float32(rl.GetScreenHeight())
	rl.DrawRectangle(0, 0, int32(screenW), int32(screenH), rl.NewColor(0, 0, 0, 140))

	boxW, boxH := float32(420), float32(150)
	boxRect := rl.NewRectangle((screenW-boxW)/2, (screenH-boxH)/2, boxW, boxH)
	ui.DrawShadow(boxRect, 0.55)
	rl.DrawRectangleRounded(boxRect, 0.08, 10, ui.Theme.Base)
	rl.DrawRectangleRoundedLinesEx(boxRect, 0.08, 10, 1.5, ui.Theme.BorderFocus)

	title := "Fechar painel?"
	msg := "Existe um processo em execucao neste painel."
	if app.confirm.quit {
		title = "Sair do Gemtty?"
		msg = "Existem processos em execucao em abas abertas."
	}
	rl.DrawTextEx(app.font, title, rl.NewVector2(boxRect.X+22, boxRect.Y+20), 18, 0, ui.Theme.TextPrimary)
	rl.DrawTextEx(app.font, msg, rl.NewVector2(boxRect.X+22, boxRect.Y+52), 14, 0, ui.Theme.TextMuted)

	mouse := rl.GetMousePosition()
	btnW, btnH := float32(110), float32(34)
	cancelRect := rl.NewRectangle(boxRect.X+boxW-btnW*2-34, boxRect.Y+boxH-btnH-18, btnW, btnH)
	confirmRect := rl.NewRectangle(boxRect.X+boxW-btnW-20, boxRect.Y+boxH-btnH-18, btnW, btnH)

	cancelBg := ui.Theme.Surface1
	if rl.CheckCollisionPointRec(mouse, cancelRect) {
		cancelBg = ui.Theme.Surface2
		if rl.IsMouseButtonPressed(rl.MouseLeftButton) {
			app.confirm.closePaneID = 0
			app.confirm.quit = false
		}
	}
	rl.DrawRectangleRounded(cancelRect, 0.2, 8, cancelBg)
	rl.DrawTextEx(app.font, "Cancelar (N)", rl.NewVector2(cancelRect.X+12, cancelRect.Y+9), 13, 0, ui.Theme.TextPrimary)

	confirmBg := ui.Theme.Danger
	if rl.CheckCollisionPointRec(mouse, confirmRect) {
		confirmBg.A = 220
		if rl.IsMouseButtonPressed(rl.MouseLeftButton) {
			if app.confirm.quit {
				app.confirm.quit = false
				app.shouldQuit = true
			} else if app.confirm.closePaneID != 0 {
				id := app.confirm.closePaneID
				app.confirm.closePaneID = 0
				app.closePaneByID(id)
			}
		}
	}
	rl.DrawRectangleRounded(confirmRect, 0.2, 8, confirmBg)
	rl.DrawTextEx(app.font, "Fechar (Y)", rl.NewVector2(confirmRect.X+18, confirmRect.Y+9), 13, 0, ui.Theme.Base)
}

func (app *App) drawToast() {
	if app.toast.text == "" || time.Now().After(app.toast.until) {
		return
	}
	alphaScale := float32(1.0)
	if rem := time.Until(app.toast.until); rem < 300*time.Millisecond {
		alphaScale = float32(rem) / float32(300*time.Millisecond)
		if alphaScale < 0 {
			alphaScale = 0
		}
	}

	const fontSize = float32(14)
	size := rl.MeasureTextEx(app.font, app.toast.text, fontSize, 0)
	padX, padY := float32(14), float32(8)
	boxW := size.X + padX*2
	boxH := size.Y + padY*2
	boxX := float32(rl.GetScreenWidth()) - boxW - 16
	boxY := float32(14)

	rect := rl.NewRectangle(boxX, boxY, boxW, boxH)
	render.BeginOverlayBlend()
	ui.DrawShadow(rect, 0.45)
	bg := ui.Theme.Surface0
	bg.A = uint8(float32(245) * alphaScale)
	border := ui.Theme.BorderSubtle
	border.A = uint8(float32(40) * alphaScale)
	fg := ui.Theme.TextPrimary
	fg.A = uint8(float32(255) * alphaScale)
	rl.DrawRectangleRounded(rect, 0.45, 10, bg)
	rl.DrawRectangleRoundedLinesEx(rect, 0.45, 10, 1, border)
	rl.DrawTextEx(app.font, app.toast.text, rl.NewVector2(boxX+padX, boxY+padY), fontSize, 0, fg)
	rl.EndBlendMode()
}

func (app *App) drawDragSplitPreview(termBounds rl.Rectangle, paneLayouts []layout.PaneBounds) {
	sb, ok := app.sessionUI.(*ui.Sidebar)
	if !ok {
		return
	}
	dragPaneID, active := sb.DraggingPane()
	if !active || dragPaneID == 0 {
		return
	}
	mouse := rl.GetMousePosition()
	if !rl.CheckCollisionPointRec(mouse, termBounds) {
		return
	}
	for _, p := range paneLayouts {
		if p.PaneID == dragPaneID || !rl.CheckCollisionPointRec(mouse, p.Rect) {
			continue
		}
		zone := computeSplitDropZone(p.Rect, mouse)
		if zone == dropZoneNone {
			return
		}
		preview := dropZonePreviewRect(p.Rect, zone)
		fill := ui.Theme.Accent
		fill.A = 65
		border := ui.Theme.Accent
		border.A = 220
		rl.DrawRectangleRounded(preview, 0.03, 6, fill)
		rl.DrawRectangleRoundedLinesEx(preview, 0.03, 6, 2.0, border)
		return
	}
}
