package app

import (
	"fmt"
	"gemtty/internal/config"
	"gemtty/internal/ui"
	"math"
	"path/filepath"
	"strings"

	rl "gemtty/internal/gfx"
)

func buildShaderPresets(cfg config.Config) []shaderPreset {
	presets := []shaderPreset{
		{label: "Desligada", paths: nil},
	}

	if len(cfg.Shaders) > 0 {
		resolved := make([]string, 0, len(cfg.Shaders))
		for _, entry := range cfg.Shaders {
			if shaderPath := config.ResolveShaderPath(entry); shaderPath != "" {
				resolved = append(resolved, shaderPath)
			}
		}
		if len(resolved) > 0 {
			presets = append(presets, shaderPreset{
				label: "Config",
				paths: resolved,
			})
		}
	}

	// Descobre shaders do usuário (~/.config/gemtty/shaders) e embutidas (./shaders)
	for _, shaderPath := range config.DiscoverShaders() {
		presets = append(presets, shaderPreset{
			label: filepath.Base(shaderPath),
			paths: []string{shaderPath},
		})
	}

	return presets
}

func (app *App) cycleShader(step int) {
	if len(app.shaderPresets) <= 1 {
		app.showToast("Nenhuma shader encontrada (~/.config/gemtty/shaders ou ./shaders)")
		return
	}
	totalPresets := len(app.shaderPresets)
	app.presetIdx = (app.presetIdx + step + totalPresets) % totalPresets
	preset := app.shaderPresets[app.presetIdx]
	errMsg := app.pipeline.LoadShaders(preset.paths)
	if errMsg != "" {
		app.showToast("Erro shader: " + errMsg)
		return
	}
	if len(preset.paths) == 0 {
		app.cfg.Shaders = nil
	} else {
		app.cfg.Shaders = append([]string(nil), preset.paths...)
	}
	rl.RequestRedraw()
	app.showToast(fmt.Sprintf("Shader (%d/%d): %s", app.presetIdx+1, totalPresets, app.pipeline.ActiveSummary()))
}

func (app *App) reloadShadersAndConfig() {
	var prevLabel string
	if app.presetIdx >= 0 && app.presetIdx < len(app.shaderPresets) {
		prevLabel = app.shaderPresets[app.presetIdx].label
	}

	newCfg := config.Load()
	app.cfg.Shaders = newCfg.Shaders
	app.cfg.ShaderParams = newCfg.ShaderParams
	app.cfg.PaneGap = newCfg.PaneGap
	app.cfg.PaneBorderSize = newCfg.PaneBorderSize
	app.cfg.Theme = newCfg.Theme
	app.cfg.Colors = newCfg.Colors
	ui.RegisterCustomThemes(config.LoadCustomThemes())
	ui.ApplyTheme(app.cfg.Theme, app.cfg.Colors)
	app.pipeline.SetClearColor(bgColorWithOpacity(app.opacity))
	app.pipeline.SetParamOverrides(app.cfg.ShaderParams)
	if newCfg.FontFamily != app.cfg.FontFamily || newCfg.FontSize != app.cfg.FontSize || newCfg.FontWeight != app.cfg.FontWeight {
		app.applyFont(newCfg.FontFamily, newCfg.FontSize, newCfg.FontWeight)
	}
	if newCfg.SessionUI != app.cfg.SessionUI {
		app.applySessionUI(newCfg.SessionUI)
	} else {
		app.resizeAllPanes()
	}

	app.shaderPresets = buildShaderPresets(app.cfg)
	app.presetIdx = 0
	for presetIdx, preset := range app.shaderPresets {
		if preset.label == prevLabel {
			app.presetIdx = presetIdx
			break
		}
	}

	if prevLabel == "Config" && app.presetIdx < len(app.shaderPresets) && app.shaderPresets[app.presetIdx].label == "Config" {
		if errMsg := app.pipeline.LoadShaders(app.shaderPresets[app.presetIdx].paths); errMsg != "" {
			app.showToast("Erro shader: " + errMsg)
			return
		}
		app.showToast("Config recarregada: " + app.pipeline.ActiveSummary())
		return
	}

	if app.pipeline.HasShaders() {
		reloaded, errMsg := app.pipeline.ForceReload()
		if errMsg != "" {
			app.showToast("Erro shader: " + errMsg)
		} else if reloaded {
			app.showToast("Shader recarregada: " + app.pipeline.ActiveSummary())
		}
		return
	}

	app.showToast(fmt.Sprintf("Lista de shaders atualizada (%d disponíveis)", len(app.shaderPresets)-1))
}

