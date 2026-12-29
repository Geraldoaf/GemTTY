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

func (modal *SettingsModal) drawShadersTab(
	titleFont, bodyFont, labelFont, monoFont rl.Font,
	baseX, innerW, startY float32,
	cfg *config.Config,
	shaderSummary string,
	availableShaders []string,
	mouse rl.Vector2,
	action *SettingsAction,
) float32 {
	y := startY
	rowH := float32(int(58*UIScale + 0.5))
	rightX := baseX + innerW - 18

	// Section 1: Pós-processamento
	y = drawSettingsSectionHeader(titleFont, bodyFont, baseX, y, "Pós-processamento", "Configure uma shader global ou efeitos independentes para terminal e painel.")
	card1 := rl.NewRectangle(baseX, y, innerW, rowH*3)
	drawSettingsCardBg(card1)

	// Row 1.1: Shader global
	rY := card1.Y
	drawSettingsRowText(bodyFont, baseX+18, rY, rowH, "Shader global", "Efeito principal alternado por Ctrl+Shift+S.")
	dispShader := shaderSummary
	if dispShader == "" {
		dispShader = "Desligada"
	}
	if drawOptionButton(labelFont, rl.NewRectangle(rightX-32, rY+(rowH-28)*0.5, 32, 28), ">", false, mouse) {
		action.ShaderStep = 1
	}
	shPill := rl.NewRectangle(rightX-238, rY+(rowH-28)*0.5, 200, 28)
	shRad := roundnessForRadius(shPill, 6)
	rl.DrawRectangleRounded(shPill, shRad, 6, WithUIOpacity(Theme.SurfaceContainerHigh))
	rl.DrawRectangleRoundedLinesEx(shPill, shRad, 6, 1, Theme.OutlineVariant)
	shLabel := truncateLabel(dispShader, 24)
	shSz := rl.MeasureTextEx(monoFont, shLabel, TypeMonoSm, 0)
	rl.DrawTextEx(monoFont, shLabel, rl.NewVector2(shPill.X+(shPill.Width-shSz.X)*0.5, shPill.Y+(shPill.Height-shSz.Y)*0.5), TypeMonoSm, 0, Theme.OnChromeFrame)
	if drawOptionButton(labelFont, rl.NewRectangle(rightX-276, rY+(rowH-28)*0.5, 32, 28), "<", false, mouse) {
		action.ShaderStep = -1
	}

	// Helper for region shader stepper rows
	shChoices := make([]string, 0, len(availableShaders)+1)
	shChoices = append(shChoices, "")
	shChoices = append(shChoices, availableShaders...)
	drawShaderPickerRow := func(title, desc string, current *string) {
		rY += rowH
		rl.DrawLineEx(rl.NewVector2(baseX, rY), rl.NewVector2(baseX+innerW, rY), 1, Theme.OutlineVariant)
		drawSettingsRowText(bodyFont, baseX+18, rY, rowH, title, desc)
		idx := 0
		for i, name := range shChoices {
			if name == *current {
				idx = i
				break
			}
		}
		if drawOptionButton(labelFont, rl.NewRectangle(rightX-32, rY+(rowH-28)*0.5, 32, 28), ">", false, mouse) {
			next := (idx + 1) % len(shChoices)
			*current = shChoices[next]
			action.ConfigChanged = true
		}
		disp := *current
		if disp == "" {
			disp = "Desligada"
		}
		pill := rl.NewRectangle(rightX-238, rY+(rowH-28)*0.5, 200, 28)
		pRad := roundnessForRadius(pill, 6)
		rl.DrawRectangleRounded(pill, pRad, 6, WithUIOpacity(Theme.SurfaceContainerHigh))
		rl.DrawRectangleRoundedLinesEx(pill, pRad, 6, 1, Theme.OutlineVariant)
		lbl := truncateLabel(disp, 24)
		sz := rl.MeasureTextEx(monoFont, lbl, TypeMonoSm, 0)
		rl.DrawTextEx(monoFont, lbl, rl.NewVector2(pill.X+(pill.Width-sz.X)*0.5, pill.Y+(pill.Height-sz.Y)*0.5), TypeMonoSm, 0, Theme.OnChromeFrame)
		if drawOptionButton(labelFont, rl.NewRectangle(rightX-276, rY+(rowH-28)*0.5, 32, 28), "<", false, mouse) {
			next := (idx - 1 + len(shChoices)) % len(shChoices)
			*current = shChoices[next]
			action.ConfigChanged = true
		}
	}

	// Row 1.3: Shader do terminal
	drawShaderPickerRow("Shader do terminal", "Aplica um efeito exclusivo na área do terminal.", &cfg.TerminalShader)

	// Row 1.4: Shader do painel (barra lateral)
	drawShaderPickerRow("Shader do painel", "Aplica um efeito exclusivo na barra lateral.", &cfg.SidebarShader)
	y = card1.Y + card1.Height + 24

	// Section 2: Cadeia multi-pass
	y = drawSettingsSectionHeader(titleFont, bodyFont, baseX, y, "Cadeia multi-pass", "Shaders configuradas em config.json (Ctrl+Shift+S alterna · Ctrl+Shift+R recarrega).")
	if len(cfg.Shaders) == 0 {
		const emptyH = float32(52)
		card2 := rl.NewRectangle(baseX, y, innerW, emptyH)
		drawSettingsCardBg(card2)
		msg := "Nenhuma shader multi-pass definida em config.json."
		mSz := rl.MeasureTextEx(bodyFont, msg, TypeBodySm, 0)
		rl.DrawTextEx(bodyFont, msg, rl.NewVector2(baseX+18, card2.Y+(emptyH-mSz.Y)*0.5), TypeBodySm, 0, Theme.OnChromeMuted)
		y = card2.Y + card2.Height
	} else {
		const passRowH = float32(46)
		card2 := rl.NewRectangle(baseX, y, innerW, passRowH*float32(len(cfg.Shaders)))
		drawSettingsCardBg(card2)
		for i, sh := range cfg.Shaders {
			rowY := card2.Y + float32(i)*passRowH
			if i > 0 {
				rl.DrawLineEx(rl.NewVector2(baseX, rowY), rl.NewVector2(baseX+innerW, rowY), 1, Theme.OutlineVariant)
			}
			badge := rl.NewRectangle(baseX+18, rowY+(passRowH-24)*0.5, 24, 24)
			bRad := roundnessForRadius(badge, 6)
			rl.DrawRectangleRounded(badge, bRad, 6, WithUIOpacity(Theme.SurfaceContainerHigh))
			rl.DrawRectangleRoundedLinesEx(badge, bRad, 6, 1, Theme.OutlineVariant)
			numTxt := fmt.Sprintf("%d", i+1)
			nSz := rl.MeasureTextEx(monoFont, numTxt, TypeMonoSm, 0)
			rl.DrawTextEx(monoFont, numTxt, rl.NewVector2(badge.X+(badge.Width-nSz.X)*0.5, badge.Y+(badge.Height-nSz.Y)*0.5), TypeMonoSm, 0, Theme.OnChromeMuted)

			name := truncateLabel(sh, 64)
			nameSz := rl.MeasureTextEx(monoFont, name, TypeMonoSm, 0)
			rl.DrawTextEx(monoFont, name, rl.NewVector2(badge.X+badge.Width+12, rowY+(passRowH-nameSz.Y)*0.5), TypeMonoSm, 0, Theme.OnChromeFrame)
		}
		y = card2.Y + card2.Height
	}

	return y - startY
}

