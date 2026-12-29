package gfx

import (
	"bytes"
	"github.com/Geraldoaf/flange/bindings/go"
	"image"
	"image/draw"
	"image/png"
	"math"
	"path/filepath"
	"strings"
)

// Fonts & text
func familyFromPath(fileName string) string {
	base := strings.ToLower(filepath.Base(fileName))
	switch {
	case strings.Contains(base, "jetbrains"):
		return "JetBrains Mono"
	case strings.Contains(base, "fira"):
		return "Fira Code"
	case strings.Contains(base, "caskaydia") || strings.Contains(base, "cascadia"):
		return "CaskaydiaCove Nerd Font"
	case strings.Contains(base, "meslo"):
		return "MesloLGS NF"
	case strings.Contains(base, "iosevka"):
		return "Iosevka"
	case strings.Contains(base, "sourcecode"):
		return "Source Code Pro"
	case strings.Contains(base, "hack"):
		return "Hack"
	case strings.Contains(base, "dejavu"):
		return "DejaVu Sans Mono"
	case strings.Contains(base, "liberation"):
		return "Liberation Mono"
	case strings.Contains(base, "ubuntumono") || strings.Contains(base, "ubuntu-mono"):
		return "Ubuntu Mono"
	case strings.Contains(base, "robotomono") || strings.Contains(base, "roboto-mono"):
		return "Roboto Mono"
	case strings.Contains(base, "notosansmono"):
		return "Noto Sans Mono"
	case strings.Contains(base, "noto") && strings.Contains(base, "emoji"):
		return "Noto Color Emoji"
	default:
		return "monospace"
	}
}

func resolveFontHandle(font Font, fontSize float32) (flange.Handle, bool) {
	if g.ctx == nil {
		return flange.Handle{}, false
	}
	fe, ok := g.fonts[font.Texture.ID]
	if !ok {
		return g.ctx.FontPrimary(), true
	}
	targetSize := uint32(fe.size)
	if fontSize > 0 {
		targetSize = uint32(fontSize + 0.5)
	}
	if targetSize == 0 || targetSize == uint32(fe.size) {
		return fe.handle, true
	}
	key := fontSizeKey{fontID: font.Texture.ID, size: targetSize, weight: fe.weight, italic: fe.italic}
	if cached, found := g.fontSizeCache[key]; found {
		return cached, true
	}
	scale := currentDisplayScale()
	style := flange.FontStyle{Weight: fe.weight, Italic: fe.italic}
	var (
		h   flange.Handle
		err error
	)
	switch {
	case fe.filePath != "":
		if fe.weight != 0 || fe.italic {
			h, err = g.ctx.FontLoadFileEx(fe.filePath, targetSize, scale, style)
		} else {
			h, err = g.ctx.FontLoadFile(fe.filePath, targetSize, scale)
		}
	case len(fe.memData) > 0:
		if fe.weight != 0 || fe.italic {
			h, err = g.ctx.FontLoadMemoryEx(fe.memData, targetSize, scale, style)
		} else {
			h, err = g.ctx.FontLoadMemory(fe.memData, targetSize, scale)
		}
	default:
		if fe.weight != 0 || fe.italic {
			h, err = g.ctx.FontLoadFamilyEx(fe.family, targetSize, scale, style)
		} else {
			h, err = g.ctx.FontLoadFamily(fe.family, targetSize, scale)
		}
	}
	if err != nil {
		return fe.handle, true
	}
	if g.fontSizeCache == nil {
		g.fontSizeCache = make(map[fontSizeKey]flange.Handle)
	}
	g.fontSizeCache[key] = h
	return h, true
}

func registerFont(h flange.Handle, baseSize int32, family, filePath string, memData []byte, loaded bool) Font {
	return registerFontEx(h, baseSize, 0, false, family, filePath, memData, loaded)
}

