package ui

import (
	"math"
	"time"

	rl "gemtty/internal/gfx"
)

const (
	sidebarWidth            = float32(228)
	sidebarPadX             = float32(12)
	sidebarListTopY         = float32(56)
	sidebarFooterHeight     = float32(86)
	sidebarItemHeight       = float32(34)
	sidebarItemSpacing      = float32(39)
	sidebarGroupHeaderH     = float32(32)
	sidebarChildItemHeight  = float32(32)
	sidebarChildItemSpacing = float32(36)
	sidebarNewBtnHeight     = float32(32)
	doubleClickWindow       = 380 * time.Millisecond
)

// SidebarState controla como a sidebar se comporta em relação ao mouse.
type SidebarState int

const (
	// SidebarAutoHide fica fechada e abre ao aproximar o mouse da borda esquerda.
	SidebarAutoHide SidebarState = iota
	// SidebarPinned fica sempre aberta, independente do mouse.
	SidebarPinned
	// SidebarClosed fica sempre fechada e ignora o mouse.
	SidebarClosed
)

func (state SidebarState) Label() string {
	switch state {
	case SidebarPinned:
		return "Sidebar fixa aberta"
	case SidebarClosed:
		return "Sidebar fechada"
	default:
		return "Sidebar automática (abre ao aproximar o mouse)"
	}
}

type Sidebar struct {
	State            SidebarState
	Position         string // "left" or "right"
	TopOffset        float32
	SidebarOpacity   float32 // < 0 follows global background opacity
	IsOpen           bool
	Width            float32
	CurrentWidth     float32
	TargetWidth      float32
	AnimSpeed        float32
	collapsedGroups  map[string]bool
	scrollOffset     float32
	lastGroupClickAt time.Time
	lastGroupClickID string
	draggingPaneID   int
	dragStartPos     rl.Vector2
	dragActive       bool
	dragTitle        string
	dropTargetGroup  string
}

func NewSidebar() *Sidebar {
	return &Sidebar{
		State:           SidebarAutoHide,
		Position:        "left",
		SidebarOpacity:  -1,
		IsOpen:          true,
		Width:           sidebarWidth,
		CurrentWidth:    sidebarWidth,
		TargetWidth:     sidebarWidth,
		AnimSpeed:       16.0,
		collapsedGroups: make(map[string]bool),
	}
}

func (sidebar *Sidebar) IsRight() bool {
	return sidebar.Position == "right"
}

// SetPosition sets the sidebar side ("left" or "right").
func (sidebar *Sidebar) SetPosition(pos string) {
	if pos == "right" {
		sidebar.Position = "right"
	} else {
		sidebar.Position = "left"
	}
}

// SetOpacity overrides the sidebar background opacity (0.0..1.0).
// Pass a negative value to follow the global window opacity.
func (sidebar *Sidebar) SetOpacity(op float32) {
	if op < 0 {
		sidebar.SidebarOpacity = -1
		return
	}
	if op > 1 {
		op = 1
	}
	sidebar.SidebarOpacity = op
}

// SetTopOffset sets the vertical offset reserved for a client-side title bar.
func (sidebar *Sidebar) SetTopOffset(y float32) {
	if y < 0 {
		y = 0
	}
	sidebar.TopOffset = y
}

func (sidebar *Sidebar) listTopY() float32 {
	return sidebar.TopOffset + sidebarListTopY
}

func (sidebar *Sidebar) originX(screenWidth float32) float32 {
	if sidebar.IsRight() {
		return screenWidth - sidebar.CurrentWidth
	}
	return 0
}

func (sidebar *Sidebar) maxWidth() float32 {
	if sidebar.Width > 0 {
		return sidebar.Width
	}
	return sidebarWidth
}

// SetConfigWidth updates the open width of the sidebar live.
func (sidebar *Sidebar) SetConfigWidth(w float32) {
	if w < 160 {
		w = 160
	} else if w > 360 {
		w = 360
	}
	sidebar.Width = w
	if sidebar.IsOpen {
		sidebar.TargetWidth = w
	}
}