func (app *App) applyFontSize(newSize int) {
	app.applyFont(app.cfg.FontFamily, newSize, app.cfg.FontWeight)
}

func (app *App) applyFont(family string, newSize int, weight string) {
	if app.reloadFont == nil {
		return
	}
	if newSize < 10 {
		newSize = 10
	}
	if newSize > 42 {
		newSize = 42
	}
	weight = config.NormalizeFontWeight(weight)
	if family != app.cfg.FontFamily && app.listFontStyles != nil {
		styles := app.listFontStyles(family)
		if len(styles) == 0 {
			styles = []string{"Regular"}
		}
		app.availableFontStyles = styles
		found := false
		for _, s := range styles {
			if strings.EqualFold(s, weight) {
				weight = s
				found = true
				break
			}
		}
		if !found {
			weight = styles[0]
		}
	}
	if family == app.cfg.FontFamily && newSize == app.cfg.FontSize && strings.EqualFold(weight, app.cfg.FontWeight) {
		return
	}
	newFonts := app.reloadFont(family, newSize, weight)
	app.fonts.Unload()
	app.fonts = newFonts
	app.font = newFonts.Regular
	ui.InitTypography(newFonts.Regular, app.cfg.UIFontFamily, app.cfg.UIMonoFontFamily, app.cfg.UIFontSize, app.cfg.UIMonoFontSize)
	app.appliedUIFontFamily = app.cfg.UIFontFamily
	app.appliedUIMonoFamily = app.cfg.UIMonoFontFamily
	app.appliedUIFontSize = app.cfg.UIFontSize
	app.appliedUIMonoFontSize = app.cfg.UIMonoFontSize
	app.cfg.FontFamily = family
	app.cfg.FontSize = newSize
	app.cfg.FontWeight = weight

	cw, ch := measureCellMetrics(app.font, newSize)
	if cw > 0 {
		app.charWidth = cw
	}
	if ch > 0 {
		app.charHeight = ch
	}
	app.resetCursorAnimations()
	app.resizeAllPanes()
	rl.RequestRedraw()
	if family == "" {
		app.showToast(fmt.Sprintf("Fonte: JetBrains Mono (%dpx)", newSize))
	} else {
		app.showToast(fmt.Sprintf("Fonte: %s (%dpx)", family, newSize))
	}
}

func (app *App) adjustFontSize(delta int) {
	app.applyFontSize(app.cfg.FontSize + delta)
}

func (app *App) resetFontSize() {
	app.applyFontSize(app.defaultFontSize)
}

func (app *App) resetCursorAnimations() {
	for _, pane := range app.panes {
		pane.hasLastCursor = false
	}
}

func (app *App) adjustOpacity(delta float32) {
	app.opacity = clampOpacity(float32(math.Round(float64(app.opacity+delta)*20) / 20))
	app.cfg.TerminalOpacity = nil
	app.cfg.SidebarOpacity = nil
	app.cfg.TitlebarOpacity = nil
	if sb, ok := app.sessionUI.(*ui.Sidebar); ok {
		sb.SetOpacity(-1)
	}
	app.pipeline.SetClearColor(bgColorWithOpacity(app.opacity))
	app.showToast(fmt.Sprintf("Opacidade global: %d%%", int(math.Round(float64(app.opacity)*100))))
}

