package ui

import (
	"fmt"
	"gemtty/internal/config"
	"gemtty/internal/version"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	rl "gemtty/internal/gfx"
)

type SettingsAction struct {
	Close           bool
	SetSessionUI    string
	OpacityDelta    float32
	ShaderStep      int
	SetFontFamily   *string
	FontSizeDelta   int
	ThemeStep       int
	GapDelta        float32
	BorderDelta     float32
	SaveConfig      bool
	ConfigChanged   bool
	SetShell        *string
	ShellChanged    bool
	ApplyColors     *config.ColorOverrides
	SaveCustomTheme string
	ResetKeybinds   bool
}

type SettingsModal struct {
	IsOpen           bool
	ActiveTab        int // 0=Aparencia, 1=Fonte & Cursor, 2=Terminal, 3=Shaders, 4=Cores, 5=Atalhos & Env
	EditingField     string
	HexInput         string
	ThemeNameInput   string
	ShellInput       string
	SelectedANSI     int
	FontDropdownOpen bool
	FontScrollOffset int
	TabScroll        [6]float32
	tabMaxScroll     [6]float32
	tabMaxKnown      [6]bool
	toggleAnim       map[string]float32
	availableShells  []string
}

func NewSettingsModal() *SettingsModal {
	return &SettingsModal{}
}

func (modal *SettingsModal) Toggle() {
	modal.IsOpen = !modal.IsOpen
	if !modal.IsOpen {
		modal.EditingField = ""
		modal.FontDropdownOpen = false
	}
}

func (modal *SettingsModal) HandleInput() SettingsAction {
	var action SettingsAction
	if !modal.IsOpen || modal.EditingField == "" {
		return action
	}

	if rl.IsKeyPressed(rl.KeyEscape) {
		modal.EditingField = ""
		return action
	}

	if modal.EditingField == "shell" {
		readTypedChars(&modal.ShellInput)
		if rl.IsKeyPressed(rl.KeyBackspace) || rl.IsKeyPressedRepeat(rl.KeyBackspace) {
			modal.ShellInput = popLastRune(modal.ShellInput)
		}
		if rl.IsKeyPressed(rl.KeyEnter) || rl.IsKeyPressed(rl.KeyKpEnter) {
			val := strings.TrimSpace(modal.ShellInput)
			action.SetShell = &val
			action.ShellChanged = true
			modal.EditingField = ""
		}
		return action
	}

	if modal.ActiveTab != 4 {
		return action
	}

	if modal.EditingField == "theme_name" {
		readTypedChars(&modal.ThemeNameInput)
		if rl.IsKeyPressed(rl.KeyBackspace) || rl.IsKeyPressedRepeat(rl.KeyBackspace) {
			modal.ThemeNameInput = popLastRune(modal.ThemeNameInput)
		}
		if rl.IsKeyPressed(rl.KeyEnter) || rl.IsKeyPressed(rl.KeyKpEnter) {
			if name := strings.TrimSpace(modal.ThemeNameInput); name != "" {
				action.SaveCustomTheme = name
				modal.ThemeNameInput = ""
				modal.EditingField = ""
			}
		}
		return action
	}

	changed := false
	for key := rl.GetCharPressed(); key > 0; key = rl.GetCharPressed() {
		ch := rune(key)
		if ch == '#' || (ch >= '0' && ch <= '9') || (ch >= 'a' && ch <= 'f') || (ch >= 'A' && ch <= 'F') {
			if len(modal.HexInput) < 7 {
				modal.HexInput += strings.ToUpper(string(ch))
				changed = true
			}
		}
	}
	if rl.IsKeyPressed(rl.KeyBackspace) || rl.IsKeyPressedRepeat(rl.KeyBackspace) {
		if len(modal.HexInput) > 0 {
			modal.HexInput = popLastRune(modal.HexInput)
			changed = true
		}
	}

	if changed {
		if _, ok := ParseHexColor(modal.HexInput); ok {
			ov := CurrentColorOverrides()
			switch modal.EditingField {
			case "bg":
				ov.Background = modal.HexInput
			case "fg":
				ov.Foreground = modal.HexInput
			case "sidebar":
				ov.Sidebar = modal.HexInput
			case "accent":
				ov.Accent = modal.HexInput
			case "cursor":
				ov.Cursor = modal.HexInput
			default:
				if strings.HasPrefix(modal.EditingField, "ansi:") {
					if idx, err := strconv.Atoi(strings.TrimPrefix(modal.EditingField, "ansi:")); err == nil && idx >= 0 && idx < len(ov.ANSI) {
						ov.ANSI[idx] = modal.HexInput
					}
				}
			}
			action.ApplyColors = &ov
		}
	}

	return action
}

var settingsTabLabels = [6]string{
	"Aparencia",
	"Fonte",
	"Terminal",
	"Shaders",
	"Cores",
	"Atalhos",
}

var ghostShellSettingsTabs = []struct {
	id    int
	label string
}{
	{0, "Geral"},
	{3, "Shaders"},
	{4, "Cores"},
	{5, "Atalhos"},
}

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