// SetDefaultState applies a configured sidebar state ("pinned", "auto-hide", "closed").
func (sidebar *Sidebar) SetDefaultState(state string) {
	switch state {
	case "pinned":
		sidebar.State = SidebarPinned
		sidebar.IsOpen = true
		sidebar.TargetWidth = sidebar.maxWidth()
	case "closed":
		sidebar.State = SidebarClosed
		sidebar.IsOpen = false
		sidebar.TargetWidth = 0
	default:
		sidebar.State = SidebarAutoHide
	}
}

func (sidebar *Sidebar) IsPinned() bool {
	return sidebar.State == SidebarPinned
}

func (sidebar *Sidebar) IsClosedFixed() bool {
	return sidebar.State == SidebarClosed
}

// DraggingPane returns the pane ID currently being dragged from the sidebar, if active.
func (sidebar *Sidebar) DraggingPane() (int, bool) {
	if sidebar.dragActive && sidebar.draggingPaneID != 0 {
		return sidebar.draggingPaneID, true
	}
	return 0, false
}

func (sidebar *Sidebar) TerminalBounds(screenWidth, screenHeight float32) rl.Rectangle {
	top := sidebar.TopOffset + 8
	if sidebar.IsRight() {
		return rl.NewRectangle(8, top, screenWidth-sidebar.CurrentWidth-16, screenHeight-top-8)
	}
	left := sidebar.CurrentWidth + 8
	return rl.NewRectangle(left, top, screenWidth-left-8, screenHeight-top-8)
}

func (sidebar *Sidebar) GridBounds(screenWidth, screenHeight float32) rl.Rectangle {
	top := sidebar.TopOffset + 8
	if sidebar.IsRight() {
		return rl.NewRectangle(8, top, screenWidth-sidebar.TargetWidth-16, screenHeight-top-8)
	}
	left := sidebar.TargetWidth + 8
	return rl.NewRectangle(left, top, screenWidth-left-8, screenHeight-top-8)
}

// TogglePin mantém o botão interno da sidebar: fixa aberta ou volta ao
// comportamento automático.
func (sidebar *Sidebar) TogglePin() {
	if sidebar.State == SidebarPinned {
		sidebar.State = SidebarAutoHide
		return
	}
	sidebar.State = SidebarPinned
	sidebar.IsOpen = true
	sidebar.TargetWidth = sidebarWidth
}

// CycleState alterna entre automática, fixa aberta e fechada fixa.
func (sidebar *Sidebar) CycleState() SidebarState {
	switch sidebar.State {
	case SidebarPinned:
		sidebar.State = SidebarClosed
		sidebar.IsOpen = false
		sidebar.TargetWidth = 0
	case SidebarClosed:
		sidebar.State = SidebarAutoHide
	default:
		sidebar.State = SidebarPinned
		sidebar.IsOpen = true
		sidebar.TargetWidth = sidebarWidth
	}
	return sidebar.State
}