type keybindMeta struct {
	key   string
	title string
	desc  string
}

var keybindCatalog = []keybindMeta{
	{"new_tab", "Nova sessão", "Abre uma nova sessão de terminal."},
	{"close_pane", "Fechar painel", "Encerra o painel ou sessão em foco."},
	{"split_vertical", "Dividir verticalmente", "Divide o painel ativo lado a lado."},
	{"split_horiz", "Dividir horizontalmente", "Divide o painel ativo acima e abaixo."},
	{"copy", "Copiar seleção", "Copia o texto selecionado para a área de transferência."},
	{"paste", "Colar", "Cola o conteúdo da área de transferência no terminal."},
	{"find", "Buscar no terminal", "Abre a barra de busca no histórico da sessão."},
	{"prompt_prev", "Prompt anterior", "Salta para o comando anterior no histórico."},
	{"prompt_next", "Próximo prompt", "Salta para o próximo comando no histórico."},
	{"toggle_sidebar", "Alternar barra lateral", "Mostra ou oculta a barra lateral de sessões."},
	{"toggle_shaders", "Alternar shaders", "Ativa ou desativa os efeitos de shader."},
	{"settings", "Configurações", "Abre ou fecha o painel de configurações."},
}

func splitKeyCombo(combo string) []string {
	combo = strings.TrimSpace(combo)
	if combo == "" {
		return nil
	}
	parts := strings.Split(combo, "+")
	tokens := make([]string, 0, len(parts))
	for _, p := range parts {
		t := strings.TrimSpace(p)
		if t != "" {
			tokens = append(tokens, t)
		}
	}
	if len(tokens) == 0 {
		return []string{combo}
	}
	return tokens
}

