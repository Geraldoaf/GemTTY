package ui

import (
	"fmt"

	rl "gemtty/internal/gfx"
)

const (
	topBarHeight     = float32(40)
	topBarTabWidth   = float32(142)
	topBarGroupTabW  = float32(128)
	topBarItemGap    = float32(6)
	topBarLeftMargin = float32(8)
)

type TopBar struct {
	collapsedGroups map[string]bool
	scrollOffsetX   float32
}

func NewTopBar() *TopBar {
	return &TopBar{
		collapsedGroups: make(map[string]bool),
	}
}

func (bar *TopBar) Update() bool {
	return false
}

func (bar *TopBar) TerminalBounds(screenWidth, screenHeight float32) rl.Rectangle {
	return rl.NewRectangle(8, topBarHeight+8, screenWidth-16, screenHeight-topBarHeight-16)
}

func (bar *TopBar) GridBounds(screenWidth, screenHeight float32) rl.Rectangle {
	return rl.NewRectangle(8, topBarHeight+8, screenWidth-16, screenHeight-topBarHeight-16)
}

func (bar *TopBar) Draw(font rl.Font, state DrawState) UIAction {
	var action UIAction

	screenWidth := float32(rl.GetScreenWidth())
	mouse := rl.GetMousePosition()
	bgAlpha := calcBgAlpha(state.Opacity)

	entries := buildSessionEntries(state.Items, state.ActivePaneID, state.TiledGroups)
	pruneCollapsedGroups(bar.collapsedGroups, entries)

	bar.drawBackground(screenWidth, bgAlpha)
	rl.SetBlendFactorsSeparate(0x0302, 0x0303, 0x0000, 0x0001, 0x8006, 0x8006)
	rl.BeginBlendMode(rl.BlendCustomSeparate)
	settingsLeftX := bar.drawSettingsButton(font, screenWidth, mouse, bgAlpha, &action)
	newGroupLeftX := bar.drawNewGroupButton(font, settingsLeftX-62, mouse, bgAlpha, &action)

	maxStripRightX := newGroupLeftX - 38
	contentWidth := bar.calcStripWidth(font, entries)
	bar.updateHorizontalScroll(mouse, maxStripRightX, contentWidth)

	stripMouse := mouse
	if mouse.X < topBarLeftMargin || mouse.X > maxStripRightX || mouse.Y > topBarHeight {
		stripMouse = rl.NewVector2(-1000, -1000)
	}

	var endTabsX float32
	if maxStripRightX > topBarLeftMargin {
		rl.BeginScissorMode(int32(topBarLeftMargin), 0, int32(maxStripRightX-topBarLeftMargin), int32(topBarHeight))
		endTabsX = bar.drawTabStrip(font, entries, state, stripMouse, bgAlpha, &action)
		rl.EndScissorMode()
	}

	newBtnX := endTabsX
	if newBtnX > maxStripRightX+4 || maxStripRightX <= topBarLeftMargin {
		newBtnX = newGroupLeftX - 34
	}
	if newBtnX < topBarLeftMargin {
		newBtnX = topBarLeftMargin
	}
	bar.drawNewTabButton(font, newBtnX, mouse, bgAlpha, &action)
	rl.EndBlendMode()

	return action
}

func (bar *TopBar) calcGroupPillWidth(font rl.Font, group SessionGroup, collapsed bool) float32 {
	label := bar.formatGroupPillText(group, collapsed)
	size := rl.MeasureTextEx(font, label, 13, 0)
	return size.X + 40
}

func (bar *TopBar) formatGroupPillText(group SessionGroup, collapsed bool) string {
	shortName := truncateLabel(group.Label, 11)
	if collapsed {
		return fmt.Sprintf("> %s (%d)", shortName, len(group.MemberPos))
	}
	return fmt.Sprintf("v %s", shortName)
}

func (bar *TopBar) calcStripWidth(font rl.Font, entries []SessionEntry) float32 {
	totalW := float32(0)
	for _, entry := range entries {
		if entry.IsGroup {
			totalW += bar.calcGroupPillWidth(font, entry.Group, bar.collapsedGroups[entry.Group.Key]) + topBarItemGap
			if !bar.collapsedGroups[entry.Group.Key] {
				totalW += float32(len(entry.Group.MemberPos)) * (topBarGroupTabW + topBarItemGap)
			}
			continue
		}
		totalW += topBarTabWidth + topBarItemGap
	}
	return totalW
}

func (bar *TopBar) updateHorizontalScroll(mouse rl.Vector2, maxStripRightX, contentWidth float32) {
	visibleW := maxStripRightX - topBarLeftMargin
	maxScroll := contentWidth - visibleW
	if maxScroll < 0 {
		maxScroll = 0
	}
	if mouse.Y >= 0 && mouse.Y <= topBarHeight && mouse.X <= maxStripRightX {
		wheel := rl.GetMouseWheelMove()
		if wheel != 0 {
			bar.scrollOffsetX -= wheel * 42
		}
	}
	if bar.scrollOffsetX < 0 {
		bar.scrollOffsetX = 0
	}
	if bar.scrollOffsetX > maxScroll {
		bar.scrollOffsetX = maxScroll
	}
}