func (sidebar *Sidebar) Update() bool {
	prevOpen, prevPinned, prevState := sidebar.IsOpen, sidebar.IsPinned(), sidebar.State
	mouse := rl.GetMousePosition()

	toggleBtn := rl.NewRectangle(sidebarPadX, 14, 30, 30)
	if sidebar.CurrentWidth > 30 && rl.IsMouseButtonPressed(rl.MouseLeftButton) && rl.CheckCollisionPointRec(mouse, toggleBtn) {
		sidebar.TogglePin()
	}

	switch sidebar.State {
	case SidebarPinned:
		sidebar.IsOpen = true
	case SidebarClosed:
		sidebar.IsOpen = false
	default:
		keepWidth := sidebar.CurrentWidth
		if sidebar.TargetWidth > keepWidth {
			keepWidth = sidebar.TargetWidth
		}
		screenW := float32(rl.GetScreenWidth())
		if sidebar.IsRight() {
			sidebar.IsOpen = sidebar.draggingPaneID != 0 || (mouse.X <= screenW && mouse.X >= screenW-16) || (sidebar.IsOpen && mouse.X >= screenW-keepWidth-12)
		} else {
			sidebar.IsOpen = sidebar.draggingPaneID != 0 || (mouse.X >= 0 && mouse.X <= 16) || (sidebar.IsOpen && mouse.X <= keepWidth+12)
		}
	}

	if sidebar.IsOpen {
		sidebar.TargetWidth = sidebar.maxWidth()
	} else {
		sidebar.TargetWidth = 0
	}
	widthDiff := sidebar.TargetWidth - sidebar.CurrentWidth
	if widthDiff > -0.5 && widthDiff < 0.5 {
		sidebar.CurrentWidth = sidebar.TargetWidth
	} else {
		dt := rl.GetFrameTime()
		alpha := float32(1.0 - math.Exp(-float64(sidebar.AnimSpeed*dt)))
		sidebar.CurrentWidth += widthDiff * alpha
		if sidebar.CurrentWidth < 0 {
			sidebar.CurrentWidth = 0
		} else if sidebar.CurrentWidth > sidebar.maxWidth() {
			sidebar.CurrentWidth = sidebar.maxWidth()
		}
		rl.RequestRedraw()
	}

	return sidebar.IsOpen != prevOpen || sidebar.IsPinned() != prevPinned || sidebar.State != prevState
}

