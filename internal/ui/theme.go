package ui

import (
	"fmt"
	"gemtty/internal/config"
	"gemtty/internal/terminal"
	"sort"
	"strconv"
	"strings"

	rl "gemtty/internal/gfx"
)

var Theme = struct {
	Base         rl.Color
	Mantle       rl.Color
	Surface0     rl.Color
	Surface1     rl.Color
	Surface2     rl.Color
	BorderSubtle   rl.Color
	BorderFocus    rl.Color
	WindowBorder   rl.Color
	TerminalBorder rl.Color
	ButtonBorder   rl.Color
	PaneGap        rl.Color
	Accent         rl.Color
	AccentSoft   rl.Color
	TextPrimary  rl.Color
	TextMuted    rl.Color
	Success      rl.Color
	Danger       rl.Color
	Warning      rl.Color

	// GhostShell Design System semantic tokens
	ChromeFrame             rl.Color
	OnChromeFrame           rl.Color
	OnChromeMuted           rl.Color
	ChromeHover             rl.Color
	ChromeActive            rl.Color
	OnChromeActive          rl.Color
	QuickBar                rl.Color
	OnQuickBar              rl.Color
	Surface                 rl.Color
	SurfaceContainerLowest  rl.Color
	SurfaceContainerLow     rl.Color
	SurfaceContainer        rl.Color
	SurfaceContainerHigh    rl.Color
	SurfaceContainerHighest rl.Color
	Outline                 rl.Color
	OutlineVariant          rl.Color
	Primary                 rl.Color
	OnPrimary               rl.Color
	PrimaryContainer        rl.Color
	OnPrimaryContainer      rl.Color
	Secondary               rl.Color
	Error                   rl.Color
	ErrorContainer          rl.Color
	FolderBlue              rl.Color
	FolderPurple            rl.Color
	FolderGreen             rl.Color
	PromptBlue              rl.Color
	Scrim                   rl.Color
}{
	Base:         rl.NewColor(0x0E, 0x0E, 0x10, 255),
	Mantle:       rl.NewColor(0x16, 0x17, 0x1C, 255),
	Surface0:     rl.NewColor(0x1C, 0x1C, 0x22, 255),
	Surface1:     rl.NewColor(0x26, 0x26, 0x2E, 255),
	Surface2:     rl.NewColor(0x2F, 0x2F, 0x39, 255),
	BorderSubtle: rl.NewColor(0x2A, 0x2A, 0x32, 255),
	BorderFocus:  rl.NewColor(0x34, 0xD3, 0x99, 220),
	Accent:       rl.NewColor(0x34, 0xD3, 0x99, 255),
	AccentSoft:   rl.NewColor(0x34, 0xD3, 0x99, 42),
	TextPrimary:  rl.NewColor(0xEC, 0xEC, 0xEF, 255),
	TextMuted:    rl.NewColor(0x9E, 0x9E, 0xA8, 255),
	Success:      rl.NewColor(0x34, 0xD3, 0x99, 255),
	Danger:       rl.NewColor(0xFF, 0xB4, 0xAB, 255),
	Warning:      rl.NewColor(0xFB, 0xBF, 0x24, 255),

	ChromeFrame:             rl.NewColor(0x16, 0x17, 0x1C, 255),
	OnChromeFrame:           rl.NewColor(0xEC, 0xEC, 0xEF, 255),
	OnChromeMuted:           rl.NewColor(0x9E, 0x9E, 0xA8, 255),
	ChromeHover:             rl.NewColor(0x22, 0x24, 0x2C, 255),
	ChromeActive:            rl.NewColor(0x2A, 0x2E, 0x39, 255),
	OnChromeActive:          rl.NewColor(0xFF, 0xFF, 0xFF, 255),
	QuickBar:                rl.NewColor(0x1F, 0x22, 0x2A, 255),
	OnQuickBar:              rl.NewColor(0xEC, 0xEC, 0xEF, 255),
	Surface:                 rl.NewColor(0x0E, 0x0E, 0x10, 255),
	SurfaceContainerLowest:  rl.NewColor(0x09, 0x09, 0x0B, 255),
	SurfaceContainerLow:     rl.NewColor(0x16, 0x16, 0x1A, 255),
	SurfaceContainer:        rl.NewColor(0x1C, 0x1C, 0x22, 255),
	SurfaceContainerHigh:    rl.NewColor(0x26, 0x26, 0x2E, 255),
	SurfaceContainerHighest: rl.NewColor(0x2F, 0x2F, 0x39, 255),
	Outline:                 rl.NewColor(0x6B, 0x75, 0x70, 255),
	OutlineVariant:          rl.NewColor(0x2A, 0x2A, 0x32, 255),
	Primary:                 rl.NewColor(0x34, 0xD3, 0x99, 255),
	OnPrimary:               rl.NewColor(0x00, 0x38, 0x25, 255),
	PrimaryContainer:        rl.NewColor(0x00, 0x51, 0x37, 255),
	OnPrimaryContainer:      rl.NewColor(0xBE, 0xFF, 0xDC, 255),
	Secondary:               rl.NewColor(0x9D, 0xD2, 0xB6, 255),
	Error:                   rl.NewColor(0xFF, 0xB4, 0xAB, 255),
	ErrorContainer:          rl.NewColor(0x93, 0x00, 0x0A, 255),
	FolderBlue:              rl.NewColor(0x60, 0xA5, 0xFA, 255),
	FolderPurple:            rl.NewColor(0xA7, 0x8B, 0xFA, 255),
	FolderGreen:             rl.NewColor(0x34, 0xD3, 0x99, 255),
	PromptBlue:              rl.NewColor(0x60, 0xA5, 0xFA, 255),
	Scrim:                   rl.NewColor(11, 12, 14, 184),
}