func drawKeycapsRight(monoFont rl.Font, rightX, rowY, rowH float32, combo string) {
	tokens := splitKeyCombo(combo)
	if len(tokens) == 0 {
		return
	}
	const capH = float32(24)
	const capPadX = float32(8)
	const sepGap = float32(5)
	capY := rowY + (rowH-capH)*0.5

	plusSz := rl.MeasureTextEx(monoFont, "+", TypeMonoSm, 0)
	curX := rightX
	for i := len(tokens) - 1; i >= 0; i-- {
		tok := tokens[i]
		tSz := rl.MeasureTextEx(monoFont, tok, TypeMonoSm, 0)
		capW := tSz.X + capPadX*2
		if capW < 24 {
			capW = 24
		}
		capRect := rl.NewRectangle(curX-capW, capY, capW, capH)
		r := roundnessForRadius(capRect, 6)
		rl.DrawRectangleRounded(capRect, r, 6, WithUIOpacity(Theme.SurfaceContainerHigh))
		rl.DrawRectangleRoundedLinesEx(capRect, r, 6, 1, Theme.OutlineVariant)
		rl.DrawTextEx(
			monoFont,
			tok,
			rl.NewVector2(capRect.X+(capRect.Width-tSz.X)*0.5, capRect.Y+(capRect.Height-tSz.Y)*0.5),
			TypeMonoSm,
			0,
			Theme.OnChromeFrame,
		)
		curX = capRect.X
		if i > 0 {
			curX -= sepGap + plusSz.X
			rl.DrawTextEx(
				monoFont,
				"+",
				rl.NewVector2(curX, capY+(capH-plusSz.Y)*0.5),
				TypeMonoSm,
				0,
				Theme.OnChromeMuted,
			)
			curX -= sepGap
		}
	}
}