func (modal *SettingsModal) Draw(font rl.Font, bounds rl.Rectangle, cfg *config.Config, opacity float32, shaderSummary string, availableFonts []string) SettingsAction {
	var action SettingsAction
	if !modal.IsOpen || cfg == nil {
		return action
	}

	mouse := rl.GetMousePosition()
	headFont := FontOr(Typography.Heading, font)
	titleFont := FontOr(Typography.Title, font)
	bodyFont := FontOr(Typography.Body, font)
	labelFont := FontOr(Typography.Label, font)
	monoFont := FontOr(Typography.MonoMedium, font)

	padX := float32(28)
	innerW := bounds.Width - padX*2
	if innerW > 880 {
		innerW = 880
	}
	baseX := bounds.X + (bounds.Width-innerW)*0.5

	// Header row
	headerY := bounds.Y + 24
	rl.DrawTextEx(headFont, "Configurações", rl.NewVector2(baseX, headerY), TypeHeadlineLg, TrackHeadlineLg, Theme.OnChromeFrame)
	rl.DrawTextEx(monoFont, fmt.Sprintf("~/.config/gemtty/config.json · %s", version.Version), rl.NewVector2(baseX, headerY+28), TypeMonoSm, 0, Theme.OnChromeMuted)

	rightEdge := baseX + innerW
	saveBtn := rl.NewRectangle(rightEdge-146, headerY+4, 146, 32)
	resetBtn := rl.NewRectangle(saveBtn.X-148, headerY+4, 138, 32)
	closeBtn := rl.NewRectangle(resetBtn.X-84, headerY+4, 74, 32)

	if DrawButton(labelFont, saveBtn, "Salvar alterações", true, rl.CheckCollisionPointRec(mouse, saveBtn)) {
		action.SaveConfig = true
	}
	if DrawButton(labelFont, resetBtn, "Restaurar padrões", false, rl.CheckCollisionPointRec(mouse, resetBtn)) {
		action.ResetKeybinds = true
	}
	if DrawButton(labelFont, closeBtn, "Fechar", false, rl.CheckCollisionPointRec(mouse, closeBtn)) {
		action.Close = true
	}

	// Subtle horizontal pill tab switcher
	tabY := headerY + 58
	tabX := baseX
	for _, t := range ghostShellSettingsTabs {
		active := modal.ActiveTab == t.id || (t.id == 0 && (modal.ActiveTab == 1 || modal.ActiveTab == 2))
		sz := rl.MeasureTextEx(labelFont, t.label, TypeLabelSm, TrackLabelSm)
		tw := sz.X + 24
		tr := rl.NewRectangle(tabX, tabY, tw, 26)
		hovered := rl.CheckCollisionPointRec(mouse, tr)
		textCol := Theme.OnChromeMuted
		if active {
			rl.DrawRectangleRounded(tr, 1.0, 10, Theme.ChromeActive)
			textCol = Theme.OnChromeActive
		} else if hovered {
			rl.DrawRectangleRounded(tr, 1.0, 10, Theme.ChromeHover)
			textCol = Theme.OnChromeFrame
		}
		rl.DrawTextEx(labelFont, t.label, rl.NewVector2(tr.X+(tr.Width-sz.X)/2, tr.Y+(tr.Height-sz.Y)/2), TypeLabelSm, TrackLabelSm, textCol)
		if hovered && rl.IsMouseButtonPressed(rl.MouseLeftButton) {
			modal.ActiveTab = t.id
			modal.EditingField = ""
			modal.FontDropdownOpen = false
		}
		tabX += tw + 8
	}

	// Header divider
	divY := tabY + 38
	rl.DrawLineEx(rl.NewVector2(bounds.X, divY), rl.NewVector2(bounds.X+bounds.Width, divY), 1, Theme.OutlineVariant)

	contentRect := rl.NewRectangle(bounds.X, divY+1, bounds.Width, bounds.Y+bounds.Height-divY-1)

	if modal.ActiveTab == 4 {
		modal.drawColorsTab(bodyFont, contentRect, cfg.Theme, mouse, &action)
		return action
	}

	if !modal.FontDropdownOpen && rl.CheckCollisionPointRec(mouse, contentRect) {
		if wheel := rl.GetMouseWheelMove(); wheel != 0 {
			modal.TabScroll[modal.ActiveTab] -= wheel * 34
			if modal.TabScroll[modal.ActiveTab] < 0 {
				modal.TabScroll[modal.ActiveTab] = 0
			}
			if modal.tabMaxKnown[modal.ActiveTab] && modal.TabScroll[modal.ActiveTab] > modal.tabMaxScroll[modal.ActiveTab] {
				modal.TabScroll[modal.ActiveTab] = modal.tabMaxScroll[modal.ActiveTab]
			}
		}
	}

	var fontTriggerRect rl.Rectangle
	var contentH float32

	rl.BeginScissorMode(int32(contentRect.X), int32(contentRect.Y), int32(contentRect.Width), int32(contentRect.Height))
	startY := contentRect.Y + 20 - modal.TabScroll[modal.ActiveTab]
	switch modal.ActiveTab {
	case 0, 1, 2:
		contentH, fontTriggerRect = modal.drawGeneralPage(titleFont, bodyFont, labelFont, monoFont, baseX, innerW, startY, cfg, opacity, availableFonts, mouse, &action)
	case 3:
		subRect := rl.NewRectangle(baseX, contentRect.Y, innerW, contentRect.Height)
		contentH = modal.drawShadersTab(bodyFont, subRect, startY, cfg, shaderSummary, mouse, &action)
	case 5:
		subRect := rl.NewRectangle(baseX, contentRect.Y, innerW, contentRect.Height)
		contentH = modal.drawKeybindsEnvTab(bodyFont, subRect, startY, cfg, mouse, &action)
	}
	rl.EndScissorMode()

	maxScroll := contentH + 40 - contentRect.Height
	if maxScroll < 0 {
		maxScroll = 0
	}
	modal.tabMaxScroll[modal.ActiveTab] = maxScroll
	modal.tabMaxKnown[modal.ActiveTab] = true
	if modal.TabScroll[modal.ActiveTab] > maxScroll {
		modal.TabScroll[modal.ActiveTab] = maxScroll
	}

	if modal.FontDropdownOpen && fontTriggerRect.Width > 0 {
		modal.drawFontDropdown(bodyFont, fontTriggerRect, cfg.FontFamily, availableFonts, mouse, &action)
	}

	return action
}

