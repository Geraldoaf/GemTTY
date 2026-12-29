package ui

import (
	"math"
	"strings"

	rl "gemtty/internal/gfx"
)

func drawTextVCentered(font rl.Font, text string, x, rectY, rectH, fontSize float32, color rl.Color) {
	sz := rl.MeasureTextEx(font, text, fontSize, 0)
	y := rectY + (rectH-sz.Y)/2
	rl.DrawTextEx(font, text, rl.NewVector2(x, y), fontSize, 0, color)
}

func DrawIconSidebar(cx, cy, s float32, pinned bool, color rl.Color) {
	w := s
	h := s * 0.82
	r := rl.NewRectangle(cx-w/2, cy-h/2, w, h)
	rl.DrawRectangleRoundedLinesEx(r, 0.25, 4, 1.4, color)
	divX := r.X + w*0.36
	rl.DrawLineEx(rl.NewVector2(divX, r.Y+1), rl.NewVector2(divX, r.Y+h-1), 1.4, color)
	if pinned {
		fill := rl.NewRectangle(r.X+1.5, r.Y+1.5, w*0.36-2, h-3)
		rl.DrawRectangleRounded(fill, 0.2, 4, color)
	}
}

func DrawIconChevron(cx, cy, s float32, expanded bool, color rl.Color) {
	if expanded {
		drawCachedIcon("chevron_down", cx, cy, s, color, func(x, y float64) float64 {
			const half = 0.34
			d1 := sdSegment(x, y, -half, -half*0.45, 0, half*0.55)
			d2 := sdSegment(x, y, 0, half*0.55, half, -half*0.45)
			return math.Min(d1, d2) - 0.055
		})
		return
	}
	drawCachedIcon("chevron_right", cx, cy, s, color, func(x, y float64) float64 {
		const half = 0.34
		d1 := sdSegment(x, y, -half*0.45, -half, half*0.55, 0)
		d2 := sdSegment(x, y, half*0.55, 0, -half*0.45, half)
		return math.Min(d1, d2) - 0.055
	})
}

func DrawIconTile(cx, cy, s float32, color rl.Color) {
	gap := float32(2)
	boxW := (s - gap) / 2
	boxH := s * 0.82
	x0 := cx - s/2
	y0 := cy - boxH/2
	rl.DrawRectangleRoundedLinesEx(rl.NewRectangle(x0, y0, boxW, boxH), 0.25, 4, 1.3, color)
	rl.DrawRectangleRoundedLinesEx(rl.NewRectangle(x0+boxW+gap, y0, boxW, boxH), 0.25, 4, 1.3, color)
}

func DrawIconPlus(cx, cy, s float32, color rl.Color) {
	half := s * 0.38
	rl.DrawLineEx(rl.NewVector2(cx-half, cy), rl.NewVector2(cx+half, cy), 1.6, color)
	rl.DrawLineEx(rl.NewVector2(cx, cy-half), rl.NewVector2(cx, cy+half), 1.6, color)
}

func DrawIconClose(cx, cy, s float32, color rl.Color) {
	drawCachedIcon("close", cx, cy, s, color, func(x, y float64) float64 {
		const half = 0.32
		d1 := sdSegment(x, y, -half, -half, half, half)
		d2 := sdSegment(x, y, half, -half, -half, half)
		return math.Min(d1, d2) - 0.052
	})
}

func DrawIconTerminal(cx, cy, s float32, color rl.Color) {
	drawCachedIcon("terminal", cx, cy, s, color, func(x, y float64) float64 {
		const half = 0.36
		d1 := sdSegment(x, y, -half, -half*0.7, -half*0.15, 0)
		d2 := sdSegment(x, y, -half*0.15, 0, -half, half*0.7)
		d3 := sdSegment(x, y, half*0.1, half*0.65, half, half*0.65)
		return math.Min(math.Min(d1, d2), d3) - 0.052
	})
}