// roundnessForRadius converts a target pixel corner radius into DrawRectangleRounded's roundness ratio.
func roundnessForRadius(rect rl.Rectangle, radiusPx float32) float32 {
	minDim := rect.Width
	if rect.Height < minDim {
		minDim = rect.Height
	}
	if minDim <= 0 {
		return 0
	}
	r := (radiusPx * 2) / minDim
	if r > 1 {
		return 1
	}
	return r
}

func DrawShadow(rect rl.Rectangle, roundness float32) {
	// GhostShell uses tonal layering + 1px outline-variant borders instead of heavy drop shadows.
	r := rl.NewRectangle(rect.X, rect.Y+1, rect.Width, rect.Height)
	rl.DrawRectangleRounded(r, roundness, 8, rl.NewColor(0, 0, 0, 48))
}

var uiOpacity float32 = 1.0

// SetUIOpacity sets the alpha multiplier applied to translucent UI surfaces.
func SetUIOpacity(opacity float32) {
	if opacity < 0 {
		opacity = 0
	} else if opacity > 1 {
		opacity = 1
	}
	uiOpacity = opacity
}

// WithUIOpacity returns c with its alpha scaled by the current UI opacity.
func WithUIOpacity(c rl.Color) rl.Color {
	c.A = uint8(float32(c.A)*uiOpacity + 0.5)
	return c
}

func DrawCard(rect rl.Rectangle, roundness float32) {
	rl.DrawRectangleRounded(rect, roundness, 10, WithUIOpacity(Theme.SurfaceContainer))
	rl.DrawRectangleRoundedLinesEx(rect, roundness, 10, 1, Theme.OutlineVariant)
}

func DrawButton(font rl.Font, rect rl.Rectangle, label string, primary, hovered bool) bool {
	bg := WithUIOpacity(Theme.SurfaceContainerHigh)
	fg := Theme.TextPrimary
	border := Theme.ButtonBorder
	if primary {
		bg = Theme.Primary
		fg = Theme.OnPrimary
		border = Theme.Primary
		if hovered {
			bg = Theme.PrimaryContainer
			fg = Theme.OnPrimaryContainer
			border = Theme.Primary
		}
	} else if hovered {
		bg = WithUIOpacity(Theme.SurfaceContainerHighest)
	}

	r := roundnessForRadius(rect, 6)
	rl.DrawRectangleRounded(rect, r, 8, bg)
	rl.DrawRectangleRoundedLinesEx(rect, r, 8, 1, border)

	const fontSize = float32(13)
	sz := rl.MeasureTextEx(font, label, fontSize, 0)
	tx := rect.X + (rect.Width-sz.X)/2
	ty := rect.Y + (rect.Height-sz.Y)/2
	rl.DrawTextEx(font, label, rl.NewVector2(tx, ty), fontSize, 0, fg)

	return hovered && rl.IsMouseButtonPressed(rl.MouseLeftButton)
}

