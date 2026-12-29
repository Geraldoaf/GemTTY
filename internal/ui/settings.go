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
	SetFontWeight   *string
	FontSizeDelta   int
	ThemeStep       int
	GapDelta        float32
	BorderDelta     float32
	SaveConfig      bool
	ConfigChanged   bool
	SetShell        *string
	ShellChanged    bool
	ApplyColors     *config.ColorOverrides
	SaveCustomTheme  string
	ResetKeybinds    bool
	ResetAllDefaults bool
	SetKeybindKey    string
	SetKeybindVal    string
}

type SettingsModal struct {
	IsOpen           bool
	ActiveTab        int // 0=Aparencia, 1=Fonte & Cursor, 2=Terminal, 3=Shaders, 4=Cores, 5=Atalhos & Env
	EditingField     string
	HexInput         string
	ThemeNameInput   string
	ShellInput       string
	SelectedANSI          int
	FontDropdownOpen      bool
	FontScrollOffset      int
	FontPickerTarget      string // "", "terminal", "ui", "ui_mono"
	FontPickerSearch      string
	FontPickerFamily      string
	FontPickerStyle       string
	FontPickerStyles      []string
	FontPickerSize        int
	FontPickerScroll      int
	FontPickerStyleScroll int
	FontPickerSizeScroll  int
	previewFont           rl.Font
	previewFamily         string
	previewStyle          string
	previewSize           int
	ColorPickerField      string
	ColorPickerTitle      string
	ColorPickerH          float32
	ColorPickerS          float32
	ColorPickerV          float32
	ColorPickerDragWheel  bool
	ColorPickerDragVal    bool
	HasUnsavedChanges     bool
	RecordingKeybind      string
	fontPickerMoveDelta   int
	fontPickerConfirm     bool
	TabScroll             [6]float32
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
		modal.FontPickerTarget = ""
		modal.FontPickerSearch = ""
		modal.unloadFontPreview()
		modal.closeColorPicker()
		modal.RecordingKeybind = ""
	}
}