func (sidebar *Sidebar) Draw(font rl.Font, state DrawState) UIAction {
	var action UIAction

	screenWidth := float32(rl.GetScreenWidth())
	screenHeight := float32(rl.GetScreenHeight())
	baseX := sidebar.originX(screenWidth)

	bgAlpha := calcBgAlpha(state.Opacity)
	if sidebar.SidebarOpacity >= 0 {
		bgAlpha = uint8(sidebar.SidebarOpacity * 255)
	}

	// No modo automático, uma linha sutil indica que a sidebar abre pela borda.
	// No modo fechado fixo não há dica, pois o mouse é ignorado.
	if sidebar.CurrentWidth < 1 {
		if !sidebar.IsClosedFixed() {
			hintX := int32(0)
			if sidebar.IsRight() {
				hintX = int32(screenWidth) - 2
			}
			rl.DrawRectangle(hintX, 0, 2, int32(screenHeight), rl.NewColor(Theme.Accent.R, Theme.Accent.G, Theme.Accent.B, 90))
		}
		return action
	}

	mouse := rl.GetMousePosition()
	entries := buildSessionEntries(state.Items, state.ActivePaneID, state.TiledGroups)
	if len(state.CustomGroups) > 0 {
		present := make(map[string]bool, len(entries))
		for _, e := range entries {
			if e.IsGroup {
				present[e.Group.Key] = true
			}
		}
		for i, cg := range state.CustomGroups {
			if present[cg.Key] {
				continue
			}
			label := cg.Name
			if label == "" {
				label = cg.Key
			}
			entries = append(entries, SessionEntry{
				IsGroup: true,
				Group: SessionGroup{
					Key:      cg.Key,
					Label:    label,
					IsCustom: true,
					Color:    groupPalette[i%len(groupPalette)],
				},
			})
		}
	}
	pruneCollapsedGroups(sidebar.collapsedGroups, entries)

	inSidebar := mouse.X <= sidebar.CurrentWidth
	if sidebar.IsRight() {
		inSidebar = mouse.X >= baseX
	}

	if sidebar.draggingPaneID != 0 {
		if rl.IsMouseButtonDown(rl.MouseLeftButton) {
			dx := mouse.X - sidebar.dragStartPos.X
			dy := mouse.Y - sidebar.dragStartPos.Y
			if !sidebar.dragActive && (dx*dx+dy*dy) > 25 {
				sidebar.dragActive = true
			}
			if sidebar.dragActive {
				rl.RequestRedraw()
			}
		} else {
			if !sidebar.dragActive {
				action.SelectedPaneID = sidebar.draggingPaneID
			} else if inSidebar {
				target := sidebar.dropTargetGroup
				if target == "" {
					target = "__ungroup__"
				}
				action.MovePaneID = sidebar.draggingPaneID
				action.MoveToGroupKey = target
			} else {
				action.DropSplitPaneID = sidebar.draggingPaneID
				action.DropPos = mouse
			}
			sidebar.draggingPaneID = 0
			sidebar.dragActive = false
			sidebar.dragTitle = ""
		}
	}
	sidebar.dropTargetGroup = ""

	footerH := float32(48)
	if state.VaultEnabled {
		footerH = sidebarFooterHeight
	}
	maxListBottom := screenHeight - footerH
	contentHeight := sidebar.calcListContentHeight(entries) + 8
	sidebar.updateScrollOffset(mouse, baseX, maxListBottom, contentHeight)

	// Corta tudo que ultrapassar sidebar.CurrentWidth durante a animação de abrir/fechar
	rl.BeginScissorMode(int32(baseX), int32(sidebar.TopOffset), int32(sidebar.CurrentWidth), int32(screenHeight-sidebar.TopOffset))
	if sidebar.SidebarOpacity >= 0 {
		sbBG := Theme.ChromeFrame
		sbBG.A = uint8(sidebar.SidebarOpacity * 255)
		rl.DrawRectangleRec(rl.NewRectangle(baseX, sidebar.TopOffset, sidebar.CurrentWidth, screenHeight-sidebar.TopOffset), sbBG)
	}
	rl.SetBlendFactorsSeparate(0x0302, 0x0303, 0x0000, 0x0001, 0x8006, 0x8006)
	rl.BeginBlendMode(rl.BlendCustomSeparate)
	sidebar.drawHeader(font, baseX, mouse, bgAlpha, &action)
	sidebar.drawFooterBar(font, baseX, screenHeight, state.VaultEnabled, mouse, bgAlpha, &action)
	rl.EndBlendMode()
	rl.EndScissorMode()

	listTop := sidebar.listTopY()
	if maxListBottom > listTop {
		rl.BeginScissorMode(int32(baseX), int32(listTop), int32(sidebar.CurrentWidth), int32(maxListBottom-listTop))
		rl.SetBlendFactorsSeparate(0x0302, 0x0303, 0x0000, 0x0001, 0x8006, 0x8006)
		rl.BeginBlendMode(rl.BlendCustomSeparate)
		listMouse := mouse
		if mouse.Y < listTop || mouse.Y > maxListBottom || !inSidebar {
			listMouse = rl.NewVector2(-1000, -1000)
		}
		sidebar.drawSessionList(font, baseX, entries, state, listMouse, bgAlpha, &action)
		rl.EndBlendMode()
		rl.EndScissorMode()
	}

	if sidebar.dragActive && sidebar.dragTitle != "" {
		rl.SetBlendFactorsSeparate(0x0302, 0x0303, 0x0000, 0x0001, 0x8006, 0x8006)
		rl.BeginBlendMode(rl.BlendCustomSeparate)
		ghost := rl.NewRectangle(mouse.X+10, mouse.Y-14, 156, 28)
		rl.DrawRectangleRounded(ghost, 0.28, 6, Theme.Surface1)
		rl.DrawRectangleRoundedLinesEx(ghost, 0.28, 6, 1.2, Theme.Accent)
		drawTextVCentered(font, truncateLabel(sidebar.dragTitle, 16), ghost.X+10, ghost.Y, ghost.Height, 13, Theme.TextPrimary)
		rl.EndBlendMode()
	}

	return action
}

func calcBgAlpha(opacity float32) uint8 {
	a := math.Round(float64(opacity) * 255)
	if a < 0 {
		a = 0
	}
	if a > 255 {
		a = 255
	}
	return uint8(a)
}

func (sidebar *Sidebar) calcListContentHeight(entries []SessionEntry) float32 {
	totalHeight := float32(0)
	for _, entry := range entries {
		if entry.IsGroup {
			totalHeight += sidebarGroupHeaderH + 4
			if !sidebar.collapsedGroups[entry.Group.Key] {
				totalHeight += float32(len(entry.Group.MemberPos))*sidebarChildItemSpacing + 4
			}
		} else {
			totalHeight += sidebarItemSpacing
		}
	}
	return totalHeight
}

