package ui

import (
	rl "gemtty/internal/gfx"
)

func lerpColor(a, b rl.Color, t float32) rl.Color {
	return rl.NewColor(
		uint8(float32(a.R)+(float32(b.R)-float32(a.R))*t+0.5),
		uint8(float32(a.G)+(float32(b.G)-float32(a.G))*t+0.5),
		uint8(float32(a.B)+(float32(b.B)-float32(a.B))*t+0.5),
		uint8(float32(a.A)+(float32(b.A)-float32(a.A))*t+0.5),
	)
}

func (modal *SettingsModal) drawToggleSwitch(id string, rect rl.Rectangle, on bool, mouse rl.Vector2) bool {
	if modal.toggleAnim == nil {
		modal.toggleAnim = make(map[string]float32)
	}
	target := float32(0)
	if on {
		target = 1
	}
	cur, ok := modal.toggleAnim[id]
	if !ok {
		cur = target
	}
	diff := target - cur
	if diff > 0.005 || diff < -0.005 {
		dt := rl.GetFrameTime()
		if dt <= 0 || dt > 0.05 {
			dt = 0.016
		}
		step := dt / 0.09 // 90ms state-change rhythm from GhostShell design system
		if diff > 0 {
			cur += step
			if cur > target {
				cur = target
			}
		} else {
			cur -= step
			if cur < target {
				cur = target
			}
		}
		rl.RequestRedraw()
	} else {
		cur = target
	}
	modal.toggleAnim[id] = cur

	// Ease-out curve: 1 - (1 - t)^2
	inv := 1 - cur
	eased := 1 - inv*inv

	hovered := rl.CheckCollisionPointRec(mouse, rect)
	offBG := Theme.SurfaceContainerHigh
	onBG := Theme.Primary
	if hovered {
		offBG = Theme.SurfaceContainerHighest
		onBG = Theme.Secondary
	}
	bg := lerpColor(offBG, onBG, eased)
	rl.DrawRectangleRounded(rect, 1.0, 12, bg)
	if eased < 0.99 {
		border := Theme.OutlineVariant
		border.A = uint8(float32(border.A) * (1 - eased))
		rl.DrawRectangleRoundedLinesEx(rect, 1.0, 12, 1, border)
	}

	knobR := (rect.Height - 6) * 0.5
	leftX := rect.X + knobR + 3
	rightX := rect.X + rect.Width - knobR - 3
	knobX := leftX + (rightX-leftX)*eased
	knobY := rect.Y + rect.Height*0.5
	knobCol := lerpColor(Theme.OnChromeMuted, rl.NewColor(255, 255, 255, 255), eased)
	rl.DrawCircleV(rl.NewVector2(knobX, knobY), knobR, knobCol)

	return hovered && rl.IsMouseButtonPressed(rl.MouseLeftButton)
}

func drawSettingsSectionHeader(headFont, bodyFont rl.Font, x, y float32, title, subtitle string) float32 {
	rl.DrawTextEx(headFont, title, rl.NewVector2(x, y), TypeTitleMd, 0, Theme.OnChromeFrame)
	y += 22
	rl.DrawTextEx(bodyFont, subtitle, rl.NewVector2(x, y), TypeBodySm, 0, Theme.OnChromeMuted)
	return y + 22
}

func drawSettingsCardBg(rect rl.Rectangle) {
	r := roundnessForRadius(rect, 8)
	rl.DrawRectangleRounded(rect, r, 10, WithUIOpacity(Theme.SurfaceContainerLow))
	rl.DrawRectangleRoundedLinesEx(rect, r, 10, 1, Theme.OutlineVariant)
}

func drawSettingsRowText(bodyFont rl.Font, x, y, h float32, title, desc string) {
	rl.DrawTextEx(bodyFont, title, rl.NewVector2(x, y+11), TypeBodyMd, 0, Theme.OnChromeFrame)
	rl.DrawTextEx(bodyFont, desc, rl.NewVector2(x, y+30), TypeBodySm, 0, Theme.OnChromeMuted)
}