func (modal *SettingsModal) drawGeneralPage(
	titleFont, bodyFont, labelFont, monoFont rl.Font,
	baseX, innerW, startY float32,
	cfg *config.Config,
	opacity float32,
	availableFonts []string,
	mouse rl.Vector2,
	action *SettingsAction,
) (float32, rl.Rectangle) {
	y := startY
	const rowH = float32(58)
	var fontTriggerRect rl.Rectangle

	// Section 1: Aparência e barra
	y = drawSettingsSectionHeader(titleFont, bodyFont, baseX, y, "Aparência e barra", "Escolha como as sessões são exibidas e as cores do buffer do terminal.")
	card1 := rl.NewRectangle(baseX, y, innerW, rowH*5)
	drawSettingsCardBg(card1)

	// Row 1.1: Posição da barra lateral
	rY := card1.Y
	drawSettingsRowText(bodyFont, baseX+18, rY, rowH, "Posição da barra lateral", "Escolha em qual lado da janela a barra lateral fica posicionada.")
	segContainer := rl.NewRectangle(baseX+innerW-196, rY+15, 178, 28)
	rl.DrawRectangleRounded(segContainer, 1.0, 12, WithUIOpacity(Theme.Surface))
	rl.DrawRectangleRoundedLinesEx(segContainer, 1.0, 12, 1, Theme.OutlineVariant)
	positions := [2]struct{ id, label string }{
		{"left", "Esquerda"},
		{"right", "Direita"},
	}
	segW := (segContainer.Width - 6) / 2
	for i, pos := range positions {
		sr := rl.NewRectangle(segContainer.X+3+float32(i)*segW, segContainer.Y+3, segW, segContainer.Height-6)
		active := config.NormalizeSidebarPosition(cfg.SidebarPosition) == pos.id
		hovered := rl.CheckCollisionPointRec(mouse, sr)
		tc := Theme.OnChromeMuted
		if active {
			rl.DrawRectangleRounded(sr, 1.0, 10, WithUIOpacity(Theme.ChromeActive))
			tc = Theme.OnChromeActive
		} else if hovered {
			rl.DrawRectangleRounded(sr, 1.0, 10, WithUIOpacity(Theme.ChromeHover))
			tc = Theme.OnChromeFrame
		}
		sz := rl.MeasureTextEx(labelFont, pos.label, TypeLabelSm, 0)
		rl.DrawTextEx(labelFont, pos.label, rl.NewVector2(sr.X+(sr.Width-sz.X)/2, sr.Y+(sr.Height-sz.Y)/2), TypeLabelSm, 0, tc)
		if !active && hovered && rl.IsMouseButtonPressed(rl.MouseLeftButton) {
			cfg.SidebarPosition = pos.id
			action.ConfigChanged = true
		}
	}

	// Row 1.2: Tema do terminal
	rY += rowH
	rl.DrawLineEx(rl.NewVector2(baseX, rY), rl.NewVector2(baseX+innerW, rY), 1, Theme.OutlineVariant)
	drawSettingsRowText(bodyFont, baseX+18, rY, rowH, "Tema do terminal", "Paleta de cores aplicada exclusivamente ao buffer do shell.")
	themeRight := baseX + innerW - 18
	if drawOptionButton(labelFont, rl.NewRectangle(themeRight-32, rY+15, 32, 28), ">", false, mouse) {
		action.ThemeStep = 1
	}
	themePill := rl.NewRectangle(themeRight-162, rY+15, 124, 28)
	rl.DrawRectangleRounded(themePill, roundnessForRadius(themePill, 6), 6, WithUIOpacity(Theme.SurfaceContainerHigh))
	rl.DrawRectangleRoundedLinesEx(themePill, roundnessForRadius(themePill, 6), 6, 1, Theme.OutlineVariant)
	tSz := rl.MeasureTextEx(monoFont, cfg.Theme, TypeMonoSm, 0)
	rl.DrawTextEx(monoFont, cfg.Theme, rl.NewVector2(themePill.X+(themePill.Width-tSz.X)/2, themePill.Y+(themePill.Height-tSz.Y)/2), TypeMonoSm, 0, Theme.OnChromeFrame)
	if drawOptionButton(labelFont, rl.NewRectangle(themeRight-200, rY+15, 32, 28), "<", false, mouse) {
		action.ThemeStep = -1
	}

	// Row 1.3: Opacidade
	rY += rowH
	rl.DrawLineEx(rl.NewVector2(baseX, rY), rl.NewVector2(baseX+innerW, rY), 1, Theme.OutlineVariant)
	drawSettingsRowText(bodyFont, baseX+18, rY, rowH, "Opacidade do fundo", "Nível de transparência do frame e do canvas do terminal.")
	if drawOptionButton(labelFont, rl.NewRectangle(themeRight-32, rY+15, 32, 28), "+", false, mouse) {
		action.OpacityDelta = 0.05
	}
	opText := fmt.Sprintf("%.0f%%", opacity*100)
	opPill := rl.NewRectangle(themeRight-96, rY+15, 58, 28)
	rl.DrawRectangleRounded(opPill, roundnessForRadius(opPill, 6), 6, WithUIOpacity(Theme.SurfaceContainerHigh))
	rl.DrawRectangleRoundedLinesEx(opPill, roundnessForRadius(opPill, 6), 6, 1, Theme.OutlineVariant)
	opSz := rl.MeasureTextEx(monoFont, opText, TypeMonoSm, 0)
	rl.DrawTextEx(monoFont, opText, rl.NewVector2(opPill.X+(opPill.Width-opSz.X)/2, opPill.Y+(opPill.Height-opSz.Y)/2), TypeMonoSm, 0, Theme.OnChromeFrame)
	if drawOptionButton(labelFont, rl.NewRectangle(themeRight-134, rY+15, 32, 28), "-", false, mouse) {
		action.OpacityDelta = -0.05
	}

	// Row 1.4: Desfoque de fundo (Blur)
	rY += rowH
	rl.DrawLineEx(rl.NewVector2(baseX, rY), rl.NewVector2(baseX+innerW, rY), 1, Theme.OutlineVariant)
	drawSettingsRowText(bodyFont, baseX+18, rY, rowH, "Desfoque de fundo (Blur)", "Aplica desfoque nativo do compositor (Wayland/X11) atrás da janela translúcida.")
	if modal.drawToggleSwitch("bg_blur", rl.NewRectangle(themeRight-40, rY+19, 40, 20), cfg.Blur, mouse) {
		cfg.Blur = !cfg.Blur
		action.ConfigChanged = true
	}

	// Row 1.5: Taxa de quadros (FPS)
	rY += rowH
	rl.DrawLineEx(rl.NewVector2(baseX, rY), rl.NewVector2(baseX+innerW, rY), 1, Theme.OutlineVariant)
	drawSettingsRowText(bodyFont, baseX+18, rY, rowH, "Taxa de quadros (FPS)", "Auto segue o refresh rate do monitor; limite manual aplica ao reiniciar.")
	fpsSteps := [8]int{0, 30, 60, 90, 120, 144, 165, 240}
	stepFPS := func(delta int) {
		idx := 0
		for i, v := range fpsSteps {
			if cfg.TargetFPS <= v {
				idx = i
				break
			}
			idx = i
		}
		next := idx + delta
		if next < 0 {
			next = 0
		} else if next >= len(fpsSteps) {
			next = len(fpsSteps) - 1
		}
		cfg.TargetFPS = fpsSteps[next]
		action.ConfigChanged = true
	}
	if drawOptionButton(labelFont, rl.NewRectangle(themeRight-32, rY+15, 32, 28), "+", false, mouse) {
		stepFPS(1)
	}
	fpsText := "Auto"
	if cfg.TargetFPS > 0 {
		fpsText = fmt.Sprintf("%d FPS", cfg.TargetFPS)
	}
	fpsPill := rl.NewRectangle(themeRight-120, rY+15, 82, 28)
	rl.DrawRectangleRounded(fpsPill, roundnessForRadius(fpsPill, 6), 6, WithUIOpacity(Theme.SurfaceContainerHigh))
	rl.DrawRectangleRoundedLinesEx(fpsPill, roundnessForRadius(fpsPill, 6), 6, 1, Theme.OutlineVariant)
	fSz := rl.MeasureTextEx(monoFont, fpsText, TypeMonoSm, 0)
	rl.DrawTextEx(monoFont, fpsText, rl.NewVector2(fpsPill.X+(fpsPill.Width-fSz.X)/2, fpsPill.Y+(fpsPill.Height-fSz.Y)/2), TypeMonoSm, 0, Theme.OnChromeFrame)
	if drawOptionButton(labelFont, rl.NewRectangle(themeRight-158, rY+15, 32, 28), "-", false, mouse) {
		stepFPS(-1)
	}

	y = card1.Y + card1.Height + 28

	// Section 2: Tipografia e cursor
	y = drawSettingsSectionHeader(titleFont, bodyFont, baseX, y, "Tipografia e cursor", "Fonte monoespaçada, tamanho base e comportamento do cursor ativo.")
	card2 := rl.NewRectangle(baseX, y, innerW, rowH*3)
	drawSettingsCardBg(card2)

	// Row 2.1: Fonte do terminal
	rY = card2.Y
	drawSettingsRowText(bodyFont, baseX+18, rY, rowH, "Fonte do terminal", "Fonte monoespaçada e tamanho base do buffer.")
	sizePlus := rl.NewRectangle(themeRight-28, rY+15, 28, 28)
	sizePill := rl.NewRectangle(sizePlus.X-52, rY+15, 48, 28)
	sizeMinus := rl.NewRectangle(sizePill.X-32, rY+15, 28, 28)
	if drawOptionButton(labelFont, sizePlus, "+", false, mouse) {
		action.FontSizeDelta = 1
	}
	if drawOptionButton(labelFont, sizeMinus, "-", false, mouse) {
		action.FontSizeDelta = -1
	}
	rl.DrawRectangleRounded(sizePill, roundnessForRadius(sizePill, 6), 6, WithUIOpacity(Theme.SurfaceContainerHigh))
	rl.DrawRectangleRoundedLinesEx(sizePill, roundnessForRadius(sizePill, 6), 6, 1, Theme.OutlineVariant)
	szText := fmt.Sprintf("%dpx", cfg.FontSize)
	szMeasure := rl.MeasureTextEx(monoFont, szText, TypeMonoSm, 0)
	rl.DrawTextEx(monoFont, szText, rl.NewVector2(sizePill.X+(sizePill.Width-szMeasure.X)/2, sizePill.Y+(sizePill.Height-szMeasure.Y)/2), TypeMonoSm, 0, Theme.OnChromeFrame)

	fontTriggerRect = rl.NewRectangle(sizeMinus.X-198, rY+15, 190, 28)
	curFont := cfg.FontFamily
	if curFont == "" {
		curFont = "Padrão (sistema)"
	}
	if drawOptionButton(bodyFont, fontTriggerRect, truncateLabel(curFont, 22), modal.FontDropdownOpen, mouse) {
		modal.FontDropdownOpen = !modal.FontDropdownOpen
	}

	// Row 2.2: Estilo do cursor
	rY += rowH
	rl.DrawLineEx(rl.NewVector2(baseX, rY), rl.NewVector2(baseX+innerW, rY), 1, Theme.OutlineVariant)
	drawSettingsRowText(bodyFont, baseX+18, rY, rowH, "Estilo do cursor", "Forma do cursor ativo no shell.")
	cursorModes := [3]struct{ id, label string }{
		{"block", "Bloco"},
		{"beam", "Barra"},
		{"underline", "Sublinhado"},
	}
	cSegRect := rl.NewRectangle(themeRight-236, rY+15, 236, 28)
	rl.DrawRectangleRounded(cSegRect, 1.0, 12, WithUIOpacity(Theme.Surface))
	rl.DrawRectangleRoundedLinesEx(cSegRect, 1.0, 12, 1, Theme.OutlineVariant)
	cSegW := (cSegRect.Width - 6) / 3
	for i, cm := range cursorModes {
		sr := rl.NewRectangle(cSegRect.X+3+float32(i)*cSegW, cSegRect.Y+3, cSegW, cSegRect.Height-6)
		active := cfg.CursorStyle == cm.id || (cm.id == "block" && cfg.CursorStyle == "")
		hovered := rl.CheckCollisionPointRec(mouse, sr)
		tc := Theme.OnChromeMuted
		if active {
			rl.DrawRectangleRounded(sr, 1.0, 10, WithUIOpacity(Theme.ChromeActive))
			tc = Theme.OnChromeActive
		} else if hovered {
			rl.DrawRectangleRounded(sr, 1.0, 10, WithUIOpacity(Theme.ChromeHover))
			tc = Theme.OnChromeFrame
		}
		sz := rl.MeasureTextEx(labelFont, cm.label, TypeLabelSm, 0)
		rl.DrawTextEx(labelFont, cm.label, rl.NewVector2(sr.X+(sr.Width-sz.X)/2, sr.Y+(sr.Height-sz.Y)/2), TypeLabelSm, 0, tc)
		if !active && hovered && rl.IsMouseButtonPressed(rl.MouseLeftButton) {
			cfg.CursorStyle = cm.id
			action.ConfigChanged = true
		}
	}

	// Row 2.3: Cursor piscante
	rY += rowH
	rl.DrawLineEx(rl.NewVector2(baseX, rY), rl.NewVector2(baseX+innerW, rY), 1, Theme.OutlineVariant)
	drawSettingsRowText(bodyFont, baseX+18, rY, rowH, "Cursor piscante", "Alterna a visibilidade do cursor enquanto a janela está em foco.")
	if modal.drawToggleSwitch("cursor_blink", rl.NewRectangle(themeRight-40, rY+19, 40, 20), cfg.IsCursorBlink(), mouse) {
		v := !cfg.IsCursorBlink()
		cfg.CursorBlink = &v
		action.ConfigChanged = true
	}

	y = card2.Y + card2.Height + 28

	// Section 3: Shell e sessões
	y = drawSettingsSectionHeader(titleFont, bodyFont, baseX, y, "Shell e sessões", "Comportamento de inicialização e área de transferência no Linux.")
	card3 := rl.NewRectangle(baseX, y, innerW, rowH*7)
	drawSettingsCardBg(card3)

	// Row 3.1: Shell padrão
	rY = card3.Y
	drawSettingsRowText(bodyFont, baseX+18, rY, rowH, "Shell padrão", "Binário executado ao abrir uma nova sessão local.")
	shellRect := rl.NewRectangle(themeRight-210, rY+15, 210, 28)
	shellFocused := modal.EditingField == "shell"
	shellDisplay := cfg.Shell
	if shellFocused {
		shellDisplay = modal.ShellInput
	}
	DrawInputBox(monoFont, shellRect, shellDisplay, "$SHELL", shellFocused, false)
	if rl.IsMouseButtonPressed(rl.MouseLeftButton) {
		if rl.CheckCollisionPointRec(mouse, shellRect) {
			if !shellFocused {
				modal.EditingField = "shell"
				modal.ShellInput = cfg.Shell
			}
		} else if shellFocused {
			val := strings.TrimSpace(modal.ShellInput)
			action.SetShell = &val
			action.ShellChanged = true
			modal.EditingField = ""
		}
	}

	// Row 3.2: Herdar diretório da sessão ativa
	rY += rowH
	rl.DrawLineEx(rl.NewVector2(baseX, rY), rl.NewVector2(baseX+innerW, rY), 1, Theme.OutlineVariant)
	drawSettingsRowText(bodyFont, baseX+18, rY, rowH, "Herdar diretório da sessão ativa", "Abre novas sessões na mesma pasta da sessão atual (agrupa automaticamente por diretório).")
	if modal.drawToggleSwitch("inherit_cwd", rl.NewRectangle(themeRight-40, rY+19, 40, 20), cfg.IsInheritWorkingDir(), mouse) {
		v := !cfg.IsInheritWorkingDir()
		cfg.InheritWorkingDir = &v
		action.ConfigChanged = true
	}

	// Row 3.2: Copiar ao selecionar texto
	rY += rowH
	rl.DrawLineEx(rl.NewVector2(baseX, rY), rl.NewVector2(baseX+innerW, rY), 1, Theme.OutlineVariant)
	drawSettingsRowText(bodyFont, baseX+18, rY, rowH, "Copiar ao selecionar texto", "Envia seleções com o mouse diretamente para o clipboard Wayland/X11.")
	if modal.drawToggleSwitch("copy_on_select", rl.NewRectangle(themeRight-40, rY+19, 40, 20), cfg.IsCopyOnSelect(), mouse) {
		v := !cfg.IsCopyOnSelect()
		cfg.CopyOnSelect = &v
		action.ConfigChanged = true
	}

	// Row 3.3: Confirmar ao fechar
	rY += rowH
	rl.DrawLineEx(rl.NewVector2(baseX, rY), rl.NewVector2(baseX+innerW, rY), 1, Theme.OutlineVariant)
	drawSettingsRowText(bodyFont, baseX+18, rY, rowH, "Confirmar ao fechar sessão", "Pede confirmação antes de encerrar uma sessão ativa.")
	if modal.drawToggleSwitch("confirm_close", rl.NewRectangle(themeRight-40, rY+19, 40, 20), cfg.ConfirmClose, mouse) {
		cfg.ConfirmClose = !cfg.ConfirmClose
		action.ConfigChanged = true
	}

	// Row 3.4: Notificações desktop
	rY += rowH
	rl.DrawLineEx(rl.NewVector2(baseX, rY), rl.NewVector2(baseX+innerW, rY), 1, Theme.OutlineVariant)
	drawSettingsRowText(bodyFont, baseX+18, rY, rowH, "Notificações desktop", "Envia alertas do sistema quando comandos longos terminam em segundo plano.")
	if modal.drawToggleSwitch("desktop_notif", rl.NewRectangle(themeRight-40, rY+19, 40, 20), cfg.IsDesktopNotifications(), mouse) {
		v := !cfg.IsDesktopNotifications()
		cfg.DesktopNotifications = &v
		action.ConfigChanged = true
	}

	// Row 3.5: Cofre de senhas
	rY += rowH
	rl.DrawLineEx(rl.NewVector2(baseX, rY), rl.NewVector2(baseX+innerW, rY), 1, Theme.OutlineVariant)
	drawSettingsRowText(bodyFont, baseX+18, rY, rowH, "Cofre de senhas", "Exibe o atalho do cofre na barra lateral e permite armazenar senhas.")
	if modal.drawToggleSwitch("vault_enabled", rl.NewRectangle(themeRight-40, rY+19, 40, 20), cfg.IsVaultEnabled(), mouse) {
		v := !cfg.IsVaultEnabled()
		cfg.VaultEnabled = &v
		action.ConfigChanged = true
	}

	// Row 3.6: Agrupar sessões por diretório
	rY += rowH
	rl.DrawLineEx(rl.NewVector2(baseX, rY), rl.NewVector2(baseX+innerW, rY), 1, Theme.OutlineVariant)
	drawSettingsRowText(bodyFont, baseX+18, rY, rowH, "Agrupar sessões por diretório", "Agrupa automaticamente sessões abertas na mesma pasta.")
	if modal.drawToggleSwitch("auto_group_by_dir", rl.NewRectangle(themeRight-40, rY+19, 40, 20), cfg.IsAutoGroupByDir(), mouse) {
		v := !cfg.IsAutoGroupByDir()
		cfg.AutoGroupByDir = &v
		action.ConfigChanged = true
	}

	return (card3.Y + card3.Height) - startY, fontTriggerRect
}

