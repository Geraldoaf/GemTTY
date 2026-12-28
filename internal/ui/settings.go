package ui

import (
	"fmt"
	"gemtty/internal/config"
	"gemtty/internal/version"
	"os"
	"path/filepath"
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