func drawBoolRow(font rl.Font, x, y, w float32, label string, current bool, mouse rl.Vector2, onChange func(bool)) {
	rl.DrawTextEx(font, label, rl.NewVector2(x, y+6), 14, 0, Theme.TextPrimary)
	btnLabel := "Desativado"
	if current {
		btnLabel = "Ativado"
	}
	if drawOptionButton(font, rl.NewRectangle(x+w-110, y, 110, 28), btnLabel, current, mouse) {
		onChange(!current)
	}
}

func (modal *SettingsModal) drawFontDropdown(font rl.Font, triggerRect rl.Rectangle, fontFamily string, availableFonts []string, mouse rl.Vector2, action *SettingsAction) {
	options := make([]string, 0, len(availableFonts)+1)
	options = append(options, "")
	options = append(options, availableFonts...)

	itemH := float32(28)
	maxVisible := 6
	visible := len(options)
	if visible > maxVisible {
		visible = maxVisible
	}
	dropH := float32(visible)*itemH + 8
	dropRect := rl.NewRectangle(triggerRect.X, triggerRect.Y+triggerRect.Height+4, triggerRect.Width, dropH)

	if rl.CheckCollisionPointRec(mouse, dropRect) {
		if wheel := rl.GetMouseWheelMove(); wheel != 0 {
			modal.FontScrollOffset -= int(wheel)
		}
	}
	maxOff := len(options) - visible
	if maxOff < 0 {
		maxOff = 0
	}
	if modal.FontScrollOffset < 0 {
		modal.FontScrollOffset = 0
	}
	if modal.FontScrollOffset > maxOff {
		modal.FontScrollOffset = maxOff
	}

	rl.DrawRectangleRounded(dropRect, 0.12, 6, Theme.Surface0)
	rl.DrawRectangleRoundedLinesEx(dropRect, 0.12, 6, 1, Theme.BorderSubtle)

	for i := 0; i < visible; i++ {
		opt := options[modal.FontScrollOffset+i]
		label := opt
		if label == "" {
			label = "Padrao (Embutida)"
		}
		r := rl.NewRectangle(dropRect.X+4, dropRect.Y+4+float32(i)*itemH, dropRect.Width-8, itemH-2)
		hov := rl.CheckCollisionPointRec(mouse, r)
		active := opt == fontFamily
		if active {
			rl.DrawRectangleRounded(r, 0.25, 4, Theme.AccentSoft)
		} else if hov {
			rl.DrawRectangleRounded(r, 0.25, 4, Theme.Surface2)
		}
		drawTextVCentered(font, truncateLabel(label, 24), r.X+8, r.Y, r.Height, 13, Theme.TextPrimary)
		if rl.IsMouseButtonPressed(rl.MouseLeftButton) && hov {
			val := opt
			action.SetFontFamily = &val
			modal.FontDropdownOpen = false
		}
	}
}

func drawSettingsFooter(font rl.Font, boxRect rl.Rectangle, mouse rl.Vector2, action *SettingsAction) {
	footerY := boxRect.Y + boxRect.Height - 48
	saveBtn := rl.NewRectangle(boxRect.X+24, footerY, 170, 32)
	if DrawButton(font, saveBtn, "Salvar Config", true, rl.CheckCollisionPointRec(mouse, saveBtn)) {
		action.SaveConfig = true
	}
	closeBtn := rl.NewRectangle(boxRect.X+boxRect.Width-124, footerY, 100, 32)
	if DrawButton(font, closeBtn, "Fechar", false, rl.CheckCollisionPointRec(mouse, closeBtn)) {
		action.Close = true
	}
}

func drawOptionButton(font rl.Font, rect rl.Rectangle, label string, active bool, mouse rl.Vector2) bool {
	return DrawButton(font, rect, label, active, rl.CheckCollisionPointRec(mouse, rect))
}