func (modal *SettingsModal) drawAppearanceTab(font rl.Font, area rl.Rectangle, y float32, cfg *config.Config, opacity float32, mouse rl.Vector2, action *SettingsAction) float32 {
	startY := y
	x := area.X + 8
	w := area.Width - 16

	// Theme
	rl.DrawTextEx(font, "Tema: "+cfg.Theme, rl.NewVector2(x, y+6), 14, 0, Theme.TextPrimary)
	if drawOptionButton(font, rl.NewRectangle(x+w-150, y, 70, 28), "< Ant", false, mouse) {
		action.ThemeStep = -1
	}
	if drawOptionButton(font, rl.NewRectangle(x+w-70, y, 70, 28), "Prox >", false, mouse) {
		action.ThemeStep = 1
	}
	y += 40

	// Session UI
	rl.DrawTextEx(font, "Layout de sessões:", rl.NewVector2(x, y+6), 14, 0, Theme.TextMuted)
	modes := [2]struct{ id, label string }{{"sidebar", "Sidebar"}, {"none", "Oculto"}}
	bx := x + w - 168
	for _, m := range modes {
		if drawOptionButton(font, rl.NewRectangle(bx, y, 80, 28), m.label, cfg.SessionUI == m.id, mouse) {
			action.SetSessionUI = m.id
		}
		bx += 88
	}
	y += 40

	// Opacity
	rl.DrawTextEx(font, fmt.Sprintf("Opacidade: %d%%", int(math.Round(float64(opacity)*100))), rl.NewVector2(x, y+6), 14, 0, Theme.TextPrimary)
	if drawOptionButton(font, rl.NewRectangle(x+w-150, y, 70, 28), "- 5%", false, mouse) {
		action.OpacityDelta = -0.05
	}
	if drawOptionButton(font, rl.NewRectangle(x+w-70, y, 70, 28), "+ 5%", false, mouse) {
		action.OpacityDelta = 0.05
	}
	y += 40

	// Blur toggle
	drawBoolRow(font, x, y, w, "Blur de fundo", cfg.Blur, mouse, func(v bool) {
		cfg.Blur = v
		action.ConfigChanged = true
	})
	y += 38

	// Blur radius
	rl.DrawTextEx(font, fmt.Sprintf("Raio do Blur: %.1fpx", cfg.BlurRadius), rl.NewVector2(x, y+6), 14, 0, Theme.TextPrimary)
	if drawOptionButton(font, rl.NewRectangle(x+w-150, y, 70, 28), "- 0.5", false, mouse) {
		cfg.BlurRadius = config.ClampBlurRadius(cfg.BlurRadius - 0.5)
		action.ConfigChanged = true
	}
	if drawOptionButton(font, rl.NewRectangle(x+w-70, y, 70, 28), "+ 0.5", false, mouse) {
		cfg.BlurRadius = config.ClampBlurRadius(cfg.BlurRadius + 0.5)
		action.ConfigChanged = true
	}
	y += 40

	// Window Padding X / Y
	rl.DrawTextEx(font, fmt.Sprintf("Padding X: %dpx", cfg.WindowPaddingX), rl.NewVector2(x, y+6), 14, 0, Theme.TextPrimary)
	if drawOptionButton(font, rl.NewRectangle(x+w-150, y, 70, 28), "- 2", false, mouse) {
		cfg.WindowPaddingX = config.ClampWindowPadding(cfg.WindowPaddingX - 2)
		action.ConfigChanged = true
	}
	if drawOptionButton(font, rl.NewRectangle(x+w-70, y, 70, 28), "+ 2", false, mouse) {
		cfg.WindowPaddingX = config.ClampWindowPadding(cfg.WindowPaddingX + 2)
		action.ConfigChanged = true
	}
	y += 38

	rl.DrawTextEx(font, fmt.Sprintf("Padding Y: %dpx", cfg.WindowPaddingY), rl.NewVector2(x, y+6), 14, 0, Theme.TextPrimary)
	if drawOptionButton(font, rl.NewRectangle(x+w-150, y, 70, 28), "- 2", false, mouse) {
		cfg.WindowPaddingY = config.ClampWindowPadding(cfg.WindowPaddingY - 2)
		action.ConfigChanged = true
	}
	if drawOptionButton(font, rl.NewRectangle(x+w-70, y, 70, 28), "+ 2", false, mouse) {
		cfg.WindowPaddingY = config.ClampWindowPadding(cfg.WindowPaddingY + 2)
		action.ConfigChanged = true
	}
	y += 38

	// Pane Gap & Border
	rl.DrawTextEx(font, fmt.Sprintf("Gap entre paineis: %.0fpx", cfg.PaneGap), rl.NewVector2(x, y+6), 14, 0, Theme.TextPrimary)
	if drawOptionButton(font, rl.NewRectangle(x+w-150, y, 70, 28), "- 2", false, mouse) {
		action.GapDelta = -2
	}
	if drawOptionButton(font, rl.NewRectangle(x+w-70, y, 70, 28), "+ 2", false, mouse) {
		action.GapDelta = 2
	}
	y += 38

	rl.DrawTextEx(font, fmt.Sprintf("Borda do painel: %.1fpx", cfg.PaneBorderSize), rl.NewVector2(x, y+6), 14, 0, Theme.TextPrimary)
	if drawOptionButton(font, rl.NewRectangle(x+w-150, y, 70, 28), "- 0.5", false, mouse) {
		action.BorderDelta = -0.5
	}
	if drawOptionButton(font, rl.NewRectangle(x+w-70, y, 70, 28), "+ 0.5", false, mouse) {
		action.BorderDelta = 0.5
	}
	y += 40

	// Sidebar default state
	rl.DrawTextEx(font, "Sidebar padrao:", rl.NewVector2(x, y+6), 14, 0, Theme.TextMuted)
	sbStates := [3]struct{ id, label string }{{"auto-hide", "Auto"}, {"pinned", "Fixa"}, {"closed", "Fechada"}}
	bx = x + w - 256
	for _, st := range sbStates {
		if drawOptionButton(font, rl.NewRectangle(bx, y, 80, 28), st.label, cfg.SidebarDefaultState == st.id, mouse) {
			cfg.SidebarDefaultState = st.id
			action.ConfigChanged = true
		}
		bx += 88
	}
	y += 40

	// Sidebar width
	rl.DrawTextEx(font, fmt.Sprintf("Largura Sidebar: %.0fpx", cfg.SidebarWidth), rl.NewVector2(x, y+6), 14, 0, Theme.TextPrimary)
	if drawOptionButton(font, rl.NewRectangle(x+w-150, y, 70, 28), "- 10", false, mouse) {
		cfg.SidebarWidth = config.ClampSidebarWidth(cfg.SidebarWidth - 10)
		action.ConfigChanged = true
	}
	if drawOptionButton(font, rl.NewRectangle(x+w-70, y, 70, 28), "+ 10", false, mouse) {
		cfg.SidebarWidth = config.ClampSidebarWidth(cfg.SidebarWidth + 10)
		action.ConfigChanged = true
	}
	y += 40

	// Window decorations
	drawBoolRow(font, x, y, w, "Decoracoes da janela", cfg.IsWindowDecorations(), mouse, func(v bool) {
		cfg.WindowDecorations = &v
		action.ConfigChanged = true
	})
	y += 42

	return y - startY
}