func (sidebar *Sidebar) updateScrollOffset(mouse rl.Vector2, baseX, maxListBottom, contentHeight float32) {
	listTop := sidebar.listTopY()
	visibleHeight := maxListBottom - listTop
	maxScroll := contentHeight - visibleHeight
	if maxScroll < 0 {
		maxScroll = 0
	}
	if mouse.X >= baseX && mouse.X <= baseX+sidebar.CurrentWidth && mouse.Y >= listTop && mouse.Y <= maxListBottom {
		wheel := rl.GetMouseWheelMove()
		if wheel != 0 {
			sidebar.scrollOffset -= wheel * 28
		}
	}
	if sidebar.scrollOffset < 0 {
		sidebar.scrollOffset = 0
	}
	if sidebar.scrollOffset > maxScroll {
		sidebar.scrollOffset = maxScroll
	}
}

func (sidebar *Sidebar) drawHeader(font rl.Font, baseX float32, mouse rl.Vector2, bgAlpha uint8, action *UIAction) {
	headerY := sidebar.TopOffset + 12
	const headerH = float32(32)

	labelFont := FontOr(Typography.Label, font)
	drawTextVCentered(labelFont, "Sessões", baseX+sidebarPadX+4, headerY, headerH, TypeLabelSm, Theme.OnChromeMuted)

	w := sidebar.maxWidth()
	pinBtn := rl.NewRectangle(baseX+w-sidebarPadX-28, headerY+2, 28, 28)
	addBtn := rl.NewRectangle(pinBtn.X-32, headerY+2, 28, 28)
	groupBtn := rl.NewRectangle(addBtn.X-32, headerY+2, 28, 28)

	groupHover := rl.CheckCollisionPointRec(mouse, groupBtn)
	groupCol := Theme.OnChromeMuted
	if groupHover {
		rl.DrawRectangleRounded(groupBtn, roundnessForRadius(groupBtn, 6), 6, Theme.ChromeHover)
		groupCol = Theme.Primary
	}
	DrawIconFolder(groupBtn.X+groupBtn.Width/2, groupBtn.Y+groupBtn.Height/2, 13, groupCol)
	if groupHover && rl.IsMouseButtonPressed(rl.MouseLeftButton) {
		action.NewCustomGroup = true
	}

	addHover := rl.CheckCollisionPointRec(mouse, addBtn)
	addCol := Theme.OnChromeMuted
	if addHover {
		rl.DrawRectangleRounded(addBtn, roundnessForRadius(addBtn, 6), 6, Theme.ChromeHover)
		addCol = Theme.Primary
	}
	DrawIconPlus(addBtn.X+addBtn.Width/2, addBtn.Y+addBtn.Height/2, 12, addCol)
	if addHover && rl.IsMouseButtonPressed(rl.MouseLeftButton) {
		action.NewSession = true
	}

	pinHover := rl.CheckCollisionPointRec(mouse, pinBtn)
	pinCol := Theme.OnChromeMuted
	pinR := roundnessForRadius(pinBtn, 6)
	if sidebar.IsPinned() {
		rl.DrawRectangleRounded(pinBtn, pinR, 6, Theme.ChromeActive)
		pinCol = Theme.Primary
	} else if pinHover {
		rl.DrawRectangleRounded(pinBtn, pinR, 6, Theme.ChromeHover)
		pinCol = Theme.OnChromeFrame
	}
	DrawIconSidebar(pinBtn.X+pinBtn.Width/2, pinBtn.Y+pinBtn.Height/2, 14, sidebar.IsPinned(), pinCol)
	if pinHover && rl.IsMouseButtonPressed(rl.MouseLeftButton) {
		sidebar.TogglePin()
	}
}