func DrawInputBox(font rl.Font, rect rl.Rectangle, text, placeholder string, focused, masked bool) {
	bg := WithUIOpacity(Theme.Surface)
	border := Theme.ButtonBorder
	thick := float32(1)
	if focused {
		border = Theme.Primary
		thick = 1.5
	}

	r := roundnessForRadius(rect, 6)
	rl.DrawRectangleRounded(rect, r, 8, bg)
	rl.DrawRectangleRoundedLinesEx(rect, r, 8, thick, border)

	display := text
	if masked {
		display = strings.Repeat("*", len([]rune(text)))
	}

	const fontSize = float32(13)
	tx := rect.X + 12
	ty := rect.Y + (rect.Height-fontSize)/2

	if display == "" && placeholder != "" {
		rl.DrawTextEx(font, placeholder, rl.NewVector2(tx, ty), fontSize, 0, Theme.TextMuted)
	} else if display != "" {
		rl.DrawTextEx(font, display, rl.NewVector2(tx, ty), fontSize, 0, Theme.TextPrimary)
	}

	if focused && int(rl.GetTime()*1000/500)%2 == 0 {
		cx := tx
		if display != "" {
			sz := rl.MeasureTextEx(font, display, fontSize, 0)
			cx += sz.X + 1
		}
		rl.DrawRectangle(int32(cx), int32(ty-1), 2, int32(fontSize)+2, Theme.Primary)
	}
}

func DrawKeycap(font rl.Font, x, y float32, key, desc string) float32 {
	const fontSize = float32(12)
	kSz := rl.MeasureTextEx(font, key, fontSize, 0)
	capW := kSz.X + 12
	capH := float32(20)
	capRect := rl.NewRectangle(x, y, capW, capH)

	r := roundnessForRadius(capRect, 4)
	rl.DrawRectangleRounded(capRect, r, 6, WithUIOpacity(Theme.SurfaceContainerHigh))
	rl.DrawRectangleRoundedLinesEx(capRect, r, 6, 1, Theme.OutlineVariant)
	rl.DrawTextEx(font, key, rl.NewVector2(x+6, y+(capH-fontSize)/2), fontSize, 0, Theme.TextPrimary)

	dX := x + capW + 6
	rl.DrawTextEx(font, desc, rl.NewVector2(dX, y+(capH-fontSize)/2), fontSize, 0.2, Theme.TextMuted)
	dSz := rl.MeasureTextEx(font, desc, fontSize, 0.2)
	return dX + dSz.X + 14
}

type ThemePreset struct {
	Name   string
	Base   rl.Color
	Mantle rl.Color
	Surf0  rl.Color
	Surf1  rl.Color
	Surf2  rl.Color
	Accent rl.Color
	Text   rl.Color
	Muted  rl.Color
}

var themePresets = []ThemePreset{
	{
		Name:   "canario",
		Base:   rl.NewColor(15, 13, 14, 255),
		Mantle: rl.NewColor(12, 10, 11, 255),
		Surf0:  rl.NewColor(22, 20, 21, 255),
		Surf1:  rl.NewColor(33, 30, 32, 255),
		Surf2:  rl.NewColor(48, 43, 46, 255),
		Accent: rl.NewColor(245, 197, 66, 255),
		Text:   rl.NewColor(242, 239, 234, 255),
		Muted:  rl.NewColor(158, 150, 144, 255),
	},
	{
		Name:   "catppuccin",
		Base:   rl.NewColor(24, 24, 37, 255),
		Mantle: rl.NewColor(17, 17, 27, 255),
		Surf0:  rl.NewColor(30, 30, 46, 255),
		Surf1:  rl.NewColor(49, 50, 68, 255),
		Surf2:  rl.NewColor(69, 71, 90, 255),
		Accent: rl.NewColor(137, 180, 250, 255),
		Text:   rl.NewColor(205, 214, 244, 255),
		Muted:  rl.NewColor(147, 153, 178, 255),
	},
	{
		Name:   "tokyo-night",
		Base:   rl.NewColor(26, 27, 38, 255),
		Mantle: rl.NewColor(22, 22, 30, 255),
		Surf0:  rl.NewColor(36, 40, 59, 255),
		Surf1:  rl.NewColor(41, 46, 66, 255),
		Surf2:  rl.NewColor(59, 66, 97, 255),
		Accent: rl.NewColor(122, 162, 247, 255),
		Text:   rl.NewColor(192, 202, 245, 255),
		Muted:  rl.NewColor(115, 122, 162, 255),
	},
	{
		Name:   "gruvbox",
		Base:   rl.NewColor(40, 40, 40, 255),
		Mantle: rl.NewColor(29, 32, 33, 255),
		Surf0:  rl.NewColor(50, 48, 47, 255),
		Surf1:  rl.NewColor(60, 56, 54, 255),
		Surf2:  rl.NewColor(80, 73, 69, 255),
		Accent: rl.NewColor(250, 189, 47, 255),
		Text:   rl.NewColor(235, 219, 178, 255),
		Muted:  rl.NewColor(168, 153, 132, 255),
	},
	{
		Name:   "dracula",
		Base:   rl.NewColor(40, 42, 54, 255),
		Mantle: rl.NewColor(33, 34, 44, 255),
		Surf0:  rl.NewColor(52, 55, 70, 255),
		Surf1:  rl.NewColor(68, 71, 90, 255),
		Surf2:  rl.NewColor(98, 114, 164, 255),
		Accent: rl.NewColor(189, 147, 249, 255),
		Text:   rl.NewColor(248, 248, 242, 255),
		Muted:  rl.NewColor(139, 146, 178, 255),
	},
}