func (modal *SettingsModal) drawFontCursorTab(font rl.Font, area rl.Rectangle, y float32, cfg *config.Config, availableFonts []string, mouse rl.Vector2, action *SettingsAction) (float32, rl.Rectangle) {
	startY := y
	x := area.X + 8
	w := area.Width - 16

	// Font family trigger
	rl.DrawTextEx(font, "Fonte:", rl.NewVector2(x, y+6), 14, 0, Theme.TextPrimary)
	dispFont := cfg.FontFamily
	if dispFont == "" {
		dispFont = "Padrao (Embutida)"
	}
	triggerRect := rl.NewRectangle(x+w-230, y, 230, 30)
	hovered := rl.CheckCollisionPointRec(mouse, triggerRect)
	bg := Theme.Surface1
	border := Theme.BorderSubtle
	if modal.FontDropdownOpen {
		border = Theme.Accent
	} else if hovered {
		bg = Theme.Surface2
	}
	rl.DrawRectangleRounded(triggerRect, 0.28, 6, bg)
	rl.DrawRectangleRoundedLinesEx(triggerRect, 0.28, 6, 1, border)
	drawTextVCentered(font, truncateLabel(dispFont, 24), triggerRect.X+10, triggerRect.Y, triggerRect.Height, 13, Theme.TextPrimary)
	DrawIconChevron(triggerRect.X+triggerRect.Width-14, triggerRect.Y+triggerRect.Height/2, 10, modal.FontDropdownOpen, Theme.TextMuted)
	if rl.IsMouseButtonPressed(rl.MouseLeftButton) && hovered {
		modal.FontDropdownOpen = !modal.FontDropdownOpen
		modal.FontScrollOffset = 0
	}
	y += 42

	// Font size
	rl.DrawTextEx(font, fmt.Sprintf("Tamanho da fonte: %dpx", cfg.FontSize), rl.NewVector2(x, y+6), 14, 0, Theme.TextPrimary)
	if drawOptionButton(font, rl.NewRectangle(x+w-150, y, 70, 28), "- 1", false, mouse) {
		action.FontSizeDelta = -1
	}
	if drawOptionButton(font, rl.NewRectangle(x+w-70, y, 70, 28), "+ 1", false, mouse) {
		action.FontSizeDelta = 1
	}
	y += 40

	// Line height
	rl.DrawTextEx(font, fmt.Sprintf("Altura da linha: %.2fx", cfg.LineHeight), rl.NewVector2(x, y+6), 14, 0, Theme.TextPrimary)
	if drawOptionButton(font, rl.NewRectangle(x+w-150, y, 70, 28), "- 0.05", false, mouse) {
		cfg.LineHeight = config.ClampLineHeight(cfg.LineHeight - 0.05)
		action.ConfigChanged = true
	}
	if drawOptionButton(font, rl.NewRectangle(x+w-70, y, 70, 28), "+ 0.05", false, mouse) {
		cfg.LineHeight = config.ClampLineHeight(cfg.LineHeight + 0.05)
		action.ConfigChanged = true
	}
	y += 40

	// Letter spacing
	rl.DrawTextEx(font, fmt.Sprintf("Espacamento: %.1fpx", cfg.LetterSpacing), rl.NewVector2(x, y+6), 14, 0, Theme.TextPrimary)
	if drawOptionButton(font, rl.NewRectangle(x+w-150, y, 70, 28), "- 0.5", false, mouse) {
		cfg.LetterSpacing = config.ClampLetterSpacing(cfg.LetterSpacing - 0.5)
		action.ConfigChanged = true
	}
	if drawOptionButton(font, rl.NewRectangle(x+w-70, y, 70, 28), "+ 0.5", false, mouse) {
		cfg.LetterSpacing = config.ClampLetterSpacing(cfg.LetterSpacing + 0.5)
		action.ConfigChanged = true
	}
	y += 42

	// Cursor style
	rl.DrawTextEx(font, "Estilo do cursor:", rl.NewVector2(x, y+6), 14, 0, Theme.TextMuted)
	styles := [3]struct{ id, label string }{{"block", "Bloco"}, {"bar", "Barra"}, {"underline", "Linha"}}
	bx := x + w - 256
	for _, st := range styles {
		if drawOptionButton(font, rl.NewRectangle(bx, y, 80, 28), st.label, cfg.CursorStyle == st.id, mouse) {
			cfg.CursorStyle = st.id
			action.ConfigChanged = true
		}
		bx += 88
	}
	y += 40

	// Cursor blink
	drawBoolRow(font, x, y, w, "Cursor piscante", cfg.IsCursorBlink(), mouse, func(v bool) {
		cfg.CursorBlink = &v
		action.ConfigChanged = true
	})
	y += 42

	// Font fallback list
	fbLabel := "Padrao do sistema"
	if len(cfg.FontFallback) > 0 {
		fbLabel = strings.Join(cfg.FontFallback, ", ")
	}
	rl.DrawTextEx(font, "Fontes de fallback: "+truncateLabel(fbLabel, 42), rl.NewVector2(x, y+6), 13, 0, Theme.TextMuted)
	y += 32

	return y - startY, triggerRect
}