func (bar *TopBar) drawBackground(screenWidth float32, bgAlpha uint8) {
	bg := Theme.ChromeFrame
	bg.A = bgAlpha
	rl.DrawRectangle(0, 0, int32(screenWidth), int32(topBarHeight), bg)
	rl.DrawLineEx(rl.NewVector2(0, topBarHeight), rl.NewVector2(screenWidth, topBarHeight), 1, Theme.OutlineVariant)
}

func (bar *TopBar) drawSettingsButton(font rl.Font, screenWidth float32, mouse rl.Vector2, bgAlpha uint8, action *UIAction) float32 {
	settingsRect := rl.NewRectangle(screenWidth-104, 6, 96, 28)
	hovered := rl.CheckCollisionPointRec(mouse, settingsRect)

	btnColor := Theme.SurfaceContainerHigh
	if hovered {
		btnColor = Theme.ChromeActive
	}
	r := roundnessForRadius(settingsRect, 6)
	rl.DrawRectangleRounded(settingsRect, r, 6, btnColor)
	rl.DrawRectangleRoundedLinesEx(settingsRect, r, 6, 1, Theme.OutlineVariant)
	rl.DrawTextEx(font, "Configurações", rl.NewVector2(settingsRect.X+10, settingsRect.Y+7), TypeLabelSm, TrackLabelSm, Theme.OnChromeFrame)

	if rl.IsMouseButtonPressed(rl.MouseLeftButton) && hovered {
		action.OpenSettings = true
	}
	return settingsRect.X
}

func (bar *TopBar) drawNewGroupButton(font rl.Font, posX float32, mouse rl.Vector2, bgAlpha uint8, action *UIAction) float32 {
	groupRect := rl.NewRectangle(posX, 5, 56, 28)
	hovered := rl.CheckCollisionPointRec(mouse, groupRect)

	btnColor := rl.NewColor(30, 34, 44, bgAlpha)
	if hovered {
		btnColor = rl.NewColor(45, 52, 68, bgAlpha)
	}
	rl.DrawRectangleRounded(groupRect, 0.2, 4, btnColor)
	rl.DrawTextEx(font, "+Grp", rl.NewVector2(groupRect.X+10, groupRect.Y+6), 13, 0, rl.NewColor(97, 175, 239, 255))

	if rl.IsMouseButtonPressed(rl.MouseLeftButton) && hovered {
		action.NewCustomGroup = true
	}
	return groupRect.X
}

func (bar *TopBar) drawTabStrip(
	font rl.Font,
	entries []SessionEntry,
	state DrawState,
	mouse rl.Vector2,
	bgAlpha uint8,
	action *UIAction,
) float32 {
	posX := topBarLeftMargin - bar.scrollOffsetX
	totalSessions := len(state.Items)

	for _, entry := range entries {
		if entry.IsGroup {
			posX = bar.drawGroupSegment(font, entry.Group, state, totalSessions, posX, mouse, bgAlpha, action)
			continue
		}
		bar.drawTabItem(font, entry.Item, state.ActivePaneID, totalSessions, posX, topBarTabWidth, nil, mouse, bgAlpha, action)
		posX += topBarTabWidth + topBarItemGap
	}
	return posX
}

