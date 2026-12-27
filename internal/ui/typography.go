package ui

import rl "gemtty/internal/gfx"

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

// GhostShell typographic scale tokens (in logical pixels).
const (
	TypeDisplayLg   float32 = 36
	TypeHeadlineLg  float32 = 22
	TypeHeadlineMd  float32 = 18
	TypeTitleMd     float32 = 15
	TypeBodyMd      float32 = 13
	TypeBodySm      float32 = 12
	TypeLabelLg     float32 = 13
	TypeLabelSm     float32 = 12
	TypeMonoMd      float32 = 13
	TypeMonoSm      float32 = 12

	TrackHeadlineLg float32 = -0.2
	TrackHeadlineMd float32 = -0.1
	TrackLabelSm    float32 = 0.2
)

// Typography holds the active UI font roles; falls back gracefully when unset.
var Typography UITypography

func loadRoleFont(family string, size int32, weight uint32, fallback rl.Font) (rl.Font, bool) {
	f := rl.LoadFontFamilyEx(family, size, weight, false)
	if f.Texture.ID == 0 {
		return fallback, false
	}
	return f, true
}

// InitTypography loads the GhostShell UI font roles with fallback to uiFallback.
func InitTypography(uiFallback rl.Font) {
	Typography.Unload()

	var loaded []rl.Font
	load := func(family string, size int32, weight uint32) rl.Font {
		f, ok := loadRoleFont(family, size, weight, uiFallback)
		if ok {
			loaded = append(loaded, f)
		}
		return f
	}

	Typography = UITypography{
		Heading:     load("Space Grotesk", 18, 600),
		Title:       load("Geist", 15, 600),
		Body:        load("Geist", 13, 400),
		Label:       load("Geist", 13, 500),
		Mono:        load("Geist Mono", 13, 400),
		MonoMedium:  load("Geist Mono", 12, 500),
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