func (modal *SettingsModal) drawTerminalTab(font rl.Font, area rl.Rectangle, y float32, cfg *config.Config, mouse rl.Vector2, action *SettingsAction) float32 {
	startY := y
	x := area.X + 8
	w := area.Width - 16

	if len(modal.availableShells) == 0 {
		modal.availableShells = DiscoverAvailableShells(cfg.Shell)
	}
	shellIdx := 0
	for i, sh := range modal.availableShells {
		if sh == cfg.Shell {
			shellIdx = i
			break
		}
	}
	shellLabel := "$SHELL (Padrao)"
	if cfg.Shell != "" {
		shellLabel = cfg.Shell
	}
	rl.DrawTextEx(font, "Shell: "+truncateLabel(shellLabel, 32), rl.NewVector2(x, y+6), 14, 0, Theme.TextPrimary)
	if drawOptionButton(font, rl.NewRectangle(x+w-150, y, 70, 28), "< Ant", false, mouse) {
		next := (shellIdx - 1 + len(modal.availableShells)) % len(modal.availableShells)
		cfg.Shell = modal.availableShells[next]
		action.ShellChanged = true
		action.ConfigChanged = true
	}
	if drawOptionButton(font, rl.NewRectangle(x+w-70, y, 70, 28), "Prox >", false, mouse) {
		next := (shellIdx + 1) % len(modal.availableShells)
		cfg.Shell = modal.availableShells[next]
		action.ShellChanged = true
		action.ConfigChanged = true
	}
	y += 38

	wdStr := cfg.WorkingDirectory
	if wdStr == "" {
		wdStr = "~ (Diretorio atual)"
	}
	rl.DrawTextEx(font, "Diretorio inicial: "+truncateLabel(wdStr, 40), rl.NewVector2(x, y+4), 13, 0, Theme.TextMuted)
	y += 32

	drawBoolRow(font, x, y, w, "Herdar diretorio ao dividir", cfg.IsInheritWorkingDir(), mouse, func(v bool) {
		cfg.InheritWorkingDir = &v
		action.ConfigChanged = true
	})
	y += 38

	rl.DrawTextEx(font, fmt.Sprintf("Scrollback: %d linhas", cfg.ScrollbackLines), rl.NewVector2(x, y+6), 14, 0, Theme.TextPrimary)
	if drawOptionButton(font, rl.NewRectangle(x+w-150, y, 70, 28), "- 1000", false, mouse) {
		cfg.ScrollbackLines = config.ClampScrollbackLines(cfg.ScrollbackLines - 1000)
		action.ConfigChanged = true
	}
	if drawOptionButton(font, rl.NewRectangle(x+w-70, y, 70, 28), "+ 1000", false, mouse) {
		cfg.ScrollbackLines = config.ClampScrollbackLines(cfg.ScrollbackLines + 1000)
		action.ConfigChanged = true
	}
	y += 38

	rl.DrawTextEx(font, fmt.Sprintf("Velocidade do scroll: %dx", cfg.ScrollMultiplier), rl.NewVector2(x, y+6), 14, 0, Theme.TextPrimary)
	if drawOptionButton(font, rl.NewRectangle(x+w-150, y, 70, 28), "- 1", false, mouse) {
		cfg.ScrollMultiplier = config.ClampScrollMultiplier(cfg.ScrollMultiplier - 1)
		action.ConfigChanged = true
	}
	if drawOptionButton(font, rl.NewRectangle(x+w-70, y, 70, 28), "+ 1", false, mouse) {
		cfg.ScrollMultiplier = config.ClampScrollMultiplier(cfg.ScrollMultiplier + 1)
		action.ConfigChanged = true
	}
	y += 38

	drawBoolRow(font, x, y, w, "Copiar ao selecionar", cfg.IsCopyOnSelect(), mouse, func(v bool) {
		cfg.CopyOnSelect = &v
		action.ConfigChanged = true
	})
	y += 38

	drawBoolRow(font, x, y, w, "Confirmar ao fechar aba", cfg.ConfirmClose, mouse, func(v bool) {
		cfg.ConfirmClose = v
		action.ConfigChanged = true
	})
	y += 38

	rl.DrawTextEx(font, "Bell (alerta):", rl.NewVector2(x, y+6), 14, 0, Theme.TextMuted)
	bells := [3]struct{ id, label string }{{"visual", "Visual"}, {"toast", "Toast"}, {"none", "Mudo"}}
	bx := x + w - 256
	for _, b := range bells {
		if drawOptionButton(font, rl.NewRectangle(bx, y, 80, 28), b.label, cfg.Bell == b.id, mouse) {
			cfg.Bell = b.id
			action.ConfigChanged = true
		}
		bx += 88
	}
	y += 40

	drawBoolRow(font, x, y, w, "Notificacoes desktop (OSC 9/777)", cfg.IsDesktopNotifications(), mouse, func(v bool) {
		cfg.DesktopNotifications = &v
		action.ConfigChanged = true
	})
	y += 38

	drawBoolRow(font, x, y, w, "Aviso de paste inseguro", cfg.IsUnsafePasteWarning(), mouse, func(v bool) {
		cfg.UnsafePasteWarning = &v
		action.ConfigChanged = true
	})
	y += 38

	rl.DrawTextEx(font, fmt.Sprintf("Target FPS: %d", cfg.TargetFPS), rl.NewVector2(x, y+6), 14, 0, Theme.TextPrimary)
	if drawOptionButton(font, rl.NewRectangle(x+w-150, y, 70, 28), "- 15", false, mouse) {
		cfg.TargetFPS -= 15
		if cfg.TargetFPS < 30 {
			cfg.TargetFPS = 30
		}
		action.ConfigChanged = true
	}
	if drawOptionButton(font, rl.NewRectangle(x+w-70, y, 70, 28), "+ 15", false, mouse) {
		cfg.TargetFPS += 15
		if cfg.TargetFPS > 240 {
			cfg.TargetFPS = 240
		}
		action.ConfigChanged = true
	}
	y += 42

	return y - startY
}