func (bar *TopBar) drawGroupSegment(
	font rl.Font,
	group SessionGroup,
	state DrawState,
	totalSessions int,
	posX float32,
	mouse rl.Vector2,
	bgAlpha uint8,
	action *UIAction,
) float32 {
	collapsed := bar.collapsedGroups[group.Key]
	pillText := bar.formatGroupPillText(group, collapsed)
	pillW := bar.calcGroupPillWidth(font, group, collapsed)
	pillRect := rl.NewRectangle(posX, 5, pillW, 28)
	hovered := rl.CheckCollisionPointRec(mouse, pillRect)

	tileBtnRect := rl.NewRectangle(pillRect.X+pillRect.Width-24, pillRect.Y+4, 19, 20)
	tileHovered := rl.CheckCollisionPointRec(mouse, tileBtnRect)

	pillBg := rl.NewColor(26, 30, 40, bgAlpha)
	if collapsed && group.HasActive {
		pillBg = rl.NewColor(44, 52, 70, bgAlpha)
	} else if hovered {
		pillBg = rl.NewColor(38, 43, 56, bgAlpha)
	}

	rl.DrawRectangleRounded(pillRect, 0.2, 4, pillBg)
	rl.DrawRectangle(int32(pillRect.X), int32(pillRect.Y+4), 3, int32(pillRect.Height-8), group.Color)

	textColor := group.Color
	if collapsed && group.HasActive {
		textColor = rl.RayWhite
	}
	rl.DrawTextEx(font, pillText, rl.NewVector2(pillRect.X+9, pillRect.Y+7), 13, 0, textColor)

	tileBg := rl.NewColor(36, 42, 54, bgAlpha)
	tileColor := rl.Gray
	if group.IsTiled {
		tileBg = rl.NewColor(48, 86, 132, 255)
		tileColor = rl.RayWhite
	} else if tileHovered {
		tileBg = rl.NewColor(50, 58, 74, bgAlpha)
		tileColor = rl.RayWhite
	}
	rl.DrawRectangleRounded(tileBtnRect, 0.25, 4, tileBg)
	rl.DrawTextEx(font, "T", rl.NewVector2(tileBtnRect.X+6, tileBtnRect.Y+3), 12, 0, tileColor)

	if rl.IsMouseButtonPressed(rl.MouseLeftButton) {
		if tileHovered {
			action.ToggleTileGroup = group.Key
		} else if hovered {
			bar.collapsedGroups[group.Key] = !collapsed
		}
	}

	nextX := posX + pillW + topBarItemGap
	if collapsed {
		return nextX
	}

	groupColor := group.Color
	for _, memberPos := range group.MemberPos {
		bar.drawTabItem(font, state.Items[memberPos], state.ActivePaneID, totalSessions, nextX, topBarGroupTabW, &groupColor, mouse, bgAlpha, action)
		nextX += topBarGroupTabW + topBarItemGap
	}

	return nextX
}

func (bar *TopBar) drawTabItem(
	font rl.Font,
	item SessionItem,
	activePaneID int,
	totalSessions int,
	posX float32,
	tabWidth float32,
	groupColor *rl.Color,
	mouse rl.Vector2,
	bgAlpha uint8,
	action *UIAction,
) {
	tabRect := rl.NewRectangle(posX, 5, tabWidth, 28)
	hovered := rl.CheckCollisionPointRec(mouse, tabRect)
	isActive := item.ID == activePaneID

	tabColor := Theme.ChromeFrame
	tabColor.A = bgAlpha
	if isActive {
		tabColor = Theme.ChromeActive
	} else if hovered {
		tabColor = Theme.ChromeHover
	}
	tabR := roundnessForRadius(tabRect, 6)
	rl.DrawRectangleRounded(tabRect, tabR, 6, tabColor)

	if groupColor != nil {
		rl.DrawRectangle(int32(tabRect.X+6), int32(tabRect.Y), int32(tabRect.Width-12), 2, *groupColor)
	}
	if isActive {
		rl.DrawRectangleRoundedLinesEx(tabRect, tabR, 6, 1, Theme.OutlineVariant)
	}

	textColor := Theme.OnChromeMuted
	if isActive {
		textColor = Theme.OnChromeActive
	} else if hovered {
		textColor = Theme.OnChromeFrame
	}

	dispTitle := truncateLabel(item.Title, 11)
	rl.DrawTextEx(font, dispTitle, rl.NewVector2(tabRect.X+8, tabRect.Y+6), 14, 0, textColor)

	closeRect := rl.NewRectangle(tabRect.X+tabRect.Width-22, tabRect.Y+4, 18, 20)
	closeHovered := rl.CheckCollisionPointRec(mouse, closeRect)

	if totalSessions > 1 {
		closeColor := rl.Gray
		if closeHovered {
			closeColor = rl.NewColor(224, 108, 117, 255)
		}
		rl.DrawTextEx(font, "x", rl.NewVector2(closeRect.X+4, closeRect.Y+2), 14, 0, closeColor)
	}

	if rl.IsMouseButtonPressed(rl.MouseLeftButton) {
		if totalSessions > 1 && closeHovered {
			action.ClosePaneID = item.ID
		} else if hovered {
			action.SelectedPaneID = item.ID
		}
	}
}

func (bar *TopBar) drawNewTabButton(font rl.Font, posX float32, mouse rl.Vector2, bgAlpha uint8, action *UIAction) {
	addRect := rl.NewRectangle(posX, 5, 28, 28)
	hovered := rl.CheckCollisionPointRec(mouse, addRect)

	btnColor := rl.NewColor(30, 34, 44, bgAlpha)
	if hovered {
		btnColor = rl.NewColor(45, 52, 68, bgAlpha)
	}
	rl.DrawRectangleRounded(addRect, 0.2, 4, btnColor)
	rl.DrawTextEx(font, "+", rl.NewVector2(addRect.X+9, addRect.Y+5), 16, 0, rl.NewColor(152, 195, 121, 255))

	if rl.IsMouseButtonPressed(rl.MouseLeftButton) && hovered {
		action.NewSession = true
	}
}
