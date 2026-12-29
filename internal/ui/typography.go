package ui

import (
	"strings"

	rl "gemtty/internal/gfx"
	uifonts "gemtty/internal/ui/fonts"
)

// UITypography holds the three-role GhostShell technical font pairing:
// Space Grotesk (headings), Geist (UI chrome), and Geist Mono (mono/shortcuts/hosts).
type UITypography struct {
	Heading     rl.Font // Space Grotesk 600
	Title       rl.Font // Geist 600
	Body        rl.Font // Geist 400
	Label       rl.Font // Geist 500
	Mono        rl.Font // Geist Mono 400
	MonoMedium  rl.Font // Geist Mono 500
	loadedFonts []rl.Font
}

// GhostShell typographic scale tokens (in logical pixels, scaled by UIScale).
var (
	UIScale float32 = 1.0

	TypeDisplayLg  float32 = 36
	TypeHeadlineLg float32 = 22
	TypeHeadlineMd float32 = 18
	TypeTitleMd    float32 = 15
	TypeBodyMd     float32 = 13
	TypeBodySm     float32 = 12
	TypeLabelLg    float32 = 13
	TypeLabelSm    float32 = 12
	TypeMonoMd     float32 = 13
	TypeMonoSm     float32 = 12
)

const (
	TrackHeadlineLg float32 = -0.2
	TrackHeadlineMd float32 = -0.1
	TrackLabelSm    float32 = 0.2
)

// SetUIFontSizes updates UIScale and all Type* font size tokens independently for UI and UI Mono.
func SetUIFontSizes(uiSize, monoSize int) {
	if uiSize <= 0 {
		uiSize = 13
	} else if uiSize < 10 {
		uiSize = 10
	} else if uiSize > 18 {
		uiSize = 18
	}
	if monoSize <= 0 {
		monoSize = 12
	} else if monoSize < 10 {
		monoSize = 10
	} else if monoSize > 18 {
		monoSize = 18
	}
	UIScale = float32(uiSize) / 13.0
	TypeDisplayLg = float32(int(36*UIScale + 0.5))
	TypeHeadlineLg = float32(int(22*UIScale + 0.5))
	TypeHeadlineMd = float32(int(18*UIScale + 0.5))
	TypeTitleMd = float32(int(15*UIScale + 0.5))
	TypeBodyMd = float32(int(13*UIScale + 0.5))
	TypeBodySm = float32(int(12*UIScale + 0.5))
	TypeLabelLg = float32(int(13*UIScale + 0.5))
	TypeLabelSm = float32(int(12*UIScale + 0.5))
	TypeMonoMd = float32(monoSize + 1)
	TypeMonoSm = float32(monoSize)
}

// Typography holds the active UI font roles; falls back gracefully when unset.
var Typography UITypography

func loadEmbeddedFont(data []byte, size int32, fallback rl.Font) (rl.Font, bool) {
	f := rl.LoadFontFromMemory(".ttf", data, size, nil)
	if f.Texture.ID == 0 {
		return fallback, false
	}
	return f, true
}

func loadRoleFont(family string, embeddedData []byte, size int32, weight uint32, fallback rl.Font) (rl.Font, bool) {
	if strings.TrimSpace(family) != "" {
		f := rl.LoadFontFamilyEx(family, size, weight, false)
		if f.Texture.ID != 0 {
			return f, true
		}
	}
	return loadEmbeddedFont(embeddedData, size, fallback)
}

// InitTypography loads the GhostShell UI font roles from embedded TTFs (or
// custom system families when configured), scaled to uiFontSize / uiMonoFontSize,
// with fallback to uiFallback.
func InitTypography(uiFallback rl.Font, uiFontFamily, uiMonoFamily string, uiFontSize, uiMonoFontSize int) {
	Typography.Unload()
	SetUIFontSizes(uiFontSize, uiMonoFontSize)

	var loaded []rl.Font
	load := func(family string, embeddedData []byte, size float32, weight uint32) rl.Font {
		f, ok := loadRoleFont(family, embeddedData, int32(size), weight, uiFallback)
		if ok {
			loaded = append(loaded, f)
		}
		return f
	}

	Typography = UITypography{
		Heading:     load(uiFontFamily, uifonts.SpaceGroteskSemiBold, TypeHeadlineMd, 600),
		Title:       load(uiFontFamily, uifonts.GeistSemiBold, TypeTitleMd, 600),
		Body:        load(uiFontFamily, uifonts.GeistRegular, TypeBodyMd, 400),
		Label:       load(uiFontFamily, uifonts.GeistMedium, TypeLabelLg, 500),
		Mono:        load(uiMonoFamily, uifonts.GeistMonoRegular, TypeMonoMd, 400),
		MonoMedium:  load(uiMonoFamily, uifonts.GeistMonoMedium, TypeMonoSm, 500),
		loadedFonts: loaded,
	}
}

// Unload releases any font handles allocated by InitTypography.
func (t *UITypography) Unload() {
	for _, f := range t.loadedFonts {
		rl.UnloadFont(f)
	}
	t.loadedFonts = nil
}

// FontOr returns the preferred role font if initialized, otherwise fallback.
func FontOr(role, fallback rl.Font) rl.Font {
	if role.Texture.ID != 0 {
		return role
	}
	return fallback
}
