package ui

import (
	"gemtty/internal/config"
	"strings"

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
	y += float32(int(22*UIScale + 0.5))
	rl.DrawTextEx(bodyFont, subtitle, rl.NewVector2(x, y), TypeBodySm, 0, Theme.OnChromeMuted)
	return y + float32(int(22*UIScale+0.5))
}

func drawSettingsCardBg(rect rl.Rectangle) {
	r := roundnessForRadius(rect, 8)
	rl.DrawRectangleRounded(rect, r, 10, WithUIOpacity(Theme.SurfaceContainerLow))
	rl.DrawRectangleRoundedLinesEx(rect, r, 10, 1, Theme.OutlineVariant)
}

func drawSettingsRowText(bodyFont rl.Font, x, y, h float32, title, desc string) {
	rl.DrawTextEx(bodyFont, title, rl.NewVector2(x, y+h*0.18), TypeBodyMd, 0, Theme.OnChromeFrame)
	rl.DrawTextEx(bodyFont, desc, rl.NewVector2(x, y+h*0.52), TypeBodySm, 0, Theme.OnChromeMuted)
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

func (modal *SettingsModal) unloadFontPreview() {
	if modal.previewFont.Texture.ID != 0 {
		rl.UnloadFont(modal.previewFont)
		modal.previewFont = rl.Font{}
	}
	modal.previewFamily = ""
	modal.previewStyle = ""
	modal.previewSize = 0
}

func styleToWeightItalic(style string) (uint32, bool) {
	low := strings.ToLower(strings.TrimSpace(style))
	italic := strings.Contains(low, "italic") || strings.Contains(low, "oblique")
	weight := uint32(400)
	switch {
	case strings.Contains(low, "thin") || strings.Contains(low, "hairline"):
		weight = 100
	case strings.Contains(low, "extralight") || strings.Contains(low, "extra light") || strings.Contains(low, "ultralight"):
		weight = 200
	case strings.Contains(low, "light"):
		weight = 300
	case strings.Contains(low, "medium"):
		weight = 500
	case strings.Contains(low, "semibold") || strings.Contains(low, "semi bold") || strings.Contains(low, "demibold"):
		weight = 600
	case strings.Contains(low, "extrabold") || strings.Contains(low, "extra bold") || strings.Contains(low, "ultrabold"):
		weight = 800
	case strings.Contains(low, "black") || strings.Contains(low, "heavy"):
		weight = 900
	case strings.Contains(low, "bold"):
		weight = 700
	}
	return weight, italic
}

func drawScrollbar(track rl.Rectangle, scroll, maxScroll, viewportH, contentH float32) {
	if maxScroll <= 0 || contentH <= 0 || track.Height <= 8 {
		return
	}
	ratio := viewportH / contentH
	if ratio > 1 {
		ratio = 1
	}
	thumbH := track.Height * ratio
	if thumbH < 24 {
		thumbH = 24
	}
	if thumbH > track.Height {
		thumbH = track.Height
	}
	progress := scroll / maxScroll
	if progress < 0 {
		progress = 0
	}
	if progress > 1 {
		progress = 1
	}
	thumbY := track.Y + (track.Height-thumbH)*progress
	thumb := rl.NewRectangle(track.X, thumbY, track.Width, thumbH)
	rl.DrawRectangleRounded(thumb, 1.0, 6, Theme.OutlineVariant)
}

func (modal *SettingsModal) drawFontPickerModal(
	titleFont, bodyFont, labelFont, monoFont rl.Font,
	bounds rl.Rectangle,
	cfg *config.Config,
	availableFonts []string,
	listFontStyles func(string) []string,
	mouse rl.Vector2,
	action *SettingsAction,
) {
	target := modal.FontPickerTarget
	if target == "" {
		return
	}

	// Scrim backdrop
	scrim := Theme.Scrim
	if scrim.A == 0 {
		scrim = rl.NewColor(0, 0, 0, 150)
	}
	rl.DrawRectangleRec(bounds, scrim)

	modalW := bounds.Width - 36
	if modalW > 720 {
		modalW = 720
	}
	if modalW < 380 {
		modalW = 380
	}
	modalH := bounds.Height - 36
	if modalH > 520 {
		modalH = 520
	}
	if modalH < 340 {
		modalH = 340
	}
	mRect := rl.NewRectangle(
		bounds.X+(bounds.Width-modalW)*0.5,
		bounds.Y+(bounds.Height-modalH)*0.5,
		modalW,
		modalH,
	)

	// Close when clicking outside the modal
	if rl.IsMouseButtonPressed(rl.MouseLeftButton) && !rl.CheckCollisionPointRec(mouse, mRect) {
		modal.FontPickerTarget = ""
		modal.FontPickerSearch = ""
		modal.unloadFontPreview()
		return
	}

	DrawShadow(mRect, 0.45)
	mRad := roundnessForRadius(mRect, 12)
	rl.DrawRectangleRounded(mRect, mRad, 10, Theme.SurfaceContainerLow)
	rl.DrawRectangleRoundedLinesEx(mRect, mRad, 10, 1, Theme.OutlineVariant)

	pad := float32(20)
	title := "Selecionar fonte"
	defaultLabel := "Padrão (JetBrains Mono)"
	showStyles := true
	showSize := true
	switch target {
	case "ui":
		title = "Selecionar fonte da interface"
		defaultLabel = "Padrão (Geist)"
	case "ui_mono":
		title = "Selecionar fonte mono da interface"
		defaultLabel = "Padrão (Geist Mono)"
	}

	// Header with title and compact search box on the right
	rl.DrawTextEx(titleFont, title, rl.NewVector2(mRect.X+pad, mRect.Y+20), TypeTitleMd, 0, Theme.OnChromeFrame)
	searchW := float32(220)
	if mRect.Width < 500 {
		searchW = 160
	}
	searchRect := rl.NewRectangle(mRect.X+mRect.Width-pad-searchW, mRect.Y+14, searchW, 30)
	DrawInputBox(bodyFont, searchRect, modal.FontPickerSearch, "Filtrar fontes...", true, false)

	// Filter families
	query := strings.ToLower(strings.TrimSpace(modal.FontPickerSearch))
	filtered := make([]string, 0, len(availableFonts)+1)
	if query == "" || strings.Contains(strings.ToLower(defaultLabel), query) || strings.Contains("padrão", query) || strings.Contains("padrao", query) {
		filtered = append(filtered, "")
	}
	for _, fam := range availableFonts {
		if fam == "" {
			continue
		}
		if query == "" || strings.Contains(strings.ToLower(fam), query) {
			filtered = append(filtered, fam)
		}
	}

	// Vertical layout: columns | sample box | footer
	bodyY := mRect.Y + 56
	footerH := float32(56)
	sampleH := float32(114)
	const colHeaderH = float32(22)
	const itemH = float32(28)
	const colGap = float32(12)

	sampleBlockTop := mRect.Y + mRect.Height - footerH - sampleH - colHeaderH - 12
	colsH := sampleBlockTop - bodyY - 12
	if colsH < 120 {
		colsH = 120
	}

	totalColsW := mRect.Width - pad*2
	var leftW, styleW, sizeW float32
	if showSize {
		leftW = (totalColsW - colGap*2) * 0.44
		styleW = (totalColsW - colGap*2) * 0.34
		sizeW = totalColsW - colGap*2 - leftW - styleW
	} else {
		leftW = (totalColsW - colGap) * 0.58
		styleW = totalColsW - colGap - leftW
	}

	// Column 1: Fonte
	famRect := rl.NewRectangle(mRect.X+pad, bodyY+colHeaderH, leftW, colsH-colHeaderH)
	rl.DrawTextEx(labelFont, "Fonte:", rl.NewVector2(famRect.X+2, bodyY), TypeLabelSm, 0, Theme.OnChromeMuted)
	famRad := roundnessForRadius(famRect, 8)
	rl.DrawRectangleRounded(famRect, famRad, 8, Theme.Surface)
	rl.DrawRectangleRoundedLinesEx(famRect, famRad, 8, 1, Theme.OutlineVariant)

	famMaxVisible := int((famRect.Height - 8) / itemH)
	if famMaxVisible < 1 {
		famMaxVisible = 1
	}
	if rl.CheckCollisionPointRec(mouse, famRect) {
		if wheel := rl.GetMouseWheelMove(); wheel != 0 {
			modal.FontPickerScroll -= int(wheel)
		}
	}
	famMaxOff := len(filtered) - famMaxVisible
	if famMaxOff < 0 {
		famMaxOff = 0
	}
	if modal.FontPickerScroll < 0 {
		modal.FontPickerScroll = 0
	}
	if modal.FontPickerScroll > famMaxOff {
		modal.FontPickerScroll = famMaxOff
	}

	// Keyboard navigation (Up/Down) through filtered font families
	if modal.fontPickerMoveDelta != 0 && len(filtered) > 0 {
		curIdx := 0
		for i, f := range filtered {
			if f == modal.FontPickerFamily {
				curIdx = i
				break
			}
		}
		nextIdx := curIdx + modal.fontPickerMoveDelta
		if nextIdx < 0 {
			nextIdx = 0
		}
		if nextIdx >= len(filtered) {
			nextIdx = len(filtered) - 1
		}
		modal.fontPickerMoveDelta = 0
		if nextIdx != curIdx {
			modal.FontPickerFamily = filtered[nextIdx]
			if nextIdx < modal.FontPickerScroll {
				modal.FontPickerScroll = nextIdx
			} else if nextIdx >= modal.FontPickerScroll+famMaxVisible {
				modal.FontPickerScroll = nextIdx - famMaxVisible + 1
			}
			if showStyles {
				if listFontStyles != nil {
					modal.FontPickerStyles = listFontStyles(modal.FontPickerFamily)
				} else {
					modal.FontPickerStyles = []string{"Regular"}
				}
				if len(modal.FontPickerStyles) == 0 {
					modal.FontPickerStyles = []string{"Regular"}
				}
				found := false
				for _, s := range modal.FontPickerStyles {
					if strings.EqualFold(s, modal.FontPickerStyle) {
						modal.FontPickerStyle = s
						found = true
						break
					}
				}
				if !found {
					modal.FontPickerStyle = modal.FontPickerStyles[0]
				}
				modal.FontPickerStyleScroll = 0
			}
		}
	}

	for i := 0; i < famMaxVisible && modal.FontPickerScroll+i < len(filtered); i++ {
		opt := filtered[modal.FontPickerScroll+i]
		label := opt
		if label == "" {
			label = defaultLabel
		}
		r := rl.NewRectangle(famRect.X+4, famRect.Y+4+float32(i)*itemH, famRect.Width-8, itemH-2)
		hov := rl.CheckCollisionPointRec(mouse, r)
		active := opt == modal.FontPickerFamily
		if active {
			rl.DrawRectangleRounded(r, roundnessForRadius(r, 6), 6, Theme.ChromeActive)
		} else if hov {
			rl.DrawRectangleRounded(r, roundnessForRadius(r, 6), 6, Theme.ChromeHover)
		}
		tc := Theme.OnChromeFrame
		if active {
			tc = Theme.OnChromeActive
		}
		maxChars := int((r.Width - 16) / 7)
		if maxChars < 12 {
			maxChars = 12
		}
		drawTextVCentered(bodyFont, truncateLabel(label, maxChars), r.X+10, r.Y, r.Height, 13, tc)
		if hov && rl.IsMouseButtonPressed(rl.MouseLeftButton) {
			modal.FontPickerFamily = opt
			if showStyles {
				if listFontStyles != nil {
					modal.FontPickerStyles = listFontStyles(opt)
				} else {
					modal.FontPickerStyles = []string{"Regular"}
				}
				if len(modal.FontPickerStyles) == 0 {
					modal.FontPickerStyles = []string{"Regular"}
				}
				found := false
				for _, s := range modal.FontPickerStyles {
					if strings.EqualFold(s, modal.FontPickerStyle) {
						modal.FontPickerStyle = s
						found = true
						break
					}
				}
				if !found {
					modal.FontPickerStyle = modal.FontPickerStyles[0]
				}
				modal.FontPickerStyleScroll = 0
			}
		}
	}

	if famMaxOff > 0 {
		drawScrollbar(
			rl.NewRectangle(famRect.X+famRect.Width-6, famRect.Y+4, 4, famRect.Height-8),
			float32(modal.FontPickerScroll), float32(famMaxOff),
			float32(famMaxVisible), float32(len(filtered)),
		)
	}

	// Column 2: Estilo da fonte (always visible)
	if showStyles {
		// Column 2: Estilo da fonte
		styleX := famRect.X + famRect.Width + colGap
		styleRect := rl.NewRectangle(styleX, bodyY+colHeaderH, styleW, colsH-colHeaderH)
		rl.DrawTextEx(labelFont, "Estilo da fonte:", rl.NewVector2(styleRect.X+2, bodyY), TypeLabelSm, 0, Theme.OnChromeMuted)
		stRad := roundnessForRadius(styleRect, 8)
		rl.DrawRectangleRounded(styleRect, stRad, 8, Theme.Surface)
		rl.DrawRectangleRoundedLinesEx(styleRect, stRad, 8, 1, Theme.OutlineVariant)

		styles := modal.FontPickerStyles
		if len(styles) == 0 {
			styles = []string{"Regular"}
		}
		stMaxVisible := int((styleRect.Height - 8) / itemH)
		if stMaxVisible < 1 {
			stMaxVisible = 1
		}
		if rl.CheckCollisionPointRec(mouse, styleRect) {
			if wheel := rl.GetMouseWheelMove(); wheel != 0 {
				modal.FontPickerStyleScroll -= int(wheel)
			}
		}
		stMaxOff := len(styles) - stMaxVisible
		if stMaxOff < 0 {
			stMaxOff = 0
		}
		if modal.FontPickerStyleScroll < 0 {
			modal.FontPickerStyleScroll = 0
		}
		if modal.FontPickerStyleScroll > stMaxOff {
			modal.FontPickerStyleScroll = stMaxOff
		}

		for i := 0; i < stMaxVisible && modal.FontPickerStyleScroll+i < len(styles); i++ {
			st := styles[modal.FontPickerStyleScroll+i]
			r := rl.NewRectangle(styleRect.X+4, styleRect.Y+4+float32(i)*itemH, styleRect.Width-8, itemH-2)
			hov := rl.CheckCollisionPointRec(mouse, r)
			active := strings.EqualFold(st, modal.FontPickerStyle)
			if active {
				rl.DrawRectangleRounded(r, roundnessForRadius(r, 6), 6, Theme.ChromeActive)
			} else if hov {
				rl.DrawRectangleRounded(r, roundnessForRadius(r, 6), 6, Theme.ChromeHover)
			}
			tc := Theme.OnChromeFrame
			if active {
				tc = Theme.OnChromeActive
			}
			drawTextVCentered(bodyFont, truncateLabel(st, 22), r.X+10, r.Y, r.Height, 13, tc)
			if hov && rl.IsMouseButtonPressed(rl.MouseLeftButton) {
				modal.FontPickerStyle = st
			}
		}

		if showSize {
			// Column 3: Tamanho
			sizeX := styleRect.X + styleRect.Width + colGap
			sizeRect := rl.NewRectangle(sizeX, bodyY+colHeaderH, sizeW, colsH-colHeaderH)
			rl.DrawTextEx(labelFont, "Tamanho:", rl.NewVector2(sizeRect.X+2, bodyY), TypeLabelSm, 0, Theme.OnChromeMuted)
			szRad := roundnessForRadius(sizeRect, 8)
			rl.DrawRectangleRounded(sizeRect, szRad, 8, Theme.Surface)
			rl.DrawRectangleRoundedLinesEx(sizeRect, szRad, 8, 1, Theme.OutlineVariant)

			sizes := []int{10, 11, 12, 13, 14, 15, 16, 18, 20, 22, 24, 28, 32, 36, 42}
			if target != "terminal" {
				sizes = []int{10, 11, 12, 13, 14, 15, 16, 18}
			}
			szMaxVisible := int((sizeRect.Height - 8) / itemH)
			if szMaxVisible < 1 {
				szMaxVisible = 1
			}
			if rl.CheckCollisionPointRec(mouse, sizeRect) {
				if wheel := rl.GetMouseWheelMove(); wheel != 0 {
					modal.FontPickerSizeScroll -= int(wheel)
				}
			}
			szMaxOff := len(sizes) - szMaxVisible
			if szMaxOff < 0 {
				szMaxOff = 0
			}
			if modal.FontPickerSizeScroll < 0 {
				modal.FontPickerSizeScroll = 0
			}
			if modal.FontPickerSizeScroll > szMaxOff {
				modal.FontPickerSizeScroll = szMaxOff
			}

			for i := 0; i < szMaxVisible && modal.FontPickerSizeScroll+i < len(sizes); i++ {
				szVal := sizes[modal.FontPickerSizeScroll+i]
				r := rl.NewRectangle(sizeRect.X+4, sizeRect.Y+4+float32(i)*itemH, sizeRect.Width-8, itemH-2)
				hov := rl.CheckCollisionPointRec(mouse, r)
				active := szVal == modal.FontPickerSize
				if active {
					rl.DrawRectangleRounded(r, roundnessForRadius(r, 6), 6, Theme.ChromeActive)
				} else if hov {
					rl.DrawRectangleRounded(r, roundnessForRadius(r, 6), 6, Theme.ChromeHover)
				}
				tc := Theme.OnChromeFrame
				if active {
					tc = Theme.OnChromeActive
				}
				drawTextVCentered(monoFont, itoaInt(szVal), r.X+10, r.Y, r.Height, 13, tc)
				if hov && rl.IsMouseButtonPressed(rl.MouseLeftButton) {
					modal.FontPickerSize = szVal
				}
			}
		}
	}

	// Amostra box (live preview using the actually selected font/style/size)
	rl.DrawTextEx(labelFont, "Amostra:", rl.NewVector2(mRect.X+pad+2, sampleBlockTop), TypeLabelSm, 0, Theme.OnChromeMuted)
	sampleRect := rl.NewRectangle(mRect.X+pad, sampleBlockTop+colHeaderH, mRect.Width-pad*2, sampleH)
	sRad := roundnessForRadius(sampleRect, 8)
	rl.DrawRectangleRounded(sampleRect, sRad, 8, Theme.Surface)
	rl.DrawRectangleRoundedLinesEx(sampleRect, sRad, 8, 1, Theme.OutlineVariant)

	sampleSize := float32(14)
	if showSize && modal.FontPickerSize > 0 {
		sampleSize = float32(modal.FontPickerSize)
		if sampleSize < 10 {
			sampleSize = 10
		}
		if sampleSize > 26 {
			sampleSize = 26
		}
	}
	sampleFont := monoFont
	if target == "ui" {
		sampleFont = bodyFont
	}
	if modal.FontPickerFamily != "" {
		szInt := int(sampleSize)
		if modal.previewFont.Texture.ID == 0 ||
			modal.previewFamily != modal.FontPickerFamily ||
			modal.previewStyle != modal.FontPickerStyle ||
			modal.previewSize != szInt {
			modal.unloadFontPreview()
			w, it := styleToWeightItalic(modal.FontPickerStyle)
			pf := rl.LoadFontFamilyEx(modal.FontPickerFamily, int32(szInt), w, it)
			if pf.Texture.ID != 0 {
				modal.previewFont = pf
				modal.previewFamily = modal.FontPickerFamily
				modal.previewStyle = modal.FontPickerStyle
				modal.previewSize = szInt
			}
		}
		if modal.previewFont.Texture.ID != 0 {
			sampleFont = modal.previewFont
		}
	} else {
		modal.unloadFontPreview()
	}

	sampleLines := [4]string{
		"0OQ 1Il!| 5S 8B rnm :; ,. \"'` ~-= ({[<>]})",
		"!\"#$%&'()*+,-./:;<=>?@[\\]^_`{|}~",
		"ABCDEFGHIJKLMNOPQRSTUVWXYZ 0123456789",
		"abcdefghijklmnopqrstuvwxyz çãéóõ",
	}
	lineStep := sampleSize * 1.32
	rl.BeginScissorMode(int32(sampleRect.X+8), int32(sampleRect.Y+6), int32(sampleRect.Width-16), int32(sampleRect.Height-12))
	for i, ln := range sampleLines {
		rl.DrawTextEx(sampleFont, ln, rl.NewVector2(sampleRect.X+14, sampleRect.Y+12+float32(i)*lineStep), sampleSize, 0, Theme.OnChromeFrame)
	}
	rl.EndScissorMode()

	// Footer divider & buttons
	footerY := mRect.Y + mRect.Height - footerH
	rl.DrawLineEx(rl.NewVector2(mRect.X, footerY), rl.NewVector2(mRect.X+mRect.Width, footerY), 1, Theme.OutlineVariant)

	selName := modal.FontPickerFamily
	if selName == "" {
		selName = defaultLabel
	}
	summary := selName + " · " + modal.FontPickerStyle
	if showSize {
		summary += " · " + itoaInt(modal.FontPickerSize) + "px"
	}
	drawTextVCentered(monoFont, truncateLabel(summary, 46), mRect.X+pad, footerY, footerH, 12, Theme.OnChromeMuted)

	cancelBtn := rl.NewRectangle(mRect.X+mRect.Width-pad-96, footerY+(footerH-32)*0.5, 96, 32)
	okBtn := rl.NewRectangle(cancelBtn.X-92, footerY+(footerH-32)*0.5, 84, 32)

	if DrawButton(labelFont, cancelBtn, "Cancelar", false, rl.CheckCollisionPointRec(mouse, cancelBtn)) {
		modal.FontPickerTarget = ""
		modal.FontPickerSearch = ""
		modal.unloadFontPreview()
		return
	}
	if DrawButton(labelFont, okBtn, "OK", true, rl.CheckCollisionPointRec(mouse, okBtn)) || modal.fontPickerConfirm {
		modal.fontPickerConfirm = false
		fam := modal.FontPickerFamily
		switch target {
		case "terminal":
			st := modal.FontPickerStyle
			action.SetFontFamily = &fam
			cfg.FontWeight = st
			action.SetFontWeight = &st
			if modal.FontPickerSize > 0 && modal.FontPickerSize != cfg.FontSize {
				action.FontSizeDelta = modal.FontPickerSize - cfg.FontSize
			}
			action.ConfigChanged = true
		case "ui":
			cfg.UIFontFamily = fam
			if modal.FontPickerSize > 0 {
				cfg.UIFontSize = config.ClampUIFontSize(modal.FontPickerSize)
			}
			action.ConfigChanged = true
		case "ui_mono":
			cfg.UIMonoFontFamily = fam
			if modal.FontPickerSize > 0 {
				cfg.UIMonoFontSize = config.ClampUIMonoFontSize(modal.FontPickerSize)
			}
			action.ConfigChanged = true
		}
		modal.FontPickerTarget = ""
		modal.FontPickerSearch = ""
		modal.unloadFontPreview()
	}
}

func itoaInt(v int) string {
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	var buf [12]byte
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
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