func (app *App) adjustPaneGap(delta float32) {
	app.cfg.PaneGap = config.ClampPaneGap(app.cfg.PaneGap + delta)
	app.resizeAllPanes()
	app.showToast(fmt.Sprintf("Gap: %dpx", int(math.Round(float64(app.cfg.PaneGap)))))
}

func (app *App) adjustPaneBorder(delta float32) {
	rounded := float32(math.Round(float64(app.cfg.PaneBorderSize+delta)*2) / 2)
	app.cfg.PaneBorderSize = config.ClampPaneBorderSize(rounded)
	app.showToast(fmt.Sprintf("Borda: %.1fpx", app.cfg.PaneBorderSize))
}

func (app *App) applySessionUI(mode string) {
	normalized := config.NormalizeSessionUI(mode)
	if normalized == app.cfg.SessionUI {
		return
	}
	app.cfg.SessionUI = normalized
	app.sessionUI = ui.NewSessionUI(normalized)
	if sb, ok := app.sessionUI.(*ui.Sidebar); ok {
		sb.SetConfigWidth(config.ClampSidebarWidth(app.cfg.SidebarWidth))
		sb.SetDefaultState(app.cfg.SidebarDefaultState)
		sb.SetPosition(app.cfg.SidebarPosition)
		if app.cfg.SidebarOpacity != nil {
			sb.SetOpacity(*app.cfg.SidebarOpacity)
		} else {
			sb.SetOpacity(-1)
		}
		if app.window.csdActive {
			sb.SetTopOffset(ui.TitleBarHeight)
		}
	}
	app.resetCursorAnimations()
	app.resizeAllPanes()
}

// cycleSidebarState alterna entre sidebar automática, fixa aberta e fechada fixa.
func (app *App) cycleSidebarState() bool {
	sidebar, ok := app.sessionUI.(*ui.Sidebar)
	if !ok {
		return false
	}
	state := sidebar.CycleState()
	app.showToast(state.Label())
	app.resizeAllPanes()
	return true
}

func (app *App) saveCurrentConfig() {
	app.cfg.BackgroundOpacity = app.opacity
	if app.presetIdx == 0 {
		app.cfg.Shaders = nil
	} else if app.presetIdx > 0 && app.presetIdx < len(app.shaderPresets) {
		preset := app.shaderPresets[app.presetIdx]
		if preset.label != "Config" {
			app.cfg.Shaders = []string{preset.label}
		}
	}

	if err := config.Save(app.cfg); err != nil {
		app.showToast("Erro ao salvar config: " + err.Error())
		return
	}
	app.showToast("Config salva em ~/.config/gemtty/config.json")
}

func (app *App) applyLiveConfig() {
	app.syncBackdropBlur()
	rl.SetTargetFPS(int32(app.cfg.TargetFPS))
	if app.window.csdActive {
		app.syncCSDHitTest()
	}
	if app.cfg.UIFontFamily != app.appliedUIFontFamily || app.cfg.UIMonoFontFamily != app.appliedUIMonoFamily || app.cfg.UIFontSize != app.appliedUIFontSize || app.cfg.UIMonoFontSize != app.appliedUIMonoFontSize {
		ui.InitTypography(app.font, app.cfg.UIFontFamily, app.cfg.UIMonoFontFamily, app.cfg.UIFontSize, app.cfg.UIMonoFontSize)
		app.appliedUIFontFamily = app.cfg.UIFontFamily
		app.appliedUIMonoFamily = app.cfg.UIMonoFontFamily
		app.appliedUIFontSize = app.cfg.UIFontSize
		app.appliedUIMonoFontSize = app.cfg.UIMonoFontSize
	}
	app.syncRegionShaders()
	if sb, ok := app.sessionUI.(*ui.Sidebar); ok {
		sb.SetConfigWidth(app.cfg.SidebarWidth)
		sb.SetDefaultState(app.cfg.SidebarDefaultState)
		sb.SetPosition(app.cfg.SidebarPosition)
		if app.cfg.SidebarOpacity != nil {
			sb.SetOpacity(*app.cfg.SidebarOpacity)
		} else {
			sb.SetOpacity(-1)
		}
		if app.window.csdActive {
			sb.SetTopOffset(ui.TitleBarHeight)
		}
	}
	for _, pane := range app.panes {
		if pane != nil && pane.instance != nil && pane.instance.VT != nil {
			pane.instance.VT.SetScrollbackMaxLines(app.cfg.ScrollbackLines)
		}
	}
	app.syncGroups()
	app.resizeAllPanes()
}