func (sidebar *Sidebar) drawSessionList(
	font rl.Font,
	baseX float32,
	entries []SessionEntry,
	state DrawState,
	mouse rl.Vector2,
	bgAlpha uint8,
	action *UIAction,
) float32 {
	nextY := sidebar.listTopY() - sidebar.scrollOffset
	totalSessions := len(state.Items)

	for _, entry := range entries {
		if entry.IsGroup {
			nextY = sidebar.drawSessionGroup(font, baseX, entry.Group, state, totalSessions, nextY, mouse, bgAlpha, action)
			continue
		}
		itemRect := rl.NewRectangle(baseX+sidebarPadX, nextY, sidebar.maxWidth()-sidebarPadX*2, sidebarItemHeight)
		sidebar.drawSessionItem(font, entry.Item, state.ActivePaneID, totalSessions, itemRect, 16, mouse, bgAlpha, action)
		nextY += sidebarItemSpacing
	}
	return nextY
}

func (sidebar *Sidebar) drawSessionGroup(
	font rl.Font,
	baseX float32,
	group SessionGroup,
	state DrawState,
	totalSessions int,
	posY float32,
	mouse rl.Vector2,
	bgAlpha uint8,
	action *UIAction,
) float32 {
	collapsed := sidebar.collapsedGroups[group.Key]
	headerRect := rl.NewRectangle(baseX+sidebarPadX, posY, sidebar.maxWidth()-sidebarPadX*2, sidebarGroupHeaderH)
	hovered := rl.CheckCollisionPointRec(mouse, headerRect)

	if hovered || (collapsed && group.HasActive) {
		headerBg := Theme.Surface1
		headerBg.A = bgAlpha
		rl.DrawRectangleRounded(headerRect, 0.26, 6, headerBg)
	}
	if sidebar.dragActive && hovered && group.Key != "" {
		sidebar.dropTargetGroup = group.Key
		rl.DrawRectangleRoundedLinesEx(headerRect, 0.26, 6, 1.5, Theme.Accent)
	}

	iconX := headerRect.X + 14
	iconY := headerRect.Y + headerRect.Height/2
	if group.IsCustom {
		DrawIconLayers(iconX, iconY, 13, group.Color)
	} else {
		DrawIconFolder(iconX, iconY, 13, group.Color)
	}

	if state.RenamingGroupKey == group.Key {
		editRect := rl.NewRectangle(headerRect.X+26, headerRect.Y+4, headerRect.Width-30, headerRect.Height-8)
		DrawInputBox(font, editRect, state.RenameBuffer, "", true, false)
	} else {
		tileBtnRect := rl.NewRectangle(headerRect.X+headerRect.Width-46, headerRect.Y+5, 20, 22)
		addBtnRect := rl.NewRectangle(headerRect.X+headerRect.Width-24, headerRect.Y+5, 20, 22)
		tileHovered := rl.CheckCollisionPointRec(mouse, tileBtnRect)
		addHovered := rl.CheckCollisionPointRec(mouse, addBtnRect)

		textColor := Theme.TextMuted
		if group.HasActive || hovered {
			textColor = Theme.TextPrimary
		}
		labelText := truncateLabel(group.Label, 13)
		drawTextVCentered(font, labelText, headerRect.X+26, headerRect.Y, headerRect.Height, 13, textColor)

		if hovered || group.IsTiled {
			tileIconCol := Theme.TextMuted
			if group.IsTiled {
				rl.DrawRectangleRounded(tileBtnRect, 0.28, 6, Theme.AccentSoft)
				tileIconCol = Theme.Accent
			} else if tileHovered {
				rl.DrawRectangleRounded(tileBtnRect, 0.28, 6, Theme.Surface2)
				tileIconCol = Theme.TextPrimary
			}
			DrawIconTile(tileBtnRect.X+tileBtnRect.Width/2, tileBtnRect.Y+tileBtnRect.Height/2, 11, tileIconCol)
		}

		if hovered {
			if addHovered {
				rl.DrawRectangleRounded(addBtnRect, 0.28, 6, Theme.Surface2)
			}
			DrawIconPlus(addBtnRect.X+addBtnRect.Width/2, addBtnRect.Y+addBtnRect.Height/2, 11, Theme.Success)
		}

		if rl.IsMouseButtonPressed(rl.MouseLeftButton) {
			if tileHovered {
				action.ToggleTileGroup = group.Key
			} else if addHovered {
				action.NewSessionGroup = group.Key
				sidebar.collapsedGroups[group.Key] = false
			} else if hovered {
				now := time.Now()
				if group.IsCustom && sidebar.lastGroupClickID == group.Key && now.Sub(sidebar.lastGroupClickAt) <= doubleClickWindow {
					action.StartRenameKey = group.Key
					sidebar.lastGroupClickID = ""
				} else {
					sidebar.collapsedGroups[group.Key] = !collapsed
					sidebar.lastGroupClickAt = now
					sidebar.lastGroupClickID = group.Key
				}
			}
		}
	}

	nextY := posY + sidebarGroupHeaderH + 4
	if collapsed {
		return nextY
	}

	for _, memberPos := range group.MemberPos {
		childRect := rl.NewRectangle(baseX+sidebarPadX+16, nextY, sidebar.maxWidth()-sidebarPadX*2-16, sidebarChildItemHeight)
		sidebar.drawSessionItem(font, state.Items[memberPos], state.ActivePaneID, totalSessions, childRect, 14, mouse, bgAlpha, action)
		nextY += sidebarChildItemSpacing
	}

	return nextY + 4
}

