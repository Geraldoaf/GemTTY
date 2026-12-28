package terminal

import (
	"runtime"
	"time"

	rl "gemtty/internal/gfx"
)

func (img *terminalImage) advanceAnimation(now time.Time) bool {
	if len(img.frames) <= 1 || img.animFinished || now.Before(img.nextFrameAt) {
		return false
	}
	nextIdx := img.frameIdx + 1
	if nextIdx >= len(img.frames) {
		if img.loopCount == -1 {
			img.frameIdx = len(img.frames) - 1
			img.animFinished = true
			return false
		}
		if img.loopCount > 0 {
			img.loopsDone++
			if img.loopsDone >= img.loopCount {
				img.frameIdx = len(img.frames) - 1
				img.animFinished = true
				return false
			}
		}
		nextIdx = 0
	}
	img.frameIdx = nextIdx
	img.nextFrameAt = now.Add(img.frames[nextIdx].delay)
	return true
}

// syncAndUpload (Main Thread): drena imagens decodificadas e sobe no máximo maxUploadsPerFrame para a GPU.
func (m *imageManager) syncAndUpload() {
	m.flushReleases()

	for {
		select {
		case res := <-m.decodedCh:
			m.mu.Lock()
			for _, img := range m.images {
				if img.id == res.placementID {
					if !res.ok {
						img.failed = true
					} else {
						img.cacheKey = res.cacheKey
						img.pixelW = res.pixelW
						img.pixelH = res.pixelH
						img.pixels = res.pixels
						img.frames = res.frames
						img.loopCount = res.loopCount
					}
					break
				}
			}
			m.mu.Unlock()
		default:
			goto upload
		}
	}

upload:
	uploads := 0
	now := time.Now()
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, img := range m.images {
		if img.failed {
			continue
		}
		if img.loaded {
			if img.advanceAnimation(now) {
				rl.UpdateTexture(img.tex, img.frames[img.frameIdx].pixels)
				runtime.KeepAlive(img.frames[img.frameIdx].pixels)
				rl.RequestRedraw()
			} else if len(img.frames) > 1 && !img.animFinished {
				rl.RequestRedraw()
			}
			continue
		}
		if len(img.frames) > 1 {
			if uploads >= maxUploadsPerFrame {
				rl.RequestRedraw()
				continue
			}
			rlImg := rl.NewImage(img.frames[0].pixels, int32(img.pixelW), int32(img.pixelH), 1, rl.UncompressedR8g8b8a8)
			tex := rl.LoadTextureFromImage(rlImg)
			rl.SetTextureFilter(tex, rl.FilterBilinear)
			runtime.KeepAlive(img.frames[0].pixels)
			img.tex = tex
			img.loaded = true
			img.frameIdx = 0
			img.nextFrameAt = now.Add(img.frames[0].delay)
			uploads++
			rl.RequestRedraw()
			continue
		}
		if img.pixels == nil {
			continue
		}
		if tex, ok := m.cache.Acquire(img.cacheKey); ok {
			img.tex = tex
			img.pixels = nil
			img.loaded = true
			continue
		}
		if uploads >= maxUploadsPerFrame {
			continue
		}
		img.tex = m.cache.Upload(img.cacheKey, img.pixels, img.pixelW, img.pixelH)
		img.pixels = nil
		img.loaded = true
		uploads++
	}
}

// drawLayer desenha apenas imagens visíveis da camada (behindText == true para z < 0, false para z >= 0).
func (m *imageManager) drawLayer(altScreen, behindText bool, termRows, charW, charH int, offsetX, offsetY float32) {
	screenH := float32(rl.GetScreenHeight())

	m.mu.Lock()
	defer m.mu.Unlock()

	for _, img := range m.images {
		if img.altScreen != altScreen || !img.loaded {
			continue
		}
		if behindText && img.zIndex >= 0 {
			continue
		}
		if !behindText && img.zIndex < 0 {
			continue
		}

		destY := offsetY + float32(img.row*charH)
		destH := float32(img.heightRows * charH)

		// Culling: ignora imagens completamente fora da janela visível
		if destY+destH < 0 || destY > screenH || img.row >= termRows {
			continue
		}

		destX := offsetX + float32(img.col*charW)
		destW := float32(img.widthCols * charW)

		src := rl.NewRectangle(0, 0, float32(img.tex.Width), float32(img.tex.Height))
		dest := rl.NewRectangle(destX, destY, destW, destH)
		rl.DrawTexturePro(img.tex, src, dest, rl.Vector2{}, 0, rl.White)
	}
}