func registerFontEx(h flange.Handle, baseSize int32, weight uint32, italic bool, family, filePath string, memData []byte, loaded bool) Font {
	id := g.nextFontID
	g.nextFontID++
	g.fonts[id] = fontEntry{
		handle:   h,
		size:     baseSize,
		weight:   weight,
		italic:   italic,
		family:   family,
		filePath: filePath,
		memData:  memData,
		isLoaded: loaded,
	}
	return Font{
		BaseSize: baseSize,
		Texture:  Texture2D{ID: id},
	}
}

// LoadFontFamilyEx loads a system font family with explicit CSS weight (100..900) and italic style.
func LoadFontFamilyEx(family string, fontSize int32, weight uint32, italic bool) Font {
	if g.ctx == nil {
		return Font{BaseSize: fontSize}
	}
	scale := currentDisplayScale()
	style := flange.FontStyle{Weight: weight, Italic: italic}
	h, err := g.ctx.FontLoadFamilyEx(family, uint32(fontSize), scale, style)
	if err != nil {
		return registerFontEx(g.ctx.FontPrimary(), fontSize, weight, italic, "sans-serif", "", nil, false)
	}
	return registerFontEx(h, fontSize, weight, italic, family, "", nil, true)
}

func currentDisplayScale() float32 {
	if g.displayScale <= 0 {
		return 1.0
	}
	return g.displayScale
}

func LoadFontEx(fileName string, fontSize int32, _ []int32, _ ...int32) Font {
	if g.ctx == nil {
		return Font{BaseSize: fontSize}
	}
	scale := currentDisplayScale()
	family := familyFromPath(fileName)
	if fileName != "" {
		if h, err := g.ctx.FontLoadFile(fileName, uint32(fontSize), scale); err == nil {
			return registerFont(h, fontSize, family, fileName, nil, true)
		}
	}
	h, err := g.ctx.FontLoadFamily(family, uint32(fontSize), scale)
	if err != nil {
		return registerFont(g.ctx.FontPrimary(), fontSize, "sans-serif", "", nil, false)
	}
	return registerFont(h, fontSize, family, "", nil, true)
}

func LoadFontFromMemory(_ string, data []byte, fontSize int32, _ []int32, _ ...int32) Font {
	if g.ctx == nil {
		return Font{BaseSize: fontSize}
	}
	scale := currentDisplayScale()
	if len(data) > 0 {
		if h, err := g.ctx.FontLoadMemory(data, uint32(fontSize), scale); err == nil {
			return registerFont(h, fontSize, "monospace", "", data, true)
		}
	}
	h, err := g.ctx.FontLoadFamily("monospace", uint32(fontSize), scale)
	if err != nil {
		return registerFont(g.ctx.FontPrimary(), fontSize, "sans-serif", "", nil, false)
	}
	return registerFont(h, fontSize, "monospace", "", nil, true)
}

func UnloadFont(font Font) {
	if g.ctx == nil || font.Texture.ID == 0 {
		return
	}
	for k, h := range g.fontSizeCache {
		if k.fontID == font.Texture.ID {
			g.ctx.FontUnload(h)
			delete(g.fontSizeCache, k)
		}
	}
	if fe, ok := g.fonts[font.Texture.ID]; ok {
		if fe.isLoaded {
			g.ctx.FontUnload(fe.handle)
		}
		delete(g.fonts, font.Texture.ID)
	}
}

func GetGlyphIndex(font Font, codepoint rune) int32 {
	if codepoint <= 0 {
		return 0
	}
	if g.ctx == nil {
		return int32(codepoint)
	}
	fe, ok := g.fonts[font.Texture.ID]
	if !ok {
		return 0
	}
	if g.ctx.FontHasGlyph(fe.handle, codepoint) {
		return int32(codepoint)
	}
	return 0
}

