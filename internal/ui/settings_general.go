package ui

import (
	"fmt"
	"gemtty/internal/config"
	"strings"

	rl "gemtty/internal/gfx"
)

func (modal *SettingsModal) drawGeneralPage(
	titleFont, bodyFont, labelFont, monoFont rl.Font,
	baseX, innerW, startY float32,
	cfg *config.Config,
	opacity float32,
	availableFonts []string,
	listFontStyles func(string) []string,
	mouse rl.Vector2,
	action *SettingsAction,
) float32 {
	y := startY
	rowH := float32(int(58*UIScale + 0.5))

	// Section 1: Aparência e barra
	y = drawSettingsSectionHeader(titleFont, bodyFont, baseX, y, "Aparência e barra", "Escolha como as sessões são exibidas e as cores do buffer do terminal.")
	csdMode := !cfg.IsWindowDecorations()
	card1Rows := float32(11)
	if csdMode {
		card1Rows = 14
	}
	card1 := rl.NewRectangle(baseX, y, innerW, rowH*card1Rows)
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

	// Row 1.2: Comportamento da barra lateral
	rY += rowH
	rl.DrawLineEx(rl.NewVector2(baseX, rY), rl.NewVector2(baseX+innerW, rY), 1, Theme.OutlineVariant)
	drawSettingsRowText(bodyFont, baseX+18, rY, rowH, "Comportamento da barra lateral", "Mantém a barra sempre travada ou oculta dinamicamente ao afastar o mouse.")
	modeSeg := rl.NewRectangle(baseX+innerW-196, rY+15, 178, 28)
	rl.DrawRectangleRounded(modeSeg, 1.0, 12, WithUIOpacity(Theme.Surface))
	rl.DrawRectangleRoundedLinesEx(modeSeg, 1.0, 12, 1, Theme.OutlineVariant)
	sidebarModes := [2]struct{ id, label string }{
		{"pinned", "Travada"},
		{"auto-hide", "Dinâmica"},
	}
	mSegW := (modeSeg.Width - 6) / 2
	for i, opt := range sidebarModes {
		sr := rl.NewRectangle(modeSeg.X+3+float32(i)*mSegW, modeSeg.Y+3, mSegW, modeSeg.Height-6)
		active := config.NormalizeSidebarDefaultState(cfg.SidebarDefaultState) == opt.id
		hovered := rl.CheckCollisionPointRec(mouse, sr)
		tc := Theme.OnChromeMuted
		if active {
			rl.DrawRectangleRounded(sr, 1.0, 10, WithUIOpacity(Theme.ChromeActive))
			tc = Theme.OnChromeActive
		} else if hovered {
			rl.DrawRectangleRounded(sr, 1.0, 10, WithUIOpacity(Theme.ChromeHover))
			tc = Theme.OnChromeFrame
		}
		sz := rl.MeasureTextEx(labelFont, opt.label, TypeLabelSm, 0)
		rl.DrawTextEx(labelFont, opt.label, rl.NewVector2(sr.X+(sr.Width-sz.X)/2, sr.Y+(sr.Height-sz.Y)/2), TypeLabelSm, 0, tc)
		if !active && hovered && rl.IsMouseButtonPressed(rl.MouseLeftButton) {
			cfg.SidebarDefaultState = opt.id
			action.ConfigChanged = true
		}
	}

	// Row 1.3: Tema do terminal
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

	// Row 1.4: Opacidade global
	rY += rowH
	rl.DrawLineEx(rl.NewVector2(baseX, rY), rl.NewVector2(baseX+innerW, rY), 1, Theme.OutlineVariant)
	drawSettingsRowText(bodyFont, baseX+18, rY, rowH, "Opacidade global", "Ajusta a transparência geral da janela (redefine ajustes individuais).")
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

	// Row 1.5: Opacidade da barra lateral
	rY += rowH
	rl.DrawLineEx(rl.NewVector2(baseX, rY), rl.NewVector2(baseX+innerW, rY), 1, Theme.OutlineVariant)
	drawSettingsRowText(bodyFont, baseX+18, rY, rowH, "Opacidade da barra lateral", "Define a transparência apenas da barra lateral (independente do terminal).")
	curSBOp := cfg.EffectiveSidebarOpacity(opacity)
	if drawOptionButton(labelFont, rl.NewRectangle(themeRight-32, rY+15, 32, 28), "+", false, mouse) {
		v := curSBOp + 0.05
		if v > 1.0 {
			v = 1.0
		}
		cfg.SidebarOpacity = &v
		action.ConfigChanged = true
	}
	sbOpText := fmt.Sprintf("%.0f%%", curSBOp*100)
	sbOpPill := rl.NewRectangle(themeRight-96, rY+15, 58, 28)
	rl.DrawRectangleRounded(sbOpPill, roundnessForRadius(sbOpPill, 6), 6, WithUIOpacity(Theme.SurfaceContainerHigh))
	rl.DrawRectangleRoundedLinesEx(sbOpPill, roundnessForRadius(sbOpPill, 6), 6, 1, Theme.OutlineVariant)
	sbOpSz := rl.MeasureTextEx(monoFont, sbOpText, TypeMonoSm, 0)
	rl.DrawTextEx(monoFont, sbOpText, rl.NewVector2(sbOpPill.X+(sbOpPill.Width-sbOpSz.X)/2, sbOpPill.Y+(sbOpPill.Height-sbOpSz.Y)/2), TypeMonoSm, 0, Theme.OnChromeFrame)
	if drawOptionButton(labelFont, rl.NewRectangle(themeRight-134, rY+15, 32, 28), "-", false, mouse) {
		v := curSBOp - 0.05
		if v < 0.2 {
			v = 0.2
		}
		cfg.SidebarOpacity = &v
		action.ConfigChanged = true
	}

	drawOpacityRow := func(title, desc string, cur float32, set func(float32)) {
		rY += rowH
		rl.DrawLineEx(rl.NewVector2(baseX, rY), rl.NewVector2(baseX+innerW, rY), 1, Theme.OutlineVariant)
		drawSettingsRowText(bodyFont, baseX+18, rY, rowH, title, desc)
		if drawOptionButton(labelFont, rl.NewRectangle(themeRight-32, rY+15, 32, 28), "+", false, mouse) {
			v := cur + 0.05
			if v > 1.0 {
				v = 1.0
			}
			set(v)
			action.ConfigChanged = true
		}
		txt := fmt.Sprintf("%.0f%%", cur*100)
		pill := rl.NewRectangle(themeRight-96, rY+15, 58, 28)
		rl.DrawRectangleRounded(pill, roundnessForRadius(pill, 6), 6, WithUIOpacity(Theme.SurfaceContainerHigh))
		rl.DrawRectangleRoundedLinesEx(pill, roundnessForRadius(pill, 6), 6, 1, Theme.OutlineVariant)
		sz := rl.MeasureTextEx(monoFont, txt, TypeMonoSm, 0)
		rl.DrawTextEx(monoFont, txt, rl.NewVector2(pill.X+(pill.Width-sz.X)/2, pill.Y+(pill.Height-sz.Y)/2), TypeMonoSm, 0, Theme.OnChromeFrame)
		if drawOptionButton(labelFont, rl.NewRectangle(themeRight-134, rY+15, 32, 28), "-", false, mouse) {
			v := cur - 0.05
			if v < 0.2 {
				v = 0.2
			}
			set(v)
			action.ConfigChanged = true
		}
	}

	// Row 1.6: Opacidade do terminal (e fundo)
	drawOpacityRow("Opacidade do terminal", "Define a transparência apenas do fundo/área do terminal.", cfg.EffectiveTerminalOpacity(opacity), func(v float32) {
		val := v
		cfg.TerminalOpacity = &val
	})

	// Row 1.7: Opacidade da barra superior (somente modo Flange CSD)
	if csdMode {
		drawOpacityRow("Opacidade da barra superior", "Define a transparência da barra de título no modo Flange (CSD).", cfg.EffectiveTitlebarOpacity(opacity), func(v float32) {
			val := v
			cfg.TitlebarOpacity = &val
		})
	}

	// Row 1.8: Desfoque de fundo (Blur)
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

	// Row 1.6: Decoração da janela
	rY += rowH
	rl.DrawLineEx(rl.NewVector2(baseX, rY), rl.NewVector2(baseX+innerW, rY), 1, Theme.OutlineVariant)
	drawSettingsRowText(bodyFont, baseX+18, rY, rowH, "Decoração da janela", "Usa a barra do Desktop ou a decoração própria do Flange (reinicie para aplicar).")
	decSeg := rl.NewRectangle(baseX+innerW-196, rY+15, 178, 28)
	rl.DrawRectangleRounded(decSeg, 1.0, 12, WithUIOpacity(Theme.Surface))
	rl.DrawRectangleRoundedLinesEx(decSeg, 1.0, 12, 1, Theme.OutlineVariant)
	decOpts := [2]struct {
		native bool
		label  string
	}{
		{true, "Desktop"},
		{false, "Flange"},
	}
	dSegW := (decSeg.Width - 6) / 2
	for i, opt := range decOpts {
		sr := rl.NewRectangle(decSeg.X+3+float32(i)*dSegW, decSeg.Y+3, dSegW, decSeg.Height-6)
		active := cfg.IsWindowDecorations() == opt.native
		hovered := rl.CheckCollisionPointRec(mouse, sr)
		tc := Theme.OnChromeMuted
		if active {
			rl.DrawRectangleRounded(sr, 1.0, 10, WithUIOpacity(Theme.ChromeActive))
			tc = Theme.OnChromeActive
		} else if hovered {
			rl.DrawRectangleRounded(sr, 1.0, 10, WithUIOpacity(Theme.ChromeHover))
			tc = Theme.OnChromeFrame
		}
		sz := rl.MeasureTextEx(labelFont, opt.label, TypeLabelSm, 0)
		rl.DrawTextEx(labelFont, opt.label, rl.NewVector2(sr.X+(sr.Width-sz.X)/2, sr.Y+(sr.Height-sz.Y)/2), TypeLabelSm, 0, tc)
		if !active && hovered && rl.IsMouseButtonPressed(rl.MouseLeftButton) {
			v := opt.native
			cfg.WindowDecorations = &v
			action.ConfigChanged = true
		}
	}

	// Row 1.7: Lado dos botões da janela (modo Flange)
	if csdMode {
		rY += rowH
		rl.DrawLineEx(rl.NewVector2(baseX, rY), rl.NewVector2(baseX+innerW, rY), 1, Theme.OutlineVariant)
		drawSettingsRowText(bodyFont, baseX+18, rY, rowH, "Botões da janela", "Lado dos botões minimizar, maximizar e fechar no modo Flange.")
		btnSeg := rl.NewRectangle(baseX+innerW-196, rY+15, 178, 28)
		rl.DrawRectangleRounded(btnSeg, 1.0, 12, WithUIOpacity(Theme.Surface))
		rl.DrawRectangleRoundedLinesEx(btnSeg, 1.0, 12, 1, Theme.OutlineVariant)
		btnPosOpts := [2]struct{ id, label string }{
			{"left", "Esquerda"},
			{"right", "Direita"},
		}
		bSegW := (btnSeg.Width - 6) / 2
		for i, opt := range btnPosOpts {
			sr := rl.NewRectangle(btnSeg.X+3+float32(i)*bSegW, btnSeg.Y+3, bSegW, btnSeg.Height-6)
			active := config.NormalizeWindowButtonsPosition(cfg.WindowButtonsPosition) == opt.id
			hovered := rl.CheckCollisionPointRec(mouse, sr)
			tc := Theme.OnChromeMuted
			if active {
				rl.DrawRectangleRounded(sr, 1.0, 10, WithUIOpacity(Theme.ChromeActive))
				tc = Theme.OnChromeActive
			} else if hovered {
				rl.DrawRectangleRounded(sr, 1.0, 10, WithUIOpacity(Theme.ChromeHover))
				tc = Theme.OnChromeFrame
			}
			sz := rl.MeasureTextEx(labelFont, opt.label, TypeLabelSm, 0)
			rl.DrawTextEx(labelFont, opt.label, rl.NewVector2(sr.X+(sr.Width-sz.X)/2, sr.Y+(sr.Height-sz.Y)/2), TypeLabelSm, 0, tc)
			if !active && hovered && rl.IsMouseButtonPressed(rl.MouseLeftButton) {
				cfg.WindowButtonsPosition = opt.id
				action.ConfigChanged = true
			}
		}
	}

	// Row 1.8: Arredondamento do terminal
	rY += rowH
	rl.DrawLineEx(rl.NewVector2(baseX, rY), rl.NewVector2(baseX+innerW, rY), 1, Theme.OutlineVariant)
	drawSettingsRowText(bodyFont, baseX+18, rY, rowH, "Arredondamento do terminal", "Raio em pixels dos cantos internos do terminal (0 = reto).")
	curRadius := cfg.EffectiveCornerRadius()
	if drawOptionButton(labelFont, rl.NewRectangle(themeRight-32, rY+15, 32, 28), "+", false, mouse) {
		v := config.ClampCornerRadius(curRadius + 2)
		cfg.CornerRadius = &v
		action.ConfigChanged = true
	}
	crText := fmt.Sprintf("%.0fpx", curRadius)
	crPill := rl.NewRectangle(themeRight-96, rY+15, 58, 28)
	rl.DrawRectangleRounded(crPill, roundnessForRadius(crPill, 6), 6, WithUIOpacity(Theme.SurfaceContainerHigh))
	rl.DrawRectangleRoundedLinesEx(crPill, roundnessForRadius(crPill, 6), 6, 1, Theme.OutlineVariant)
	crSz := rl.MeasureTextEx(monoFont, crText, TypeMonoSm, 0)
	rl.DrawTextEx(monoFont, crText, rl.NewVector2(crPill.X+(crPill.Width-crSz.X)/2, crPill.Y+(crPill.Height-crSz.Y)/2), TypeMonoSm, 0, Theme.OnChromeFrame)
	if drawOptionButton(labelFont, rl.NewRectangle(themeRight-134, rY+15, 32, 28), "-", false, mouse) {
		v := config.ClampCornerRadius(curRadius - 2)
		cfg.CornerRadius = &v
		action.ConfigChanged = true
	}

	// Row 1.9: Arredondamento da janela (somente modo Flange CSD)
	if csdMode {
		rY += rowH
		rl.DrawLineEx(rl.NewVector2(baseX, rY), rl.NewVector2(baseX+innerW, rY), 1, Theme.OutlineVariant)
		drawSettingsRowText(bodyFont, baseX+18, rY, rowH, "Arredondamento da janela", "Raio em pixels dos cantos externos no modo Flange (0 = reto).")
		curWinRadius := cfg.EffectiveWindowCornerRadius()
		if drawOptionButton(labelFont, rl.NewRectangle(themeRight-32, rY+15, 32, 28), "+", false, mouse) {
			v := config.ClampCornerRadius(curWinRadius + 2)
			cfg.WindowCornerRadius = &v
			action.ConfigChanged = true
		}
		wrText := fmt.Sprintf("%.0fpx", curWinRadius)
		wrPill := rl.NewRectangle(themeRight-96, rY+15, 58, 28)
		rl.DrawRectangleRounded(wrPill, roundnessForRadius(wrPill, 6), 6, WithUIOpacity(Theme.SurfaceContainerHigh))
		rl.DrawRectangleRoundedLinesEx(wrPill, roundnessForRadius(wrPill, 6), 6, 1, Theme.OutlineVariant)
		wrSz := rl.MeasureTextEx(monoFont, wrText, TypeMonoSm, 0)
		rl.DrawTextEx(monoFont, wrText, rl.NewVector2(wrPill.X+(wrPill.Width-wrSz.X)/2, wrPill.Y+(wrPill.Height-wrSz.Y)/2), TypeMonoSm, 0, Theme.OnChromeFrame)
		if drawOptionButton(labelFont, rl.NewRectangle(themeRight-134, rY+15, 32, 28), "-", false, mouse) {
			v := config.ClampCornerRadius(curWinRadius - 2)
			cfg.WindowCornerRadius = &v
			action.ConfigChanged = true
		}
	}

	// Row 1.10: Placa de vídeo (GPU)
	rY += rowH
	rl.DrawLineEx(rl.NewVector2(baseX, rY), rl.NewVector2(baseX+innerW, rY), 1, Theme.OutlineVariant)
	drawSettingsRowText(bodyFont, baseX+18, rY, rowH, "Placa de vídeo (GPU)", "Escolhe qual GPU Vulkan usar na inicialização (reinicie para aplicar).")
	gpuSeg := rl.NewRectangle(baseX+innerW-196, rY+15, 178, 28)
	rl.DrawRectangleRounded(gpuSeg, 1.0, 12, WithUIOpacity(Theme.Surface))
	rl.DrawRectangleRoundedLinesEx(gpuSeg, 1.0, 12, 1, Theme.OutlineVariant)
	gpuOpts := [2]struct {
		discrete bool
		label    string
	}{
		{false, "Integrada"},
		{true, "Dedicada"},
	}
	gSegW := (gpuSeg.Width - 6) / 2
	for i, opt := range gpuOpts {
		sr := rl.NewRectangle(gpuSeg.X+3+float32(i)*gSegW, gpuSeg.Y+3, gSegW, gpuSeg.Height-6)
		active := cfg.PreferDiscreteGPU == opt.discrete
		hovered := rl.CheckCollisionPointRec(mouse, sr)
		tc := Theme.OnChromeMuted
		if active {
			rl.DrawRectangleRounded(sr, 1.0, 10, WithUIOpacity(Theme.ChromeActive))
			tc = Theme.OnChromeActive
		} else if hovered {
			rl.DrawRectangleRounded(sr, 1.0, 10, WithUIOpacity(Theme.ChromeHover))
			tc = Theme.OnChromeFrame
		}
		sz := rl.MeasureTextEx(labelFont, opt.label, TypeLabelSm, 0)
		rl.DrawTextEx(labelFont, opt.label, rl.NewVector2(sr.X+(sr.Width-sz.X)/2, sr.Y+(sr.Height-sz.Y)/2), TypeLabelSm, 0, tc)
		if !active && hovered && rl.IsMouseButtonPressed(rl.MouseLeftButton) {
			cfg.PreferDiscreteGPU = opt.discrete
			action.ConfigChanged = true
		}
	}

	y = card1.Y + card1.Height + 28

	// Section 2: Tipografia e cursor
	y = drawSettingsSectionHeader(titleFont, bodyFont, baseX, y, "Tipografia e cursor", "Fonte monoespaçada, tamanho base e comportamento do cursor ativo.")
	card2 := rl.NewRectangle(baseX, y, innerW, rowH*5)
	drawSettingsCardBg(card2)

	// Row 2.1: Fonte do terminal
	rY = card2.Y
	drawSettingsRowText(bodyFont, baseX+18, rY, rowH, "Fonte do terminal", "Clique na fonte para abrir o seletor de família e estilo/peso.")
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

	openFontPicker := func(target, family, style string) {
		modal.EditingField = ""
		modal.FontDropdownOpen = false
		modal.FontPickerTarget = target
		modal.FontPickerSearch = ""
		modal.FontPickerFamily = family
		modal.FontPickerStyle = config.NormalizeFontWeight(style)
		if target == "terminal" {
			modal.FontPickerSize = cfg.FontSize
		} else if target == "ui_mono" {
			modal.FontPickerSize = config.ClampUIMonoFontSize(cfg.UIMonoFontSize)
		} else {
			modal.FontPickerSize = config.ClampUIFontSize(cfg.UIFontSize)
		}
		modal.FontPickerScroll = 0
		modal.FontPickerStyleScroll = 0
		modal.FontPickerSizeScroll = 0
		if listFontStyles != nil {
			modal.FontPickerStyles = listFontStyles(family)
		} else {
			modal.FontPickerStyles = []string{"Regular"}
		}
		if len(modal.FontPickerStyles) == 0 {
			modal.FontPickerStyles = []string{"Regular"}
		}
		modal.unloadFontPreview()
	}

	termFontBtn := rl.NewRectangle(sizeMinus.X-228, rY+15, 220, 28)
	curFam := cfg.FontFamily
	if curFam == "" {
		curFam = "Padrão"
	}
	curStyle := config.NormalizeFontWeight(cfg.FontWeight)
	termLabel := fmt.Sprintf("%s · %s", curFam, curStyle)
	if drawOptionButton(bodyFont, termFontBtn, truncateLabel(termLabel, 26), false, mouse) {
		openFontPicker("terminal", cfg.FontFamily, cfg.FontWeight)
	}

	// Row 2.2: Fonte da interface (UI)
	rY += rowH
	rl.DrawLineEx(rl.NewVector2(baseX, rY), rl.NewVector2(baseX+innerW, rY), 1, Theme.OutlineVariant)
	drawSettingsRowText(bodyFont, baseX+18, rY, rowH, "Fonte da interface", "Escala a interface inteira junto com o tamanho da fonte (padrão: Geist).")
	uiSizePlus := rl.NewRectangle(themeRight-28, rY+15, 28, 28)
	uiSizePill := rl.NewRectangle(uiSizePlus.X-52, rY+15, 48, 28)
	uiSizeMinus := rl.NewRectangle(uiSizePill.X-32, rY+15, 28, 28)
	if drawOptionButton(labelFont, uiSizePlus, "+", false, mouse) {
		cfg.UIFontSize = config.ClampUIFontSize(cfg.UIFontSize + 1)
		action.ConfigChanged = true
	}
	if drawOptionButton(labelFont, uiSizeMinus, "-", false, mouse) {
		cfg.UIFontSize = config.ClampUIFontSize(cfg.UIFontSize - 1)
		action.ConfigChanged = true
	}
	rl.DrawRectangleRounded(uiSizePill, roundnessForRadius(uiSizePill, 6), 6, WithUIOpacity(Theme.SurfaceContainerHigh))
	rl.DrawRectangleRoundedLinesEx(uiSizePill, roundnessForRadius(uiSizePill, 6), 6, 1, Theme.OutlineVariant)
	uiSzText := fmt.Sprintf("%dpx", config.ClampUIFontSize(cfg.UIFontSize))
	uiSzMeasure := rl.MeasureTextEx(monoFont, uiSzText, TypeMonoSm, 0)
	rl.DrawTextEx(monoFont, uiSzText, rl.NewVector2(uiSizePill.X+(uiSizePill.Width-uiSzMeasure.X)/2, uiSizePill.Y+(uiSizePill.Height-uiSzMeasure.Y)/2), TypeMonoSm, 0, Theme.OnChromeFrame)

	uiFontBtn := rl.NewRectangle(uiSizeMinus.X-228, rY+15, 220, 28)
	uiFontLabel := cfg.UIFontFamily
	if uiFontLabel == "" {
		uiFontLabel = "Padrão (Geist)"
	}
	if drawOptionButton(bodyFont, uiFontBtn, truncateLabel(uiFontLabel, 26), false, mouse) {
		openFontPicker("ui", cfg.UIFontFamily, "")
	}

	// Row 2.3: Fonte mono da interface (UI Mono)
	rY += rowH
	rl.DrawLineEx(rl.NewVector2(baseX, rY), rl.NewVector2(baseX+innerW, rY), 1, Theme.OutlineVariant)
	drawSettingsRowText(bodyFont, baseX+18, rY, rowH, "Fonte mono da interface", "Fonte usada em atalhos, valores e códigos (padrão: Geist Mono).")
	uiMonoSizePlus := rl.NewRectangle(themeRight-28, rY+15, 28, 28)
	uiMonoSizePill := rl.NewRectangle(uiMonoSizePlus.X-52, rY+15, 48, 28)
	uiMonoSizeMinus := rl.NewRectangle(uiMonoSizePill.X-32, rY+15, 28, 28)
	if drawOptionButton(labelFont, uiMonoSizePlus, "+", false, mouse) {
		cfg.UIMonoFontSize = config.ClampUIMonoFontSize(cfg.UIMonoFontSize + 1)
		action.ConfigChanged = true
	}
	if drawOptionButton(labelFont, uiMonoSizeMinus, "-", false, mouse) {
		cfg.UIMonoFontSize = config.ClampUIMonoFontSize(cfg.UIMonoFontSize - 1)
		action.ConfigChanged = true
	}
	rl.DrawRectangleRounded(uiMonoSizePill, roundnessForRadius(uiMonoSizePill, 6), 6, WithUIOpacity(Theme.SurfaceContainerHigh))
	rl.DrawRectangleRoundedLinesEx(uiMonoSizePill, roundnessForRadius(uiMonoSizePill, 6), 6, 1, Theme.OutlineVariant)
	uiMonoSzText := fmt.Sprintf("%dpx", config.ClampUIMonoFontSize(cfg.UIMonoFontSize))
	uiMonoSzMeasure := rl.MeasureTextEx(monoFont, uiMonoSzText, TypeMonoSm, 0)
	rl.DrawTextEx(monoFont, uiMonoSzText, rl.NewVector2(uiMonoSizePill.X+(uiMonoSizePill.Width-uiMonoSzMeasure.X)/2, uiMonoSizePill.Y+(uiMonoSizePill.Height-uiMonoSzMeasure.Y)/2), TypeMonoSm, 0, Theme.OnChromeFrame)

	uiMonoBtn := rl.NewRectangle(uiMonoSizeMinus.X-228, rY+15, 220, 28)
	uiMonoLabel := cfg.UIMonoFontFamily
	if uiMonoLabel == "" {
		uiMonoLabel = "Padrão (Geist Mono)"
	}
	if drawOptionButton(bodyFont, uiMonoBtn, truncateLabel(uiMonoLabel, 26), false, mouse) {
		openFontPicker("ui_mono", cfg.UIMonoFontFamily, "")
	}

	// Row 2.5: Estilo do cursor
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

	return (card3.Y + card3.Height) - startY
}
