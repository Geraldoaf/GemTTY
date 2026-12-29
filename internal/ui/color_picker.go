package ui

import (
	"gemtty/internal/config"
	"math"
	"strconv"
	"strings"

	rl "gemtty/internal/gfx"
)

const colorWheelSize = 180

var colorWheelTex rl.Texture2D

func rgbToHSV(c rl.Color) (float32, float32, float32) {
	r := float64(c.R) / 255.0
	g := float64(c.G) / 255.0
	b := float64(c.B) / 255.0
	maxV := math.Max(r, math.Max(g, b))
	minV := math.Min(r, math.Min(g, b))
	delta := maxV - minV

	var h float64
	if delta > 0 {
		switch maxV {
		case r:
			h = 60.0 * math.Mod((g-b)/delta, 6.0)
			if h < 0 {
				h += 360.0
			}
		case g:
			h = 60.0 * ((b-r)/delta + 2.0)
		case b:
			h = 60.0 * ((r-g)/delta + 4.0)
		}
	}
	var s float64
	if maxV > 0 {
		s = delta / maxV
	}
	return float32(h), float32(s), float32(maxV)
}

func hsvToRGB(h, s, v float32) rl.Color {
	hf := math.Mod(float64(h), 360.0)
	if hf < 0 {
		hf += 360.0
	}
	sf := float64(s)
	vf := float64(v)
	c := vf * sf
	x := c * (1.0 - math.Abs(math.Mod(hf/60.0, 2.0)-1.0))
	m := vf - c

	var r, g, b float64
	switch {
	case hf < 60:
		r, g, b = c, x, 0
	case hf < 120:
		r, g, b = x, c, 0
	case hf < 180:
		r, g, b = 0, c, x
	case hf < 240:
		r, g, b = 0, x, c
	case hf < 300:
		r, g, b = x, 0, c
	default:
		r, g, b = c, 0, x
	}
	return rl.NewColor(
		uint8(math.Round((r+m)*255.0)),
		uint8(math.Round((g+m)*255.0)),
		uint8(math.Round((b+m)*255.0)),
		255,
	)
}

func ensureColorWheelTex() rl.Texture2D {
	if colorWheelTex.ID != 0 {
		return colorWheelTex
	}
	pixels := make([]byte, colorWheelSize*colorWheelSize*4)
	radius := float64(colorWheelSize) * 0.5
	cx := radius - 0.5
	cy := radius - 0.5
	for y := 0; y < colorWheelSize; y++ {
		for x := 0; x < colorWheelSize; x++ {
			dx := float64(x) - cx
			dy := float64(y) - cy
			dist := math.Hypot(dx, dy)
			idx := (y*colorWheelSize + x) * 4
			if dist > radius+0.5 {
				pixels[idx+3] = 0
				continue
			}
			sat := dist / radius
			if sat > 1.0 {
				sat = 1.0
			}
			ang := math.Atan2(dy, dx) * 180.0 / math.Pi
			if ang < 0 {
				ang += 360.0
			}
			col := hsvToRGB(float32(ang), float32(sat), 1.0)
			alpha := float64(255)
			if dist > radius-0.5 {
				alpha = math.Max(0, math.Min(1, (radius+0.5)-dist)) * 255.0
			}
			pixels[idx] = col.R
			pixels[idx+1] = col.G
			pixels[idx+2] = col.B
			pixels[idx+3] = uint8(math.Round(alpha))
		}
	}
	img := rl.NewImage(pixels, colorWheelSize, colorWheelSize, 1, rl.UncompressedR8g8b8a8)
	colorWheelTex = rl.LoadTextureFromImage(img)
	rl.UnloadImage(img)
	return colorWheelTex
}

func applyColorOverride(fieldID, hex string) *config.ColorOverrides {
	ov := CurrentColorOverrides()
	switch fieldID {
	case "bg":
		ov.Background = hex
	case "fg":
		ov.Foreground = hex
	case "ui_text":
		ov.UIText = hex
	case "sidebar":
		ov.Sidebar = hex
	case "accent":
		ov.Accent = hex
	case "window_border":
		ov.WindowBorder = hex
	case "terminal_border":
		ov.TerminalBorder = hex
	case "button_border":
		ov.ButtonBorder = hex
	case "border_focus":
		ov.BorderFocus = hex
	case "border":
		ov.Border = hex
	case "gap":
		ov.Gap = hex
	case "cursor":
		ov.Cursor = hex
	default:
		if strings.HasPrefix(fieldID, "ansi:") {
			if idx, err := strconv.Atoi(strings.TrimPrefix(fieldID, "ansi:")); err == nil && idx >= 0 && idx < len(ov.ANSI) {
				ov.ANSI[idx] = hex
			}
		}
	}
	return &ov
}