func (modal *SettingsModal) drawShadersTab(font rl.Font, area rl.Rectangle, y float32, cfg *config.Config, shaderSummary string, mouse rl.Vector2, action *SettingsAction) float32 {
	startY := y
	x := area.X + 8
	w := area.Width - 16

	dispShader := shaderSummary
	if dispShader == "" {
		dispShader = "Desligada"
	}
	rl.DrawTextEx(font, "Shader ativa: "+truncateLabel(dispShader, 34), rl.NewVector2(x, y+6), 14, 0, Theme.TextPrimary)
	if drawOptionButton(font, rl.NewRectangle(x+w-150, y, 70, 28), "< Ant", false, mouse) {
		action.ShaderStep = -1
	}
	if drawOptionButton(font, rl.NewRectangle(x+w-70, y, 70, 28), "Prox >", false, mouse) {
		action.ShaderStep = 1
	}
	y += 46

	rl.DrawTextEx(font, "Cadeia multi-pass configurada (config.json):", rl.NewVector2(x, y), 13, 0, Theme.TextMuted)
	y += 24
	if len(cfg.Shaders) == 0 {
		rl.DrawTextEx(font, "Nenhuma shader multi-pass definida.", rl.NewVector2(x+8, y), 13, 0, Theme.TextMuted)
		y += 24
	} else {
		for i, sh := range cfg.Shaders {
			rl.DrawTextEx(font, fmt.Sprintf("%d. %s", i+1, truncateLabel(sh, 54)), rl.NewVector2(x+8, y), 13, 0, Theme.TextPrimary)
			y += 22
		}
	}
	y += 16
	rl.DrawTextEx(font, "Dica: Ctrl+Shift+S alterna shaders; Ctrl+Shift+R recarrega.", rl.NewVector2(x, y), 12, 0, Theme.TextMuted)
	y += 24

	return y - startY
}