func (sidebar *Sidebar) drawSessionItem(
	font rl.Font,
	item SessionItem,
	activePaneID int,
	totalSessions int,
	itemRect rl.Rectangle,
	maxRunes int,
	mouse rl.Vector2,
	bgAlpha uint8,
	action *UIAction,
) {
	hovered := rl.CheckCollisionPointRec(mouse, itemRect)
	isActive := item.ID == activePaneID

	itemR := roundnessForRadius(itemRect, 6)
	if isActive {
		rl.DrawRectangleRounded(itemRect, itemR, 8, WithUIOpacity(Theme.ChromeActive))
		rl.DrawRectangleRoundedLinesEx(itemRect, itemR, 8, 1, Theme.OutlineVariant)
	} else if hovered {
		hoverBg := Theme.ChromeHover
		hoverBg.A = bgAlpha
		rl.DrawRectangleRounded(itemRect, itemR, 8, hoverBg)
	}

	textColor := Theme.OnChromeMuted
	iconColor := Theme.OnChromeMuted
	if isActive {
		textColor = Theme.OnChromeActive
		iconColor = Theme.Primary
	} else if hovered {
		textColor = Theme.OnChromeFrame
	}

	DrawSessionActivityIcon(itemRect.X+15, itemRect.Y+itemRect.Height/2, 11, item.Process, iconColor)
	dispTitle := truncateLabel(item.Title, maxRunes)
	drawTextVCentered(font, dispTitle, itemRect.X+27, itemRect.Y, itemRect.Height, 13, textColor)

	closeBtnRect := rl.NewRectangle(itemRect.X+itemRect.Width-24, itemRect.Y+(itemRect.Height-20)/2, 20, 20)
	closeHovered := rl.CheckCollisionPointRec(mouse, closeBtnRect)
	showClose := totalSessions > 1 && (hovered || isActive || closeHovered)

	if item.IsBusy && !showClose {
		pulse := float32((math.Sin(rl.GetTime()*5.0) + 1.0) * 0.5)
		cx := itemRect.X + itemRect.Width - 14
		cy := itemRect.Y + itemRect.Height/2
		ringCol := rl.NewColor(Theme.Success.R, Theme.Success.G, Theme.Success.B, uint8(40+110*pulse))
		rl.DrawCircleV(rl.NewVector2(cx, cy), 4.0+2.5*pulse, ringCol)
		rl.DrawCircleV(rl.NewVector2(cx, cy), 2.8, Theme.Success)
	}

	if showClose {
		closeColor := Theme.TextMuted
		if closeHovered {
			rl.DrawRectangleRounded(closeBtnRect, 0.35, 6, rl.NewColor(243, 139, 168, 45))
			closeColor = Theme.Danger
		}
		DrawIconClose(closeBtnRect.X+closeBtnRect.Width/2, closeBtnRect.Y+closeBtnRect.Height/2, 9, closeColor)
	}

	if item.ProgressState > 0 {
		barW := itemRect.Width - 16
		barX := itemRect.X + 8
		barY := itemRect.Y + itemRect.Height - 3
		barCol := Theme.Accent
		if item.ProgressState == 2 {
			barCol = Theme.Danger
		} else if item.ProgressState == 4 {
			barCol = Theme.Warning
		}
		var fillW float32
		if item.ProgressState == 3 {
			pulse := float32((math.Sin(rl.GetTime()*4.0) + 1.0) * 0.5)
			segW := barW * 0.35
			rl.DrawRectangleRounded(rl.NewRectangle(barX+pulse*(barW-segW), barY, segW, 2), 0.5, 2, barCol)
		} else {
			pct := float32(item.ProgressValue) / 100.0
			if pct < 0 {
				pct = 0
			} else if pct > 1 {
				pct = 1
			}
			fillW = barW * pct
			if fillW > 0 {
				rl.DrawRectangleRounded(rl.NewRectangle(barX, barY, fillW, 2), 0.5, 2, barCol)
			}
		}
	}

	if rl.IsMouseButtonPressed(rl.MouseLeftButton) {
		if totalSessions > 1 && closeHovered {
			action.ClosePaneID = item.ID
		} else if hovered {
			sidebar.draggingPaneID = item.ID
			sidebar.dragStartPos = mouse
			sidebar.dragActive = false
			sidebar.dragTitle = item.Title
		}
	}
}