func (modal *SettingsModal) openColorPicker(fieldID, title, hex string) {
	modal.EditingField = fieldID
	modal.HexInput = hex
	modal.ColorPickerField = fieldID
	modal.ColorPickerTitle = title
	modal.ColorPickerDragWheel = false
	modal.ColorPickerDragVal = false
	if c, ok := ParseHexColor(hex); ok {
		modal.ColorPickerH, modal.ColorPickerS, modal.ColorPickerV = rgbToHSV(c)
	} else {
		modal.ColorPickerH, modal.ColorPickerS, modal.ColorPickerV = 210, 0.5, 0.8
	}
}

func (modal *SettingsModal) closeColorPicker() {
	modal.ColorPickerField = ""
	modal.ColorPickerTitle = ""
	modal.ColorPickerDragWheel = false
	modal.ColorPickerDragVal = false
}

func (modal *SettingsModal) drawColorPickerModal(
	titleFont, labelFont, monoFont rl.Font,
	bounds rl.Rectangle,
	mouse rl.Vector2,
	action *SettingsAction,
) {
	if modal.ColorPickerField == "" {
		return
	}

	scrim := Theme.Scrim
	if scrim.A == 0 {
		scrim = rl.NewColor(0, 0, 0, 150)
	}
	rl.DrawRectangleRec(bounds, scrim)

	const modalW = float32(316)
	const modalH = float32(312)
	mRect := rl.NewRectangle(
		bounds.X+(bounds.Width-modalW)*0.5,
		bounds.Y+(bounds.Height-modalH)*0.5,
		modalW,
		modalH,
	)

	if rl.IsMouseButtonPressed(rl.MouseLeftButton) && !rl.CheckCollisionPointRec(mouse, mRect) {
		modal.closeColorPicker()
		return
	}

	DrawShadow(mRect, 0.45)
	mRad := roundnessForRadius(mRect, 12)
	rl.DrawRectangleRounded(mRect, mRad, 10, Theme.SurfaceContainerLow)
	rl.DrawRectangleRoundedLinesEx(mRect, mRad, 10, 1, Theme.OutlineVariant)

	pad := float32(20)
	rl.DrawTextEx(titleFont, truncateLabel(modal.ColorPickerTitle, 26), rl.NewVector2(mRect.X+pad, mRect.Y+16), TypeTitleMd, 0, Theme.OnChromeFrame)

	// Color wheel (180x180)
	wheelRect := rl.NewRectangle(mRect.X+pad+18, mRect.Y+52, float32(colorWheelSize), float32(colorWheelSize))
	wheelTex := ensureColorWheelTex()
	if wheelTex.ID != 0 {
		src := rl.NewRectangle(0, 0, float32(wheelTex.Width), float32(wheelTex.Height))
		// Tint wheel by current brightness (V) so the visual matches the selected color
		vByte := uint8(math.Round(float64(modal.ColorPickerV) * 255.0))
		if vByte < 32 {
			vByte = 32
		}
		rl.DrawTexturePro(wheelTex, src, wheelRect, rl.Vector2{}, 0, rl.NewColor(vByte, vByte, vByte, 255))
	}

	// Brightness (Value) vertical bar
	barRect := rl.NewRectangle(wheelRect.X+wheelRect.Width+24, wheelRect.Y, 24, wheelRect.Height)
	topCol := hsvToRGB(modal.ColorPickerH, modal.ColorPickerS, 1.0)
	const barSlices = 45
	sliceH := barRect.Height / float32(barSlices)
	for i := 0; i < barSlices; i++ {
		t := 1.0 - float32(i)/float32(barSlices-1)
		c := rl.NewColor(
			uint8(float32(topCol.R)*t),
			uint8(float32(topCol.G)*t),
			uint8(float32(topCol.B)*t),
			255,
		)
		rl.DrawRectangleRec(rl.NewRectangle(barRect.X, barRect.Y+float32(i)*sliceH, barRect.Width, sliceH+1), c)
	}
	rl.DrawRectangleRoundedLinesEx(barRect, 0.15, 4, 1, Theme.OutlineVariant)

	// Handle mouse dragging
	wRadius := wheelRect.Width * 0.5
	wCX := wheelRect.X + wRadius
	wCY := wheelRect.Y + wRadius
	if rl.IsMouseButtonPressed(rl.MouseLeftButton) {
		dx := mouse.X - wCX
		dy := mouse.Y - wCY
		if dx*dx+dy*dy <= (wRadius+6)*(wRadius+6) {
			modal.ColorPickerDragWheel = true
		} else if rl.CheckCollisionPointRec(mouse, rl.NewRectangle(barRect.X-4, barRect.Y-4, barRect.Width+8, barRect.Height+8)) {
			modal.ColorPickerDragVal = true
		}
	}
	if !rl.IsMouseButtonDown(rl.MouseLeftButton) {
		modal.ColorPickerDragWheel = false
		modal.ColorPickerDragVal = false
	}

	changed := false
	if modal.ColorPickerDragWheel {
		dx := float64(mouse.X - wCX)
		dy := float64(mouse.Y - wCY)
		dist := math.Hypot(dx, dy)
		sat := dist / float64(wRadius)
		if sat > 1.0 {
			sat = 1.0
		}
		ang := math.Atan2(dy, dx) * 180.0 / math.Pi
		if ang < 0 {
			ang += 360.0
		}
		modal.ColorPickerH = float32(ang)
		modal.ColorPickerS = float32(sat)
		changed = true
	}
	if modal.ColorPickerDragVal {
		v := 1.0 - (mouse.Y-barRect.Y)/barRect.Height
		if v < 0 {
			v = 0
		}
		if v > 1 {
			v = 1
		}
		modal.ColorPickerV = v
		changed = true
	}

	// Wheel knob indicator
	angRad := float64(modal.ColorPickerH) * math.Pi / 180.0
	knobDist := float64(modal.ColorPickerS) * float64(wRadius)
	knobX := wCX + float32(math.Cos(angRad)*knobDist)
	knobY := wCY + float32(math.Sin(angRad)*knobDist)
	rl.DrawCircleV(rl.NewVector2(knobX, knobY), 7, rl.NewColor(255, 255, 255, 235))
	rl.DrawCircleV(rl.NewVector2(knobX, knobY), 5, hsvToRGB(modal.ColorPickerH, modal.ColorPickerS, modal.ColorPickerV))

	// Value bar indicator
	valY := barRect.Y + (1.0-modal.ColorPickerV)*barRect.Height
	rl.DrawRectangleRec(rl.NewRectangle(barRect.X-3, valY-2, barRect.Width+6, 4), rl.NewColor(255, 255, 255, 240))

	curCol := hsvToRGB(modal.ColorPickerH, modal.ColorPickerS, modal.ColorPickerV)
	curHex := FormatHexColor(curCol)
	if changed {
		modal.HexInput = curHex
		action.ApplyColors = applyColorOverride(modal.ColorPickerField, curHex)
	}

	// Footer: swatch + hex + OK
	footerY := mRect.Y + mRect.Height - 54
	rl.DrawLineEx(rl.NewVector2(mRect.X, footerY), rl.NewVector2(mRect.X+mRect.Width, footerY), 1, Theme.OutlineVariant)

	previewSw := rl.NewRectangle(mRect.X+pad, footerY+14, 28, 26)
	rl.DrawRectangleRounded(previewSw, roundnessForRadius(previewSw, 6), 6, curCol)
	rl.DrawRectangleRoundedLinesEx(previewSw, roundnessForRadius(previewSw, 6), 6, 1, Theme.OutlineVariant)
	drawTextVCentered(monoFont, curHex, previewSw.X+38, footerY+13, 28, TypeMonoSm, Theme.OnChromeFrame)

	okBtn := rl.NewRectangle(mRect.X+mRect.Width-pad-76, footerY+11, 76, 32)
	if DrawButton(labelFont, okBtn, "OK", true, rl.CheckCollisionPointRec(mouse, okBtn)) {
		modal.closeColorPicker()
	}
}