func MeasureTextEx(font Font, text string, fontSize float32, spacing float32) Vector2 {
	if text == "" {
		return Vector2{}
	}
	if fontSize <= 0 {
		fontSize = float32(font.BaseSize)
		if fontSize <= 0 {
			fontSize = 16
		}
	}
	if h, ok := resolveFontHandle(font, fontSize); ok {
		if spacing != 0 {
			if w, ht, okM := g.ctx.MeasureTextEx(h, text, flange.TextStyle{LetterSpacing: spacing}); okM {
				return Vector2{X: w, Y: ht}
			}
		} else if w, ht, okM := g.ctx.MeasureText(h, text); okM {
			return Vector2{X: w, Y: ht}
		}
	}
	// Deterministic fallback safe for headless unit tests
	runes := float32(len([]rune(text)))
	w := runes * fontSize * 0.6
	if spacing != 0 && runes > 1 {
		w += (runes - 1) * spacing
	}
	return Vector2{
		X: w,
		Y: fontSize * 1.2,
	}
}

func ensureGlyphScratch(minCap int) []flange.Glyph {
	if minCap < 512 {
		minCap = 512
	}
	if len(g.glyphScratch) < minCap {
		g.glyphScratch = make([]flange.Glyph, minCap)
	}
	return g.glyphScratch[:minCap]
}

func DrawTextEx(font Font, text string, position Vector2, fontSize float32, spacing float32, tint Color) {
	if g.ctx == nil || text == "" {
		return
	}
	if fontSize <= 0 {
		fontSize = float32(font.BaseSize)
		if fontSize <= 0 {
			fontSize = 16
		}
	}
	dst := ensureGlyphScratch(len(text))
	fc := toFlangeColor(tint)
	posX := float32(math.Round(float64(position.X)))
	baselineY := position.Y + fontSize*0.85
	lineH := fontSize * 1.2

	var n uint32
	if h, ok := resolveFontHandle(font, fontSize); ok {
		if ascent, descent, lineHeight, okM := g.ctx.FontMetrics(h); okM && ascent > 0 && ascent <= fontSize*1.5 && lineHeight > 0 && lineHeight <= fontSize*2.0 {
			_ = descent
			lineH = lineHeight
			baselineY = position.Y + lineHeight*0.5 + fontSize*0.32
		}
		baselineY = float32(math.Round(float64(baselineY)))
		if spacing != 0 {
			n = g.ctx.ShapeTextFontEx(h, text, posX, baselineY, fc, flange.TextStyle{LetterSpacing: spacing}, dst)
		} else {
			n = g.ctx.ShapeTextFont(h, text, posX, baselineY, fc, dst)
		}
	} else {
		baselineY = float32(math.Round(float64(baselineY)))
		n = g.ctx.ShapeText(text, posX, baselineY, fc, dst)
	}
	if n > 0 {
		maxDim := fontSize * 1.05
		for i := uint32(0); i < n; i++ {
			if dst[i].UV.X >= 2.0 && dst[i].Bounds.W > 0 && dst[i].Bounds.H > 0 {
				if dst[i].Bounds.W > maxDim || dst[i].Bounds.H > maxDim {
					maxSide := dst[i].Bounds.W
					if dst[i].Bounds.H > maxSide {
						maxSide = dst[i].Bounds.H
					}
					scale := maxDim / maxSide
					dst[i].Bounds.W *= scale
					dst[i].Bounds.H *= scale
					dst[i].Bounds.Y = float32(math.Round(float64(position.Y + (lineH-dst[i].Bounds.H)*0.5)))
				}
			}
		}
		pushGlyphs(dst[:n], currentClipID())
	}
}

func DrawTextCodepoint(font Font, codepoint rune, position Vector2, fontSize float32, tint Color) {
	if codepoint == 0 {
		return
	}
	DrawTextEx(font, string(codepoint), position, fontSize, 0, tint)
}

// Images & Textures
func NewImage(data []byte, width, height, mipmaps, format int32) *Image {
	cp := make([]byte, len(data))
	copy(cp, data)
	return &Image{Data: cp, Width: width, Height: height, Mipmaps: mipmaps, Format: format}
}