func (modal *SettingsModal) drawKeybindsEnvTab(
	titleFont, bodyFont, labelFont, monoFont rl.Font,
	baseX, innerW, startY float32,
	cfg *config.Config,
	mouse rl.Vector2,
	action *SettingsAction,
) float32 {
	y := startY
	rowH := float32(int(54*UIScale + 0.5))

	// Section 1: Atalhos de teclado
	headerY := y
	y = drawSettingsSectionHeader(titleFont, bodyFont, baseX, y, "Atalhos de teclado", "Combinações de teclas para navegação, divisão de painéis e ações rápidas.")
	resetRect := rl.NewRectangle(baseX+innerW-152, headerY+4, 152, 28)
	if drawOptionButton(labelFont, resetRect, "Restaurar padrões", false, mouse) {
		action.ResetKeybinds = true
	}

	merged := config.DefaultKeybindings()
	for k, v := range cfg.Keybindings {
		merged[k] = v
	}

	metaMap := make(map[string]keybindMeta, len(keybindCatalog))
	orderedKeys := make([]string, 0, len(merged))
	seen := make(map[string]bool, len(merged))
	for _, m := range keybindCatalog {
		metaMap[m.key] = m
		if _, ok := merged[m.key]; ok {
			orderedKeys = append(orderedKeys, m.key)
			seen[m.key] = true
		}
	}
	var extraKeys []string
	for k := range merged {
		if !seen[k] {
			extraKeys = append(extraKeys, k)
		}
	}
	sort.Strings(extraKeys)
	orderedKeys = append(orderedKeys, extraKeys...)

	card1 := rl.NewRectangle(baseX, y, innerW, rowH*float32(len(orderedKeys)))
	drawSettingsCardBg(card1)

	rightX := baseX + innerW - 18
	for i, k := range orderedKeys {
		rY := card1.Y + float32(i)*rowH
		if i > 0 {
			rl.DrawLineEx(rl.NewVector2(baseX, rY), rl.NewVector2(baseX+innerW, rY), 1, Theme.OutlineVariant)
		}
		rowRect := rl.NewRectangle(baseX, rY, innerW, rowH)
		hoveredRow := rl.CheckCollisionPointRec(mouse, rowRect)
		isRecording := modal.RecordingKeybind == k
		if isRecording {
			rl.DrawRectangleRec(rowRect, WithUIOpacity(Theme.PrimaryContainer))
		} else if hoveredRow {
			rl.DrawRectangleRec(rowRect, WithUIOpacity(Theme.ChromeHover))
		}
		if m, ok := metaMap[k]; ok {
			drawSettingsRowText(bodyFont, baseX+18, rY, rowH, m.title, m.desc)
		} else {
			drawSettingsRowText(bodyFont, baseX+18, rY, rowH, k, "Atalho personalizado em config.json.")
		}
		if isRecording {
			recRect := rl.NewRectangle(rightX-176, rY+(rowH-26)*0.5, 176, 26)
			recRad := roundnessForRadius(recRect, 6)
			rl.DrawRectangleRounded(recRect, recRad, 6, Theme.Surface)
			rl.DrawRectangleRoundedLinesEx(recRect, recRad, 6, 1.5, Theme.Primary)
			msg := "Pressione as teclas..."
			mSz := rl.MeasureTextEx(monoFont, msg, TypeMonoSm, 0)
			rl.DrawTextEx(monoFont, msg, rl.NewVector2(recRect.X+(recRect.Width-mSz.X)*0.5, recRect.Y+(recRect.Height-mSz.Y)*0.5), TypeMonoSm, 0, Theme.Primary)
		} else {
			drawKeycapsRight(monoFont, rightX, rY, rowH, merged[k])
		}
		if hoveredRow && rl.IsMouseButtonPressed(rl.MouseLeftButton) {
			modal.RecordingKeybind = k
		}
	}
	y = card1.Y + card1.Height + 26

	// Section 2: Variáveis de ambiente
	y = drawSettingsSectionHeader(titleFont, bodyFont, baseX, y, "Variáveis de ambiente", "Variáveis extras injetadas em novas sessões via config.json.")
	if len(cfg.Env) == 0 {
		const emptyH = float32(52)
		card2 := rl.NewRectangle(baseX, y, innerW, emptyH)
		drawSettingsCardBg(card2)
		emptyMsg := "Nenhuma variável customizada em config.json."
		eSz := rl.MeasureTextEx(bodyFont, emptyMsg, TypeBodySm, 0)
		rl.DrawTextEx(bodyFont, emptyMsg, rl.NewVector2(baseX+18, card2.Y+(emptyH-eSz.Y)*0.5), TypeBodySm, 0, Theme.OnChromeMuted)
		y = card2.Y + card2.Height
	} else {
		const envRowH = float32(46)
		envKeys := make([]string, 0, len(cfg.Env))
		for k := range cfg.Env {
			envKeys = append(envKeys, k)
		}
		sort.Strings(envKeys)
		card2 := rl.NewRectangle(baseX, y, innerW, envRowH*float32(len(envKeys)))
		drawSettingsCardBg(card2)
		for i, k := range envKeys {
			rY := card2.Y + float32(i)*envRowH
			if i > 0 {
				rl.DrawLineEx(rl.NewVector2(baseX, rY), rl.NewVector2(baseX+innerW, rY), 1, Theme.OutlineVariant)
			}
			kSz := rl.MeasureTextEx(monoFont, k, TypeMonoSm, 0)
			rl.DrawTextEx(monoFont, k, rl.NewVector2(baseX+18, rY+(envRowH-kSz.Y)*0.5), TypeMonoSm, 0, Theme.OnChromeFrame)

			val := truncateLabel(cfg.Env[k], 42)
			vSz := rl.MeasureTextEx(monoFont, val, TypeMonoSm, 0)
			pillW := vSz.X + 18
			if pillW > innerW*0.55 {
				pillW = innerW * 0.55
			}
			pill := rl.NewRectangle(rightX-pillW, rY+(envRowH-26)*0.5, pillW, 26)
			pr := roundnessForRadius(pill, 6)
			rl.DrawRectangleRounded(pill, pr, 6, WithUIOpacity(Theme.SurfaceContainerHigh))
			rl.DrawRectangleRoundedLinesEx(pill, pr, 6, 1, Theme.OutlineVariant)
			rl.DrawTextEx(monoFont, val, rl.NewVector2(pill.X+(pill.Width-vSz.X)*0.5, pill.Y+(pill.Height-vSz.Y)*0.5), TypeMonoSm, 0, Theme.OnChromeMuted)
		}
		y = card2.Y + card2.Height
	}
	return y - startY
}