func (modal *SettingsModal) drawKeybindsEnvTab(font rl.Font, area rl.Rectangle, y float32, cfg *config.Config, mouse rl.Vector2, action *SettingsAction) float32 {
	startY := y
	x := area.X + 8
	w := area.Width - 16

	rl.DrawTextEx(font, "Atalhos de teclado:", rl.NewVector2(x, y+4), 14, 0, Theme.TextPrimary)
	if drawOptionButton(font, rl.NewRectangle(x+w-140, y, 140, 26), "Restaurar Padroes", false, mouse) {
		action.ResetKeybinds = true
	}
	y += 34

	merged := config.DefaultKeybindings()
	for k, v := range cfg.Keybindings {
		merged[k] = v
	}
	keys := make([]string, 0, len(merged))
	for k := range merged {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		rl.DrawTextEx(font, k, rl.NewVector2(x+8, y), 13, 0, Theme.TextMuted)
		rl.DrawTextEx(font, merged[k], rl.NewVector2(x+w-190, y), 13, 0, Theme.TextPrimary)
		y += 22
	}

	y += 14
	rl.DrawTextEx(font, "Variaveis de ambiente (env):", rl.NewVector2(x, y), 14, 0, Theme.TextPrimary)
	y += 24
	if len(cfg.Env) == 0 {
		rl.DrawTextEx(font, "Nenhuma variavel customizada em config.json.", rl.NewVector2(x+8, y), 13, 0, Theme.TextMuted)
		y += 22
	} else {
		envKeys := make([]string, 0, len(cfg.Env))
		for k := range cfg.Env {
			envKeys = append(envKeys, k)
		}
		sort.Strings(envKeys)
		for _, k := range envKeys {
			rl.DrawTextEx(font, fmt.Sprintf("%s=%s", k, truncateLabel(cfg.Env[k], 42)), rl.NewVector2(x+8, y), 13, 0, Theme.TextPrimary)
			y += 22
		}
	}
	return y - startY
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

func (modal *SettingsModal) drawColorsTab(font rl.Font, boxRect rl.Rectangle, themeName string, mouse rl.Vector2, action *SettingsAction) {
	pad := float32(24)
	y := boxRect.Y + 90
	rl.DrawTextEx(font, "Tema: "+themeName, rl.NewVector2(boxRect.X+pad, y+6), 14, 0, Theme.TextPrimary)
	if drawOptionButton(font, rl.NewRectangle(boxRect.X+boxRect.Width-pad-150, y, 70, 28), "< Ant", false, mouse) {
		action.ThemeStep = -1
		modal.EditingField = ""
	}
	if drawOptionButton(font, rl.NewRectangle(boxRect.X+boxRect.Width-pad-70, y, 70, 28), "Prox >", false, mouse) {
		action.ThemeStep = 1
		modal.EditingField = ""
	}

	ov := CurrentColorOverrides()
	fields := []struct {
		id    string
		label string
		hex   string
	}{
		{"bg", "Fundo", ov.Background},
		{"fg", "Texto", ov.Foreground},
		{"sidebar", "Sidebar", ov.Sidebar},
		{"accent", "Destaque", ov.Accent},
		{"cursor", "Cursor", ov.Cursor},
	}

	y += 40
	for _, f := range fields {
		rl.DrawTextEx(font, f.label, rl.NewVector2(boxRect.X+pad, y+6), 13, 0, Theme.TextMuted)
		sw := rl.NewRectangle(boxRect.X+130, y+2, 24, 24)
		if c, ok := ParseHexColor(f.hex); ok {
			rl.DrawRectangleRounded(sw, 0.3, 4, c)
			rl.DrawRectangleRoundedLinesEx(sw, 0.3, 4, 1, Theme.BorderSubtle)
		}
		inp := rl.NewRectangle(boxRect.X+164, y, 120, 28)
		focused := modal.EditingField == f.id
		val := f.hex
		if focused {
			val = modal.HexInput
		}
		DrawInputBox(font, inp, val, "#RRGGBB", focused, false)
		if rl.IsMouseButtonPressed(rl.MouseLeftButton) && (rl.CheckCollisionPointRec(mouse, inp) || rl.CheckCollisionPointRec(mouse, sw)) {
			modal.EditingField = f.id
			modal.HexInput = f.hex
		}
		y += 34
	}

	y += 6
	rl.DrawTextEx(font, "Paleta ANSI (0-15):", rl.NewVector2(boxRect.X+pad, y), 13, 0, Theme.TextMuted)
	y += 20
	for i := 0; i < 16; i++ {
		col := i % 8
		row := i / 8
		sw := rl.NewRectangle(boxRect.X+pad+float32(col)*28, y+float32(row)*26, 22, 20)
		if c, ok := ParseHexColor(ov.ANSI[i]); ok {
			rl.DrawRectangleRounded(sw, 0.25, 4, c)
		}
		if modal.SelectedANSI == i {
			rl.DrawRectangleRoundedLinesEx(sw, 0.25, 4, 1.5, Theme.Accent)
		} else {
			rl.DrawRectangleRoundedLinesEx(sw, 0.25, 4, 1, Theme.BorderSubtle)
		}
		if rl.IsMouseButtonPressed(rl.MouseLeftButton) && rl.CheckCollisionPointRec(mouse, sw) {
			modal.SelectedANSI = i
			modal.EditingField = fmt.Sprintf("ansi:%d", i)
			modal.HexInput = ov.ANSI[i]
		}
	}

	ansiFieldID := fmt.Sprintf("ansi:%d", modal.SelectedANSI)
	ansiInp := rl.NewRectangle(boxRect.X+pad+8*28+10, y+10, 120, 28)
	ansiFocused := modal.EditingField == ansiFieldID
	ansiVal := ov.ANSI[modal.SelectedANSI]
	if ansiFocused {
		ansiVal = modal.HexInput
	}
	DrawInputBox(font, ansiInp, ansiVal, "#RRGGBB", ansiFocused, false)
	if rl.IsMouseButtonPressed(rl.MouseLeftButton) && rl.CheckCollisionPointRec(mouse, ansiInp) {
		modal.EditingField = ansiFieldID
		modal.HexInput = ov.ANSI[modal.SelectedANSI]
	}

	footerY := boxRect.Y + boxRect.Height - 48
	nameRect := rl.NewRectangle(boxRect.X+pad, footerY, 210, 32)
	DrawInputBox(font, nameRect, modal.ThemeNameInput, "Nome do novo tema...", modal.EditingField == "theme_name", false)
	if rl.IsMouseButtonPressed(rl.MouseLeftButton) && rl.CheckCollisionPointRec(mouse, nameRect) {
		modal.EditingField = "theme_name"
	}

	saveThemeBtn := rl.NewRectangle(boxRect.X+pad+220, footerY, 110, 32)
	if DrawButton(font, saveThemeBtn, "Salvar Tema", true, rl.CheckCollisionPointRec(mouse, saveThemeBtn)) {
		if name := strings.TrimSpace(modal.ThemeNameInput); name != "" {
			action.SaveCustomTheme = name
			modal.ThemeNameInput = ""
			modal.EditingField = ""
		}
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

// DiscoverAvailableShells returns ["" (default $SHELL), ...installed executable shells].
func DiscoverAvailableShells(current string) []string {
	var candidates []string
	if data, err := os.ReadFile("/etc/shells"); err == nil {
		candidates = parseShellsList(string(data))
	}
	if len(candidates) == 0 {
		candidates = []string{"/bin/bash", "/bin/zsh", "/usr/bin/zsh", "/usr/bin/fish", "/usr/bin/nu", "/bin/sh"}
	}

	result := []string{""}
	seen := map[string]bool{"": true}
	addIfExec := func(p string) {
		p = strings.TrimSpace(p)
		if p == "" {
			return
		}
		info, err := os.Stat(p)
		if err != nil || info.IsDir() || info.Mode()&0o111 == 0 {
			return
		}
		key := p
		if resolved, err := filepath.EvalSymlinks(p); err == nil {
			key = resolved
		}
		if seen[key] {
			return
		}
		seen[key] = true
		result = append(result, p)
	}

	for _, c := range candidates {
		addIfExec(c)
	}
	if cur := strings.TrimSpace(current); cur != "" {
		found := false
		for _, r := range result {
			if r == cur {
				found = true
				break
			}
		}
		if !found {
			result = append(result, cur)
		}
	}
	return result
}

func parseShellsList(content string) []string {
	var out []string
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		out = append(out, line)
	}
	return out
}
