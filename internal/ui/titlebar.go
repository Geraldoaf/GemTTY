package ui

import (
	rl "gemtty/internal/gfx"
)

// TitleBarHeight is the logical height of the Flange CSD title bar when active.
const TitleBarHeight = float32(34)

// DrawTitleBar renders a minimal client-side decoration (CSD) title bar using
// libflange window controls, with buttons positioned on the left or right.
// Returns true if the user clicked the close button.
func DrawTitleBar(font rl.Font, title, buttonsPosition string) bool {
	screenW := float32(rl.GetScreenWidth())
	mouse := rl.GetMousePosition()
	labelFont := FontOr(Typography.Label, font)

	// Centered window title
	tSz := rl.MeasureTextEx(labelFont, title, TypeLabelSm, TrackLabelSm)
	rl.DrawTextEx(
		labelFont,
		title,
		rl.NewVector2((screenW-tSz.X)*0.5, (TitleBarHeight-tSz.Y)*0.5),
		TypeLabelSm,
		TrackLabelSm,
		Theme.OnChromeMuted,
	)

	// Subtle bottom divider separating title bar from workspace
	rl.DrawLineEx(
		rl.NewVector2(0, TitleBarHeight),
		rl.NewVector2(screenW, TitleBarHeight),
		1,
		Theme.OutlineVariant,
	)

	const btnW = float32(38)
	const btnH = float32(26)
	btnY := (TitleBarHeight - btnH) * 0.5

	drawControl := func(rect rl.Rectangle, glyph string, isClose bool) bool {
		hovered := rl.CheckCollisionPointRec(mouse, rect)
		fg := Theme.OnChromeMuted
		if hovered {
			bg := WithUIOpacity(Theme.ChromeHover)
			fg = Theme.OnChromeFrame
			if isClose {
				bg = rl.NewColor(0xE0, 0x6C, 0x75, 220)
				fg = rl.NewColor(255, 255, 255, 255)
			}
			rl.DrawRectangleRounded(rect, roundnessForRadius(rect, 6), 6, bg)
		}
		gSz := rl.MeasureTextEx(labelFont, glyph, TypeBodyMd, 0)
		rl.DrawTextEx(
			labelFont,
			glyph,
			rl.NewVector2(rect.X+(rect.Width-gSz.X)*0.5, rect.Y+(rect.Height-gSz.Y)*0.5),
			TypeBodyMd,
			0,
			fg,
		)
		return hovered && rl.IsMouseButtonPressed(rl.MouseLeftButton)
	}

	closeRequested := false
	if buttonsPosition == "left" {
		pad := float32(8)
		closeRect := rl.NewRectangle(pad, btnY, btnW, btnH)
		minRect := rl.NewRectangle(closeRect.X+btnW+2, btnY, btnW, btnH)
		maxRect := rl.NewRectangle(minRect.X+btnW+2, btnY, btnW, btnH)

		if drawControl(closeRect, "x", true) {
			closeRequested = true
		}
		if drawControl(minRect, "-", false) {
			rl.MinimizeWindow()
		}
		if drawControl(maxRect, "□", false) {
			rl.ToggleMaximizeWindow()
		}
	} else {
		pad := float32(8)
		closeRect := rl.NewRectangle(screenW-pad-btnW, btnY, btnW, btnH)
		maxRect := rl.NewRectangle(closeRect.X-btnW-2, btnY, btnW, btnH)
		minRect := rl.NewRectangle(maxRect.X-btnW-2, btnY, btnW, btnH)

		if drawControl(minRect, "-", false) {
			rl.MinimizeWindow()
		}
		if drawControl(maxRect, "□", false) {
			rl.ToggleMaximizeWindow()
		}
		if drawControl(closeRect, "x", true) {
			closeRequested = true
		}
	}

	return closeRequested
}