func DrawIconGear(cx, cy, s float32, color rl.Color) {
	drawCachedIcon("gear", cx, cy, s, color, func(x, y float64) float64 {
		const rOuter = 0.32
		const rInner = 0.14
		r := math.Hypot(x, y)
		d := math.Min(math.Abs(r-rOuter)-0.048, math.Abs(r-rInner)-0.045)
		for i := 0; i < 6; i++ {
			ang := float64(i) * math.Pi / 3.0
			cosA, sinA := math.Cos(ang), math.Sin(ang)
			dt := sdSegment(x, y, cosA*(rOuter-0.02), sinA*(rOuter-0.02), cosA*(rOuter+0.14), sinA*(rOuter+0.14)) - 0.055
			if dt < d {
				d = dt
			}
		}
		return d
	})
}

func DrawIconFolder(cx, cy, s float32, color rl.Color) {
	w := s
	h := s * 0.76
	x0 := cx - w/2
	y0 := cy - h/2
	tabW := w * 0.44
	tabH := h * 0.24
	rl.DrawRectangleRounded(rl.NewRectangle(x0, y0, tabW, tabH+1), 0.35, 4, color)
	rl.DrawRectangleRoundedLinesEx(rl.NewRectangle(x0, y0+tabH*0.7, w, h-tabH*0.7), 0.22, 4, 1.4, color)
}

func DrawIconLayers(cx, cy, s float32, color rl.Color) {
	drawCachedIcon("layers", cx, cy, s, color, func(x, y float64) float64 {
		const hw = 0.44
		const hh = 0.22
		const off = hh * 1.15
		d := sdSegment(x, y, 0, -hh*1.3, hw, -hh*0.2)
		d = math.Min(d, sdSegment(x, y, hw, -hh*0.2, 0, hh*0.9))
		d = math.Min(d, sdSegment(x, y, 0, hh*0.9, -hw, -hh*0.2))
		d = math.Min(d, sdSegment(x, y, -hw, -hh*0.2, 0, -hh*1.3))
		d = math.Min(d, sdSegment(x, y, -hw, -hh*0.2+off, 0, hh*0.9+off))
		d = math.Min(d, sdSegment(x, y, 0, hh*0.9+off, hw, -hh*0.2+off))
		return d - 0.048
	})
}

// DrawSessionActivityIcon renders a dynamic vector icon and semantic accent
// color based on the foreground process running in a terminal session.
func DrawSessionActivityIcon(cx, cy, s float32, proc string, fallbackColor rl.Color) {
	switch strings.ToLower(strings.TrimSpace(proc)) {
	case "ssh", "mosh", "scp", "sftp", "telnet", "rsync":
		col := rl.NewColor(0x38, 0xBD, 0xF8, 255) // cyan network
		drawCachedIcon("activity_ssh", cx, cy, s, col, func(x, y float64) float64 {
			d := math.Abs(math.Hypot(x, y)-0.38) - 0.055
			d = math.Min(d, sdSegment(x, y, -0.36, 0, 0.36, 0)-0.045)
			d = math.Min(d, sdSegment(x, y, 0, -0.36, 0, 0.36)-0.045)
			return d
		})
	case "nvim", "vim", "vi", "nano", "hx", "helix", "emacs", "micro", "kate", "code":
		col := rl.NewColor(0x34, 0xD3, 0x99, 255) // emerald code
		drawCachedIcon("activity_editor", cx, cy, s, col, func(x, y float64) float64 {
			d := sdSegment(x, y, -0.14, -0.24, -0.38, 0)
			d = math.Min(d, sdSegment(x, y, -0.38, 0, -0.14, 0.24))
			d = math.Min(d, sdSegment(x, y, 0.14, -0.24, 0.38, 0))
			d = math.Min(d, sdSegment(x, y, 0.38, 0, 0.14, 0.24))
			return d - 0.055
		})
	case "git", "lazygit", "tig", "gh", "gitui":
		col := rl.NewColor(0xFB, 0x92, 0x3C, 255) // orange git
		drawCachedIcon("activity_git", cx, cy, s, col, func(x, y float64) float64 {
			d := sdSegment(x, y, -0.22, -0.3, -0.22, 0.3) - 0.05
			d = math.Min(d, sdSegment(x, y, -0.22, 0.12, 0.22, -0.16)-0.045)
			d = math.Min(d, math.Hypot(x+0.22, y+0.3)-0.11)
			d = math.Min(d, math.Hypot(x+0.22, y-0.3)-0.11)
			d = math.Min(d, math.Hypot(x-0.22, y+0.16)-0.11)
			return d
		})
	case "docker", "podman", "kubectl", "k9s", "helm", "compose":
		col := rl.NewColor(0x60, 0xA5, 0xFA, 255) // blue container
		DrawIconLayers(cx, cy, s, col)
	case "pacman", "yay", "paru", "apt", "apt-get", "dnf", "make", "cmake", "go", "cargo", "npm", "pnpm", "yarn", "bun", "python", "python3", "node", "rustc":
		col := rl.NewColor(0xFB, 0xBF, 0x24, 255) // amber build/pkg
		DrawIconGear(cx, cy, s, col)
	case "htop", "btop", "top", "nvtop", "iotop", "glances":
		col := rl.NewColor(0xC0, 0x84, 0xFC, 255) // purple monitor
		drawCachedIcon("activity_mon", cx, cy, s, col, func(x, y float64) float64 {
			d := sdSegment(x, y, -0.3, 0.32, -0.3, 0.02)
			d = math.Min(d, sdSegment(x, y, 0, 0.32, 0, -0.32))
			d = math.Min(d, sdSegment(x, y, 0.3, 0.32, 0.3, -0.12))
			return d - 0.065
		})
	default:
		if strings.TrimSpace(proc) != "" {
			drawCachedIcon("activity_run", cx, cy, s, Theme.Primary, func(x, y float64) float64 {
				d := sdSegment(x, y, -0.22, -0.32, 0.3, 0)
				d = math.Min(d, sdSegment(x, y, 0.3, 0, -0.22, 0.32))
				d = math.Min(d, sdSegment(x, y, -0.22, 0.32, -0.22, -0.32))
				return d - 0.055
			})
			return
		}
		DrawIconTerminal(cx, cy, s, fallbackColor)
	}
}