func (modal *SettingsModal) HandleInput() SettingsAction {
	var action SettingsAction
	if !modal.IsOpen {
		return action
	}

	if modal.RecordingKeybind != "" {
		if rl.IsKeyPressed(rl.KeyEscape) {
			modal.RecordingKeybind = ""
			return action
		}
		if combo := captureKeyCombo(); combo != "" {
			action.SetKeybindKey = modal.RecordingKeybind
			action.SetKeybindVal = combo
			action.ConfigChanged = true
			modal.HasUnsavedChanges = true
			modal.RecordingKeybind = ""
		}
		return action
	}

	if modal.FontPickerTarget != "" {
		if rl.IsKeyPressed(rl.KeyEscape) {
			modal.FontPickerTarget = ""
			modal.FontPickerSearch = ""
			modal.fontPickerMoveDelta = 0
			modal.fontPickerConfirm = false
			modal.unloadFontPreview()
			return action
		}
		if rl.IsKeyPressed(rl.KeyUp) || rl.IsKeyPressedRepeat(rl.KeyUp) {
			modal.fontPickerMoveDelta--
		}
		if rl.IsKeyPressed(rl.KeyDown) || rl.IsKeyPressedRepeat(rl.KeyDown) {
			modal.fontPickerMoveDelta++
		}
		if rl.IsKeyPressed(rl.KeyEnter) || rl.IsKeyPressed(rl.KeyKpEnter) {
			modal.fontPickerConfirm = true
			return action
		}
		prev := modal.FontPickerSearch
		if (rl.IsKeyDown(rl.KeyLeftControl) || rl.IsKeyDown(rl.KeyRightControl)) && rl.IsKeyPressed(rl.KeyV) {
			if clip := rl.GetClipboardText(); clip != "" {
				modal.FontPickerSearch += strings.ReplaceAll(strings.ReplaceAll(clip, "\n", ""), "\r", "")
			}
		} else {
			readTypedChars(&modal.FontPickerSearch)
		}
		if rl.IsKeyPressed(rl.KeyBackspace) || rl.IsKeyPressedRepeat(rl.KeyBackspace) {
			modal.FontPickerSearch = popLastRune(modal.FontPickerSearch)
		}
		if modal.FontPickerSearch != prev {
			modal.FontPickerScroll = 0
		}
		return action
	}

	if modal.ColorPickerField != "" {
		if rl.IsKeyPressed(rl.KeyEscape) {
			modal.closeColorPicker()
		}
		return action
	}

	if modal.EditingField == "" {
		return action
	}

	if rl.IsKeyPressed(rl.KeyEscape) {
		modal.EditingField = ""
		return action
	}

	if modal.EditingField == "shell" {
		if (rl.IsKeyDown(rl.KeyLeftControl) || rl.IsKeyDown(rl.KeyRightControl)) && rl.IsKeyPressed(rl.KeyV) {
			if clip := rl.GetClipboardText(); clip != "" {
				modal.ShellInput += strings.TrimSpace(clip)
			}
		} else {
			readTypedChars(&modal.ShellInput)
		}
		if rl.IsKeyPressed(rl.KeyBackspace) || rl.IsKeyPressedRepeat(rl.KeyBackspace) {
			modal.ShellInput = popLastRune(modal.ShellInput)
		}
		if rl.IsKeyPressed(rl.KeyEnter) || rl.IsKeyPressed(rl.KeyKpEnter) {
			val := strings.TrimSpace(modal.ShellInput)
			action.SetShell = &val
			action.ShellChanged = true
			modal.HasUnsavedChanges = true
			modal.EditingField = ""
		}
		return action
	}

	if modal.ActiveTab != 4 {
		return action
	}

	if modal.EditingField == "theme_name" {
		if (rl.IsKeyDown(rl.KeyLeftControl) || rl.IsKeyDown(rl.KeyRightControl)) && rl.IsKeyPressed(rl.KeyV) {
			if clip := rl.GetClipboardText(); clip != "" {
				modal.ThemeNameInput += strings.TrimSpace(clip)
			}
		} else {
			readTypedChars(&modal.ThemeNameInput)
		}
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
	if (rl.IsKeyDown(rl.KeyLeftControl) || rl.IsKeyDown(rl.KeyRightControl)) && rl.IsKeyPressed(rl.KeyV) {
		if clip := strings.TrimSpace(rl.GetClipboardText()); clip != "" {
			var filtered string
			for _, ch := range clip {
				if ch == '#' || (ch >= '0' && ch <= '9') || (ch >= 'a' && ch <= 'f') || (ch >= 'A' && ch <= 'F') {
					if len(filtered) < 7 {
						filtered += strings.ToUpper(string(ch))
					}
				}
			}
			if filtered != "" {
				modal.HexInput = filtered
				changed = true
			}
		}
	}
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
			case "ui_text":
				ov.UIText = modal.HexInput
			case "sidebar":
				ov.Sidebar = modal.HexInput
			case "accent":
				ov.Accent = modal.HexInput
			case "window_border":
				ov.WindowBorder = modal.HexInput
			case "terminal_border":
				ov.TerminalBorder = modal.HexInput
			case "button_border":
				ov.ButtonBorder = modal.HexInput
			case "border_focus":
				ov.BorderFocus = modal.HexInput
			case "border":
				ov.Border = modal.HexInput
			case "gap":
				ov.Gap = modal.HexInput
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

func (modal *SettingsModal) Draw(font rl.Font, bounds rl.Rectangle, cfg *config.Config, opacity float32, shaderSummary string, availableFonts, availableShaders []string, listFontStyles func(string) []string) SettingsAction {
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

	saveLabel := "Salvar alterações"
	saveW := float32(146)
	if modal.HasUnsavedChanges {
		saveLabel = "Salvar alterações •"
		saveW = 160
	}
	rightEdge := baseX + innerW
	saveBtn := rl.NewRectangle(rightEdge-saveW, headerY+4, saveW, 32)
	resetBtn := rl.NewRectangle(saveBtn.X-148, headerY+4, 138, 32)
	closeBtn := rl.NewRectangle(resetBtn.X-84, headerY+4, 74, 32)

	if DrawButton(labelFont, saveBtn, saveLabel, true, rl.CheckCollisionPointRec(mouse, saveBtn)) {
		action.SaveConfig = true
		modal.HasUnsavedChanges = false
	}
	if DrawButton(labelFont, resetBtn, "Restaurar padrões", false, rl.CheckCollisionPointRec(mouse, resetBtn)) {
		action.ResetAllDefaults = true
		modal.HasUnsavedChanges = true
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
			modal.FontPickerTarget = ""
			modal.FontPickerSearch = ""
			modal.unloadFontPreview()
			modal.closeColorPicker()
			modal.RecordingKeybind = ""
		}
		tabX += tw + 8
	}

	// Header divider
	divY := tabY + 38
	rl.DrawLineEx(rl.NewVector2(bounds.X, divY), rl.NewVector2(bounds.X+bounds.Width, divY), 1, Theme.OutlineVariant)

	contentRect := rl.NewRectangle(bounds.X, divY+1, bounds.Width, bounds.Y+bounds.Height-divY-1)

	if modal.FontPickerTarget != "" {
		// Draw background page non-interactively (pass off-screen mouse) then modal on top
		offMouse := rl.NewVector2(-10000, -10000)
		rl.BeginScissorMode(int32(contentRect.X), int32(contentRect.Y), int32(contentRect.Width), int32(contentRect.Height))
		startY := contentRect.Y + 20 - modal.TabScroll[modal.ActiveTab]
		switch modal.ActiveTab {
		case 0, 1, 2:
			modal.drawGeneralPage(titleFont, bodyFont, labelFont, monoFont, baseX, innerW, startY, cfg, opacity, availableFonts, listFontStyles, offMouse, &action)
		case 3:
			modal.drawShadersTab(titleFont, bodyFont, labelFont, monoFont, baseX, innerW, startY, cfg, shaderSummary, availableShaders, offMouse, &action)
		case 4:
			modal.drawColorsTab(titleFont, bodyFont, labelFont, monoFont, baseX, innerW, startY, cfg.Theme, offMouse, &action)
		case 5:
			modal.drawKeybindsEnvTab(titleFont, bodyFont, labelFont, monoFont, baseX, innerW, startY, cfg, offMouse, &action)
		}
		rl.EndScissorMode()
		modal.drawFontPickerModal(titleFont, bodyFont, labelFont, monoFont, bounds, cfg, availableFonts, listFontStyles, mouse, &action)
		return action
	}

	if modal.ColorPickerField != "" {
		offMouse := rl.NewVector2(-10000, -10000)
		rl.BeginScissorMode(int32(contentRect.X), int32(contentRect.Y), int32(contentRect.Width), int32(contentRect.Height))
		startY := contentRect.Y + 20 - modal.TabScroll[modal.ActiveTab]
		if modal.ActiveTab == 4 {
			modal.drawColorsTab(titleFont, bodyFont, labelFont, monoFont, baseX, innerW, startY, cfg.Theme, offMouse, &action)
		}
		rl.EndScissorMode()
		modal.drawColorPickerModal(titleFont, labelFont, monoFont, bounds, mouse, &action)
		return action
	}

	if rl.CheckCollisionPointRec(mouse, contentRect) {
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

	var contentH float32

	rl.BeginScissorMode(int32(contentRect.X), int32(contentRect.Y), int32(contentRect.Width), int32(contentRect.Height))
	startY := contentRect.Y + 20 - modal.TabScroll[modal.ActiveTab]
	switch modal.ActiveTab {
	case 0, 1, 2:
		contentH = modal.drawGeneralPage(titleFont, bodyFont, labelFont, monoFont, baseX, innerW, startY, cfg, opacity, availableFonts, listFontStyles, mouse, &action)
	case 3:
		contentH = modal.drawShadersTab(titleFont, bodyFont, labelFont, monoFont, baseX, innerW, startY, cfg, shaderSummary, availableShaders, mouse, &action)
	case 4:
		contentH = modal.drawColorsTab(titleFont, bodyFont, labelFont, monoFont, baseX, innerW, startY, cfg.Theme, mouse, &action)
	case 5:
		contentH = modal.drawKeybindsEnvTab(titleFont, bodyFont, labelFont, monoFont, baseX, innerW, startY, cfg, mouse, &action)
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

	if maxScroll > 0 {
		track := rl.NewRectangle(contentRect.X+contentRect.Width-8, contentRect.Y+6, 4, contentRect.Height-12)
		drawScrollbar(track, modal.TabScroll[modal.ActiveTab], maxScroll, contentRect.Height, contentH+40)
	}

	if action.ConfigChanged || action.OpacityDelta != 0 || action.ThemeStep != 0 ||
		action.FontSizeDelta != 0 || action.SetFontFamily != nil || action.SetFontWeight != nil ||
		action.ApplyColors != nil || action.ResetKeybinds || action.ResetAllDefaults ||
		action.SetShell != nil || action.SetKeybindKey != "" {
		modal.HasUnsavedChanges = true
	}

	return action
}

func captureKeyCombo() string {
	keyNames := []struct {
		key  int32
		name string
	}{
		{rl.KeyA, "A"}, {rl.KeyB, "B"}, {rl.KeyC, "C"}, {rl.KeyD, "D"}, {rl.KeyE, "E"},
		{rl.KeyF, "F"}, {rl.KeyG, "G"}, {rl.KeyH, "H"}, {rl.KeyI, "I"}, {rl.KeyJ, "J"},
		{rl.KeyK, "K"}, {rl.KeyL, "L"}, {rl.KeyM, "M"}, {rl.KeyN, "N"}, {rl.KeyO, "O"},
		{rl.KeyP, "P"}, {rl.KeyQ, "Q"}, {rl.KeyR, "R"}, {rl.KeyS, "S"}, {rl.KeyT, "T"},
		{rl.KeyU, "U"}, {rl.KeyV, "V"}, {rl.KeyW, "W"}, {rl.KeyX, "X"}, {rl.KeyY, "Y"},
		{rl.KeyZ, "Z"},
		{rl.KeyZero, "0"}, {rl.KeyOne, "1"}, {rl.KeyTwo, "2"}, {rl.KeyThree, "3"}, {rl.KeyFour, "4"},
		{rl.KeyFive, "5"}, {rl.KeySix, "6"}, {rl.KeySeven, "7"}, {rl.KeyEight, "8"}, {rl.KeyNine, "9"},
		{rl.KeyF1, "F1"}, {rl.KeyF2, "F2"}, {rl.KeyF3, "F3"}, {rl.KeyF4, "F4"},
		{rl.KeyF5, "F5"}, {rl.KeyF6, "F6"}, {rl.KeyF7, "F7"}, {rl.KeyF8, "F8"},
		{rl.KeyF9, "F9"}, {rl.KeyF10, "F10"}, {rl.KeyF11, "F11"}, {rl.KeyF12, "F12"},
		{rl.KeyUp, "Up"}, {rl.KeyDown, "Down"}, {rl.KeyLeft, "Left"}, {rl.KeyRight, "Right"},
		{rl.KeyComma, ","}, {rl.KeyPeriod, "."}, {rl.KeyMinus, "-"}, {rl.KeyEqual, "="},
		{rl.KeyEnter, "Enter"}, {rl.KeyTab, "Tab"}, {rl.KeySpace, "Space"},
		{rl.KeyPageUp, "PageUp"}, {rl.KeyPageDown, "PageDown"},
	}
	ctrl := rl.IsKeyDown(rl.KeyLeftControl) || rl.IsKeyDown(rl.KeyRightControl)
	shift := rl.IsKeyDown(rl.KeyLeftShift) || rl.IsKeyDown(rl.KeyRightShift)
	alt := rl.IsKeyDown(rl.KeyLeftAlt) || rl.IsKeyDown(rl.KeyRightAlt)
	for _, kn := range keyNames {
		if rl.IsKeyPressed(kn.key) {
			var parts []string
			if ctrl {
				parts = append(parts, "Ctrl")
			}
			if shift {
				parts = append(parts, "Shift")
			}
			if alt {
				parts = append(parts, "Alt")
			}
			parts = append(parts, kn.name)
			return strings.Join(parts, "+")
		}
	}
	return ""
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