func (sidebar *Sidebar) drawFooterBar(font rl.Font, baseX, screenHeight float32, vaultEnabled bool, mouse rl.Vector2, bgAlpha uint8, action *UIAction) {
	w := sidebar.maxWidth() - sidebarPadX*2
	labelFont := FontOr(Typography.Label, font)
	monoFont := FontOr(Typography.MonoMedium, font)

	drawRow := func(y float32, label, shortcut string, drawIcon func(cx, cy float32, col rl.Color)) bool {
		r := rl.NewRectangle(baseX+sidebarPadX, y, w, 32)
		hovered := rl.CheckCollisionPointRec(mouse, r)
		bg := WithUIOpacity(Theme.QuickBar)
		if hovered {
			bg = WithUIOpacity(Theme.ChromeActive)
		}
		rad := roundnessForRadius(r, 6)
		rl.DrawRectangleRounded(r, rad, 8, bg)
		rl.DrawRectangleRoundedLinesEx(r, rad, 8, 1, Theme.OutlineVariant)

		iconCol := Theme.OnChromeMuted
		textCol := Theme.OnChromeFrame
		if hovered {
			iconCol = Theme.OnChromeActive
			textCol = Theme.OnChromeActive
		}
		drawIcon(r.X+15, r.Y+r.Height/2, iconCol)
		drawTextVCentered(labelFont, label, r.X+28, r.Y, r.Height, TypeLabelLg, textCol)

		scSz := rl.MeasureTextEx(monoFont, shortcut, TypeMonoSm, 0)
		drawTextVCentered(monoFont, shortcut, r.X+r.Width-scSz.X-10, r.Y, r.Height, TypeMonoSm, Theme.OnChromeMuted)

		return hovered && rl.IsMouseButtonPressed(rl.MouseLeftButton)
	}

	if vaultEnabled {
		if drawRow(screenHeight-78, "Cofre de senhas", "^P", func(cx, cy float32, col rl.Color) { DrawIconFolder(cx, cy, 13, col) }) {
			action.OpenVault = true
		}
	}
	if drawRow(screenHeight-40, "Configurações", "^,", func(cx, cy float32, col rl.Color) { DrawIconGear(cx, cy, 13, col) }) {
		action.OpenSettings = true
	}
}