func LoadImageFromMemory(fileType string, data []byte, dataSize int32) *Image {
	if len(data) == 0 {
		return &Image{}
	}
	if dataSize > 0 && int(dataSize) < len(data) {
		data = data[:dataSize]
	}
	if fileType != "" && !strings.EqualFold(fileType, ".png") && !strings.EqualFold(fileType, "png") {
		return &Image{}
	}
	src, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return &Image{}
	}
	bounds := src.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	if w <= 0 || h <= 0 {
		return &Image{}
	}
	rgba := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(rgba, rgba.Bounds(), src, bounds.Min, draw.Src)
	return &Image{
		Data:    rgba.Pix,
		Width:   int32(w),
		Height:  int32(h),
		Mipmaps: 1,
		Format:  UncompressedR8g8b8a8,
	}
}

func UnloadImage(img *Image) {
	if img != nil {
		img.Data = nil
	}
}

func LoadTextureFromImage(img *Image) Texture2D {
	if g.ctx == nil || img == nil || len(img.Data) == 0 || img.Width <= 0 || img.Height <= 0 {
		return Texture2D{}
	}
	h, err := g.ctx.ImageCreate(uint32(img.Width), uint32(img.Height), img.Data)
	if err != nil {
		return Texture2D{}
	}
	id := g.nextTexID
	g.nextTexID++
	g.textures[id] = texEntry{handle: h, width: img.Width, height: img.Height}
	return Texture2D{ID: id, Width: img.Width, Height: img.Height, Mipmaps: 1, Format: UncompressedR8g8b8a8}
}

func UpdateTexture(tex Texture2D, pixels []byte) {
	if g.ctx == nil || tex.ID == 0 || len(pixels) == 0 {
		return
	}
	te, ok := g.textures[tex.ID]
	if !ok || te.width <= 0 || te.height <= 0 {
		return
	}
	expected := int(te.width) * int(te.height) * 4
	if len(pixels) < expected {
		return
	}
	_ = g.ctx.ImageUpdate(te.handle, pixels[:expected])
}

func SetTextureFilter(_ Texture2D, _ int32) {}

func UnloadTexture(tex Texture2D) {
	if g.ctx == nil || tex.ID == 0 {
		return
	}
	if te, ok := g.textures[tex.ID]; ok {
		g.ctx.ImageDestroy(te.handle)
		delete(g.textures, tex.ID)
	}
}

func DrawTextureRec(tex Texture2D, source Rectangle, position Vector2, tint Color) {
	dest := Rectangle{X: position.X, Y: position.Y, Width: source.Width, Height: source.Height}
	DrawTexturePro(tex, source, dest, Vector2{}, 0, tint)
}

func DrawTexturePro(tex Texture2D, source, dest Rectangle, origin Vector2, _ float32, tint Color) {
	if g.ctx == nil || tex.ID == 0 {
		return
	}
	te, ok := g.textures[tex.ID]
	if !ok {
		return
	}
	tw := float32(te.width)
	th := float32(te.height)
	if tw <= 0 || th <= 0 {
		return
	}
	u0 := source.X / tw
	v0 := source.Y / th
	u1 := (source.X + source.Width) / tw
	v1 := (source.Y + source.Height) / th
	g.cmds = append(g.cmds, flange.DrawCmd{
		Kind:        flange.DrawCmdImages,
		Count:       1,
		ClipID:      currentClipID(),
		ImageHandle: te.handle,
		Bounds:      flange.Rect{X: dest.X - origin.X, Y: dest.Y - origin.Y, W: dest.Width, H: dest.Height},
		UV:          flange.Rect{X: u0, Y: v0, W: u1, H: v1},
		Tint:        toFlangeColor(tint),
	})
}

// Offscreen / shader / blend compatibility stubs (GemTty shader presets continue to parse & toggle cleanly)
func LoadRenderTexture(width, height int32) RenderTexture2D {
	return RenderTexture2D{Texture: Texture2D{Width: width, Height: height}}
}
func UnloadRenderTexture(_ RenderTexture2D)          {}
func BeginTextureMode(_ RenderTexture2D)             {}
func EndTextureMode()                                {}
func BeginBlendMode(_ int32)                         {}
func EndBlendMode()                                  {}
func SetBlendFactors(_, _, _ int32)                  {}
func SetBlendFactorsSeparate(_, _, _, _, _, _ int32) {}