const (
	iconTexSize  = 64
	iconTexScale = 1.2 // maps [-0.6, 0.6] in normalized icon space to [0, iconTexSize]
)

var iconTexCache = map[string]rl.Texture2D{}

func drawCachedIcon(key string, cx, cy, s float32, color rl.Color, sdf func(x, y float64) float64) {
	tex, ok := iconTexCache[key]
	if !ok {
		img := rasterizeIconSDF(iconTexSize, sdf)
		tex = rl.LoadTextureFromImage(img)
		rl.UnloadImage(img)
		if tex.ID == 0 {
			return
		}
		iconTexCache[key] = tex
	}
	w := s * iconTexScale
	src := rl.NewRectangle(0, 0, float32(tex.Width), float32(tex.Height))
	dst := rl.NewRectangle(cx-w*0.5, cy-w*0.5, w, w)
	rl.DrawTexturePro(tex, src, dst, rl.NewVector2(0, 0), 0, color)
}

func rasterizeIconSDF(size int, sdf func(x, y float64) float64) *rl.Image {
	data := make([]byte, size*size*4)
	aa := iconTexScale / float64(size)
	for py := 0; py < size; py++ {
		ny := ((float64(py)+0.5)/float64(size) - 0.5) * iconTexScale
		for px := 0; px < size; px++ {
			nx := ((float64(px)+0.5)/float64(size) - 0.5) * iconTexScale
			d := sdf(nx, ny)
			cov := 0.5 - d/aa
			if cov <= 0 {
				continue
			}
			if cov > 1 {
				cov = 1
			}
			idx := (py*size + px) * 4
			data[idx] = 255
			data[idx+1] = 255
			data[idx+2] = 255
			data[idx+3] = uint8(cov*255.0 + 0.5)
		}
	}
	return rl.NewImage(data, int32(size), int32(size), 1, rl.UncompressedR8g8b8a8)
}

func sdSegment(px, py, ax, ay, bx, by float64) float64 {
	pax, pay := px-ax, py-ay
	bax, bay := bx-ax, by-ay
	denom := bax*bax + bay*bay
	if denom <= 1e-12 {
		return math.Hypot(pax, pay)
	}
	h := (pax*bax + pay*bay) / denom
	if h < 0 {
		h = 0
	} else if h > 1 {
		h = 1
	}
	return math.Hypot(pax-bax*h, pay-bay*h)
}