func (modal *SettingsModal) drawColorsTab(
	titleFont, bodyFont, labelFont, monoFont rl.Font,
	baseX, innerW, startY float32,
	themeName string,
	mouse rl.Vector2,
	action *SettingsAction,
) float32 {
	y := startY
	rowH := float32(int(54*UIScale + 0.5))
	rightX := baseX + innerW - 18

	ov := CurrentColorOverrides()
	drawColorFieldRow := func(rY float32, id, title, desc, hex string) {
		drawSettingsRowText(bodyFont, baseX+18, rY, rowH, title, desc)

		inp := rl.NewRectangle(rightX-116, rY+(rowH-28)*0.5, 116, 28)
		sw := rl.NewRectangle(inp.X-34, rY+(rowH-24)*0.5, 24, 24)
		swR := roundnessForRadius(sw, 6)
		if c, ok := ParseHexColor(hex); ok {
			rl.DrawRectangleRounded(sw, swR, 6, c)
		}
		rl.DrawRectangleRoundedLinesEx(sw, swR, 6, 1, Theme.OutlineVariant)

		focused := modal.EditingField == id
		val := hex
		if focused {
			val = modal.HexInput
		}
		DrawInputBox(monoFont, inp, val, "#RRGGBB", focused, false)
		if rl.IsMouseButtonPressed(rl.MouseLeftButton) {
			if rl.CheckCollisionPointRec(mouse, sw) {
				modal.openColorPicker(id, title, hex)
			} else if rl.CheckCollisionPointRec(mouse, inp) {
				modal.EditingField = id
				modal.HexInput = hex
			}
		}
	}

	// Section 1: Tema base
	y = drawSettingsSectionHeader(titleFont, bodyFont, baseX, y, "Tema base", "Paleta inicial carregada antes das customizações manuais.")
	cardTheme := rl.NewRectangle(baseX, y, innerW, rowH)
	drawSettingsCardBg(cardTheme)
	rY := cardTheme.Y
	drawSettingsRowText(bodyFont, baseX+18, rY, rowH, "Tema ativo", "Alterne entre os temas embutidos e seus temas salvos.")
	if drawOptionButton(labelFont, rl.NewRectangle(rightX-32, rY+(rowH-28)*0.5, 32, 28), ">", false, mouse) {
		action.ThemeStep = 1
		modal.EditingField = ""
	}
	themePill := rl.NewRectangle(rightX-162, rY+(rowH-28)*0.5, 124, 28)
	tPr := roundnessForRadius(themePill, 6)
	rl.DrawRectangleRounded(themePill, tPr, 6, WithUIOpacity(Theme.SurfaceContainerHigh))
	rl.DrawRectangleRoundedLinesEx(themePill, tPr, 6, 1, Theme.OutlineVariant)
	tSz := rl.MeasureTextEx(monoFont, themeName, TypeMonoSm, 0)
	rl.DrawTextEx(monoFont, themeName, rl.NewVector2(themePill.X+(themePill.Width-tSz.X)*0.5, themePill.Y+(themePill.Height-tSz.Y)*0.5), TypeMonoSm, 0, Theme.OnChromeFrame)
	if drawOptionButton(labelFont, rl.NewRectangle(rightX-200, rY+(rowH-28)*0.5, 32, 28), "<", false, mouse) {
		action.ThemeStep = -1
		modal.EditingField = ""
	}
	y = cardTheme.Y + cardTheme.Height + 24

	// Section 2: Terminal
	y = drawSettingsSectionHeader(titleFont, bodyFont, baseX, y, "Terminal", "Cores principais do buffer de texto e do cursor do shell.")
	termFields := []struct{ id, title, desc, hex string }{
		{"bg", "Fundo do terminal", "Cor de fundo principal do buffer do shell.", ov.Background},
		{"fg", "Texto do terminal", "Cor padrão dos caracteres no buffer do shell.", ov.Foreground},
		{"cursor", "Cursor", "Cor do cursor ativo no shell.", ov.Cursor},
	}
	cardTerm := rl.NewRectangle(baseX, y, innerW, rowH*float32(len(termFields)))
	drawSettingsCardBg(cardTerm)
	for i, f := range termFields {
		rowY := cardTerm.Y + float32(i)*rowH
		if i > 0 {
			rl.DrawLineEx(rl.NewVector2(baseX, rowY), rl.NewVector2(baseX+innerW, rowY), 1, Theme.OutlineVariant)
		}
		drawColorFieldRow(rowY, f.id, f.title, f.desc, f.hex)
	}
	y = cardTerm.Y + cardTerm.Height + 24

	// Section 3: Interface
	y = drawSettingsSectionHeader(titleFont, bodyFont, baseX, y, "Interface", "Personalize o fundo da barra lateral, textos e cor de destaque.")
	uiFields := []struct{ id, title, desc, hex string }{
		{"sidebar", "Barra lateral e moldura", "Fundo da moldura externa e da barra lateral.", ov.Sidebar},
		{"ui_text", "Texto da interface", "Cor dos textos em menus, barra lateral e botões.", ov.UIText},
		{"accent", "Destaque", "Cor de ênfase em seleções, botões primários e controles ativos.", ov.Accent},
	}
	cardUI := rl.NewRectangle(baseX, y, innerW, rowH*float32(len(uiFields)))
	drawSettingsCardBg(cardUI)
	for i, f := range uiFields {
		rowY := cardUI.Y + float32(i)*rowH
		if i > 0 {
			rl.DrawLineEx(rl.NewVector2(baseX, rowY), rl.NewVector2(baseX+innerW, rowY), 1, Theme.OutlineVariant)
		}
		drawColorFieldRow(rowY, f.id, f.title, f.desc, f.hex)
	}
	y = cardUI.Y + cardUI.Height + 24

	// Section 4: Bordas e painéis
	y = drawSettingsSectionHeader(titleFont, bodyFont, baseX, y, "Bordas e painéis", "Cores independentes para janela, terminal, botões, divisórias e gaps.")
	borderFields := []struct{ id, title, desc, hex string }{
		{"window_border", "Borda da janela", "Contorno externo da janela no modo Flange (CSD).", ov.WindowBorder},
		{"terminal_border", "Borda do terminal", "Contorno da área do terminal e painéis inativos.", ov.TerminalBorder},
		{"button_border", "Borda dos botões", "Contorno de botões secundários e campos de texto.", ov.ButtonBorder},
		{"border_focus", "Borda do painel ativo", "Contorno ao redor do painel focado em tiling.", ov.BorderFocus},
		{"border", "Divisórias e cards", "Cor de cards e linhas divisórias da interface.", ov.Border},
		{"gap", "Cor dos gaps (tiling)", "Cor de preenchimento do espaço entre painéis divididos.", ov.Gap},
	}
	cardBorders := rl.NewRectangle(baseX, y, innerW, rowH*float32(len(borderFields)))
	drawSettingsCardBg(cardBorders)
	for i, f := range borderFields {
		rowY := cardBorders.Y + float32(i)*rowH
		if i > 0 {
			rl.DrawLineEx(rl.NewVector2(baseX, rowY), rl.NewVector2(baseX+innerW, rowY), 1, Theme.OutlineVariant)
		}
		drawColorFieldRow(rowY, f.id, f.title, f.desc, f.hex)
	}
	y = cardBorders.Y + cardBorders.Height + 24

	// Section 5: Paleta ANSI (0–15)
	y = drawSettingsSectionHeader(titleFont, bodyFont, baseX, y, "Paleta ANSI (0–15)", "Selecione uma cor da paleta para ajustar seu código hexadecimal.")
	const ansiCardH = float32(96)
	cardANSI := rl.NewRectangle(baseX, y, innerW, ansiCardH)
	drawSettingsCardBg(cardANSI)

	const swW = float32(32)
	const swH = float32(24)
	const swGap = float32(8)
	gridY := cardANSI.Y + (ansiCardH-(swH*2+swGap))*0.5
	for i := 0; i < 16; i++ {
		col := i % 8
		row := i / 8
		sw := rl.NewRectangle(baseX+18+float32(col)*(swW+swGap), gridY+float32(row)*(swH+swGap), swW, swH)
		sr := roundnessForRadius(sw, 6)
		if c, ok := ParseHexColor(ov.ANSI[i]); ok {
			rl.DrawRectangleRounded(sw, sr, 6, c)
		}
		if modal.SelectedANSI == i {
			rl.DrawRectangleRoundedLinesEx(sw, sr, 6, 2, Theme.Primary)
		} else {
			rl.DrawRectangleRoundedLinesEx(sw, sr, 6, 1, Theme.OutlineVariant)
		}
		if rl.IsMouseButtonPressed(rl.MouseLeftButton) && rl.CheckCollisionPointRec(mouse, sw) {
			modal.SelectedANSI = i
			modal.openColorPicker(fmt.Sprintf("ansi:%d", i), fmt.Sprintf("ANSI %d", i), ov.ANSI[i])
		}
	}

	ansiFieldID := fmt.Sprintf("ansi:%d", modal.SelectedANSI)
	ansiLabel := fmt.Sprintf("ANSI %d", modal.SelectedANSI)
	ansiLblSz := rl.MeasureTextEx(monoFont, ansiLabel, TypeMonoSm, 0)
	ansiInp := rl.NewRectangle(rightX-116, cardANSI.Y+42, 116, 28)
	ansiSw := rl.NewRectangle(ansiInp.X-34, cardANSI.Y+44, 24, 24)
	ansiSwR := roundnessForRadius(ansiSw, 6)
	rl.DrawTextEx(monoFont, ansiLabel, rl.NewVector2(rightX-ansiLblSz.X, cardANSI.Y+20), TypeMonoSm, 0, Theme.OnChromeMuted)
	if c, ok := ParseHexColor(ov.ANSI[modal.SelectedANSI]); ok {
		rl.DrawRectangleRounded(ansiSw, ansiSwR, 6, c)
	}
	rl.DrawRectangleRoundedLinesEx(ansiSw, ansiSwR, 6, 1, Theme.OutlineVariant)

	ansiFocused := modal.EditingField == ansiFieldID
	ansiVal := ov.ANSI[modal.SelectedANSI]
	if ansiFocused {
		ansiVal = modal.HexInput
	}
	DrawInputBox(monoFont, ansiInp, ansiVal, "#RRGGBB", ansiFocused, false)
	if rl.IsMouseButtonPressed(rl.MouseLeftButton) {
		if rl.CheckCollisionPointRec(mouse, ansiSw) {
			modal.openColorPicker(ansiFieldID, ansiLabel, ov.ANSI[modal.SelectedANSI])
		} else if rl.CheckCollisionPointRec(mouse, ansiInp) {
			modal.EditingField = ansiFieldID
			modal.HexInput = ov.ANSI[modal.SelectedANSI]
		}
	}
	y = cardANSI.Y + cardANSI.Height + 24

	// Section 5: Salvar como tema
	y = drawSettingsSectionHeader(titleFont, bodyFont, baseX, y, "Salvar como tema", "Exporta as cores atuais como um novo tema reutilizável.")
	const saveCardH = float32(62)
	cardSave := rl.NewRectangle(baseX, y, innerW, saveCardH)
	drawSettingsCardBg(cardSave)

	const saveBtnW = float32(128)
	saveThemeBtn := rl.NewRectangle(rightX-saveBtnW, cardSave.Y+(saveCardH-32)*0.5, saveBtnW, 32)
	nameRect := rl.NewRectangle(baseX+18, cardSave.Y+(saveCardH-32)*0.5, saveThemeBtn.X-(baseX+18)-12, 32)
	DrawInputBox(bodyFont, nameRect, modal.ThemeNameInput, "Nome do novo tema...", modal.EditingField == "theme_name", false)
	if rl.IsMouseButtonPressed(rl.MouseLeftButton) && rl.CheckCollisionPointRec(mouse, nameRect) {
		modal.EditingField = "theme_name"
	}

	if DrawButton(labelFont, saveThemeBtn, "Salvar tema", true, rl.CheckCollisionPointRec(mouse, saveThemeBtn)) {
		if name := strings.TrimSpace(modal.ThemeNameInput); name != "" {
			action.SaveCustomTheme = name
			modal.ThemeNameInput = ""
			modal.EditingField = ""
		}
	}
	y = cardSave.Y + cardSave.Height

	return y - startY
}