func (app *App) handleSettingsAction(action ui.SettingsAction) {
	if action.Close {
		app.settings.IsOpen = false
		return
	}
	if action.SetSessionUI != "" {
		app.applySessionUI(action.SetSessionUI)
	}
	if action.OpacityDelta != 0 {
		app.adjustOpacity(action.OpacityDelta)
	}
	if action.ShaderStep != 0 {
		app.cycleShader(action.ShaderStep)
	}
	if action.SetFontFamily != nil {
		app.applyFont(*action.SetFontFamily, app.cfg.FontSize, app.cfg.FontWeight)
	}
	if action.SetFontWeight != nil {
		app.applyFont(app.cfg.FontFamily, app.cfg.FontSize, *action.SetFontWeight)
	}
	if action.FontSizeDelta != 0 {
		app.adjustFontSize(action.FontSizeDelta)
	}
	if action.ResetAllDefaults {
		def := config.Config{
			FontWeight:            "Regular",
			FontSize:              18,
			UIFontSize:            13,
			UIMonoFontSize:        12,
			LineHeight:            1.0,
			BackgroundOpacity:     0.88,
			BlurRadius:            4.0,
			WindowPaddingX:        10,
			WindowPaddingY:        6,
			WindowButtonsPosition: "right",
			TargetFPS:             0,
			SessionUI:             "sidebar",
			SidebarPosition:       "left",
			SidebarDefaultState:   "auto-hide",
			SidebarWidth:          228,
			PaneGap:               6,
			PaneBorderSize:        2,
			ScrollbackLines:       10000,
			ScrollMultiplier:      3,
			Bell:                  "visual",
			Theme:                 "canario",
			ShaderRegion:          "terminal",
		}
		app.cfg = def
		app.opacity = clampOpacity(def.BackgroundOpacity)
		ui.ApplyTheme(def.Theme, def.Colors)
		app.pipeline.SetClearColor(bgColorWithOpacity(app.opacity))
		app.applyFont(def.FontFamily, def.FontSize, def.FontWeight)
		app.applyLiveConfig()
		app.showToast("Configurações restauradas para o padrão")
	}
	if action.ResetKeybinds {
		app.cfg.Keybindings = nil
		app.showToast("Atalhos restaurados")
	}
	if action.SetKeybindKey != "" {
		if app.cfg.Keybindings == nil {
			app.cfg.Keybindings = config.DefaultKeybindings()
		}
		app.cfg.Keybindings[action.SetKeybindKey] = action.SetKeybindVal
		app.showToast("Atalho atualizado: " + action.SetKeybindVal)
	}
	if action.ConfigChanged {
		app.applyLiveConfig()
	}
	if action.SetShell != nil {
		app.cfg.Shell = *action.SetShell
	}
	if action.ShellChanged {
		disp := app.cfg.Shell
		if disp == "" {
			disp = "$SHELL (Padrao)"
		}
		app.showToast("Shell: " + disp + " (novas abas)")
	}
	if action.ThemeStep != 0 {
		themes := ui.AvailableThemes()
		curr := 0
		for i, name := range themes {
			if name == app.cfg.Theme {
				curr = i
				break
			}
		}
		next := (curr + action.ThemeStep + len(themes)) % len(themes)
		app.cfg.Theme = themes[next]
		app.cfg.Colors = nil
		ui.ApplyTheme(app.cfg.Theme, nil)
		app.pipeline.SetClearColor(bgColorWithOpacity(app.opacity))
		app.showToast("Tema: " + app.cfg.Theme)
	}
	if action.ApplyColors != nil {
		app.cfg.Colors = action.ApplyColors
		ui.ApplyTheme(app.cfg.Theme, app.cfg.Colors)
		app.pipeline.SetClearColor(bgColorWithOpacity(app.opacity))
	}
	if action.SaveCustomTheme != "" {
		ov := ui.CurrentColorOverrides()
		if err := config.SaveCustomTheme(action.SaveCustomTheme, ov); err != nil {
			app.showToast("Erro tema: " + err.Error())
		} else {
			ui.RegisterCustomThemes(config.LoadCustomThemes())
			app.cfg.Theme = config.SanitizeThemeName(action.SaveCustomTheme)
			app.cfg.Colors = nil
			ui.ApplyTheme(app.cfg.Theme, nil)
			app.pipeline.SetClearColor(bgColorWithOpacity(app.opacity))
			app.showToast("Tema salvo: " + app.cfg.Theme)
		}
	}
	if action.GapDelta != 0 {
		app.adjustPaneGap(action.GapDelta)
	}
	if action.BorderDelta != 0 {
		app.adjustPaneBorder(action.BorderDelta)
	}
	if action.SaveConfig {
		app.saveCurrentConfig()
	}
}