var customThemes = map[string]config.ColorOverrides{}

func RegisterCustomThemes(custom map[string]config.ColorOverrides) {
	customThemes = make(map[string]config.ColorOverrides, len(custom))
	for k, v := range custom {
		customThemes[k] = v
	}
}

func FormatHexColor(c rl.Color) string {
	return fmt.Sprintf("#%02X%02X%02X", c.R, c.G, c.B)
}

func CurrentColorOverrides() config.ColorOverrides {
	pal := terminal.GetANSIPalette()
	ansi := make([]string, len(pal))
	for i, c := range pal {
		ansi[i] = FormatHexColor(c)
	}
	return config.ColorOverrides{
		Background:  FormatHexColor(terminal.DefaultBGColor),
		Foreground:  FormatHexColor(terminal.DefaultFGColor),
		UIText:      FormatHexColor(Theme.OnChromeFrame),
		Sidebar:        FormatHexColor(Theme.Mantle),
		Accent:         FormatHexColor(Theme.Accent),
		Cursor:         FormatHexColor(terminal.CursorColor),
		WindowBorder:   FormatHexColor(Theme.WindowBorder),
		TerminalBorder: FormatHexColor(Theme.TerminalBorder),
		ButtonBorder:   FormatHexColor(Theme.ButtonBorder),
		BorderFocus:    FormatHexColor(Theme.BorderFocus),
		Border:         FormatHexColor(Theme.BorderSubtle),
		Gap:            FormatHexColor(Theme.PaneGap),
		ANSI:           ansi,
	}
}

func AvailableThemes() []string {
	names := make([]string, 0, len(themePresets)+len(customThemes))
	for _, p := range themePresets {
		names = append(names, p.Name)
	}
	if len(customThemes) > 0 {
		customNames := make([]string, 0, len(customThemes))
		for k := range customThemes {
			customNames = append(customNames, k)
		}
		sort.Strings(customNames)
		names = append(names, customNames...)
	}
	return names
}

func ParseHexColor(hex string) (rl.Color, bool) {
	s := strings.TrimPrefix(strings.TrimSpace(hex), "#")
	if len(s) != 6 && len(s) != 8 {
		return rl.Color{}, false
	}
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return rl.Color{}, false
	}
	if len(s) == 6 {
		return rl.NewColor(uint8((v>>16)&0xFF), uint8((v>>8)&0xFF), uint8(v&0xFF), 255), true
	}
	return rl.NewColor(uint8((v>>24)&0xFF), uint8((v>>16)&0xFF), uint8((v>>8)&0xFF), uint8(v&0xFF)), true
}

