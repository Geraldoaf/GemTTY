package ui

import (
	"fmt"
	"gemtty/internal/config"
	"math"
	"sort"
	"strings"

	rl "gemtty/internal/gfx"
)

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