func (app *App) handleVaultAction(act ui.VaultAction) {
	if act.UnlockMaster != "" && !app.vaultModal.Busy {
		app.vaultModal.Busy = true
		app.vaultModal.ErrorMsg = ""
		pwd := act.UnlockMaster
		go func() {
			app.vaultUnlockCh <- app.vault.Unlock(pwd)
		}()
	}
	if act.SaveEntry != nil {
		if err := app.vault.Upsert(*act.SaveEntry); err != nil {
			app.vaultModal.ErrorMsg = err.Error()
		} else {
			app.showToast("Perfil salvo: " + act.SaveEntry.Name)
		}
	}
	if act.DeleteName != "" {
		if err := app.vault.Delete(act.DeleteName); err != nil {
			app.showToast("Erro ao remover: " + err.Error())
		}
	}
	if act.LockVault {
		app.vault.Lock()
		app.showToast("Cofre trancado")
	}
	if act.FillEntry != nil {
		if focused := app.activePane(); focused != nil && focused.instance != nil && focused.instance.Session != nil {
			payload := act.FillEntry.Secret
			if act.FillEntry.SendEnter {
				payload += "\r"
			}
			_, _ = focused.instance.Session.Write([]byte(payload))
			focused.instance.ClearPasswordPrompt()
			app.notifiedPwdPrompt = false
		}
		app.vaultModal.Open = false
	}
}

func (app *App) updateSearchHighlights(jumpToCurrent bool) {
	focused := app.activePane()
	if focused == nil || focused.instance == nil {
		return
	}
	if !app.searchBar.Open || app.searchBar.Query == "" {
		focused.instance.SetSearchHighlights(nil, 0)
		app.searchBar.MatchCount = 0
		app.searchBar.CurrentIdx = 0
		return
	}
	matches := focused.instance.FindMatches(app.searchBar.Query)
	app.searchBar.MatchCount = len(matches)
	if len(matches) == 0 {
		app.searchBar.CurrentIdx = 0
		focused.instance.SetSearchHighlights(nil, 0)
		return
	}
	if app.searchBar.CurrentIdx >= len(matches) {
		app.searchBar.CurrentIdx = 0
	}
	if app.searchBar.CurrentIdx < 0 {
		app.searchBar.CurrentIdx = len(matches) - 1
	}
	focused.instance.SetSearchHighlights(matches, app.searchBar.CurrentIdx)
	if jumpToCurrent {
		focused.instance.ScrollToAbsRow(matches[app.searchBar.CurrentIdx].AbsRow)
	}
}