func ApplyTheme(name string, overrides *config.ColorOverrides) {
	p := themePresets[0]
	target := strings.ToLower(strings.TrimSpace(name))
	var customBase *config.ColorOverrides
	for _, candidate := range themePresets {
		if candidate.Name == target {
			p = candidate
			break
		}
	}
	if ct, ok := customThemes[target]; ok {
		ctCopy := ct
		customBase = &ctCopy
	}

	Theme.Base = p.Base
	Theme.Mantle = p.Mantle
	Theme.Surface0 = p.Surf0
	Theme.Surface1 = p.Surf1
	Theme.Surface2 = p.Surf2
	Theme.Accent = p.Accent
	Theme.AccentSoft = rl.NewColor(p.Accent.R, p.Accent.G, p.Accent.B, 42)
	Theme.BorderFocus = rl.NewColor(p.Accent.R, p.Accent.G, p.Accent.B, 220)
	Theme.WindowBorder = Theme.OutlineVariant
	Theme.TerminalBorder = Theme.OutlineVariant
	Theme.ButtonBorder = Theme.OutlineVariant
	Theme.PaneGap = p.Mantle
	Theme.TextPrimary = p.Text
	Theme.TextMuted = p.Muted

	Theme.Surface = p.Base
	Theme.ChromeFrame = p.Mantle
	Theme.SurfaceContainerLow = p.Mantle
	Theme.SurfaceContainer = p.Surf0
	Theme.QuickBar = p.Surf0
	Theme.ChromeHover = p.Surf1
	Theme.SurfaceContainerHigh = p.Surf1
	Theme.ChromeActive = p.Surf2
	Theme.SurfaceContainerHighest = p.Surf2
	Theme.Primary = p.Accent
	Theme.OnPrimary = rl.NewColor(0x0E, 0x0E, 0x10, 255)
	Theme.PrimaryContainer = rl.NewColor(p.Accent.R, p.Accent.G, p.Accent.B, 55)
	Theme.OnPrimaryContainer = p.Text
	Theme.OnChromeFrame = p.Text
	Theme.OnQuickBar = p.Text
	Theme.OnChromeMuted = p.Muted
	Theme.OnChromeActive = rl.NewColor(255, 255, 255, 255)

	terminal.DefaultBGColor = p.Base
	terminal.DefaultFGColor = p.Text
	terminal.CursorColor = rl.NewColor(p.Accent.R, p.Accent.G, p.Accent.B, 185)
	terminal.SelectionColor = rl.NewColor(p.Accent.R, p.Accent.G, p.Accent.B, 65)
	terminal.ResetANSIPalette()

	applyOverrides := func(ov *config.ColorOverrides) {
		if ov == nil {
			return
		}
		if c, ok := ParseHexColor(ov.Background); ok {
			Theme.Base = c
			Theme.Surface = c
			terminal.DefaultBGColor = c
		}
		if c, ok := ParseHexColor(ov.Foreground); ok {
			terminal.DefaultFGColor = c
		}
		if c, ok := ParseHexColor(ov.UIText); ok {
			Theme.TextPrimary = c
			Theme.OnChromeFrame = c
			Theme.OnQuickBar = c
			Theme.OnPrimaryContainer = c
		}
		if c, ok := ParseHexColor(ov.Sidebar); ok {
			Theme.Mantle = c
			Theme.ChromeFrame = c
			Theme.SurfaceContainerLow = c
		}
		if c, ok := ParseHexColor(ov.Accent); ok {
			Theme.Accent = c
			Theme.Primary = c
			Theme.AccentSoft = rl.NewColor(c.R, c.G, c.B, 42)
			Theme.PrimaryContainer = rl.NewColor(c.R, c.G, c.B, 55)
			Theme.BorderFocus = rl.NewColor(c.R, c.G, c.B, 220)
			terminal.SelectionColor = rl.NewColor(c.R, c.G, c.B, 65)
		}
		if c, ok := ParseHexColor(ov.Cursor); ok {
			terminal.CursorColor = c
		}
		if c, ok := ParseHexColor(ov.WindowBorder); ok {
			Theme.WindowBorder = rl.NewColor(c.R, c.G, c.B, 180)
		}
		if c, ok := ParseHexColor(ov.TerminalBorder); ok {
			Theme.TerminalBorder = rl.NewColor(c.R, c.G, c.B, 180)
		}
		if c, ok := ParseHexColor(ov.ButtonBorder); ok {
			Theme.ButtonBorder = rl.NewColor(c.R, c.G, c.B, 180)
		}
		if c, ok := ParseHexColor(ov.BorderFocus); ok {
			Theme.BorderFocus = rl.NewColor(c.R, c.G, c.B, 220)
		}
		if c, ok := ParseHexColor(ov.Border); ok {
			Theme.BorderSubtle = c
			Theme.OutlineVariant = rl.NewColor(c.R, c.G, c.B, 160)
		}
		if c, ok := ParseHexColor(ov.Gap); ok {
			Theme.PaneGap = c
		}
		for i, hex := range ov.ANSI {
			if c, ok := ParseHexColor(hex); ok {
				terminal.SetANSIColor(i, c)
			}
		}
	}
	applyOverrides(customBase)
	applyOverrides(overrides)
}
