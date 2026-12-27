package terminal

import (
	"bytes"
	"compress/zlib"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"gemtty/internal/render"
	"hash/fnv"
	"image"
	"image/draw"
	"image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"math"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	rl "gemtty/internal/gfx"
)

const (
	maxUploadsPerFrame = 2
	maxDecodeQueue     = 32
	maxTransmittedKeep = 64
	maxGIFFrames       = 300
)

type gifFrame struct {
	pixels []byte
	delay  time.Duration
}

type terminalImage struct {
	id          uint64
	kittyID     uint32
	placementID uint32
	altScreen   bool
	col         int
	row         int
	widthCols   int
	heightRows  int
	zIndex      int

	cacheKey uint64
	pixelW   int
	pixelH   int
	pixels   []byte
	tex      rl.Texture2D
	loaded   bool
	failed   bool

	frames       []gifFrame
	loopCount    int
	loopsDone    int
	frameIdx     int
	nextFrameAt  time.Time
	animFinished bool
}

type transmittedAsset struct {
	raw    []byte
	format int
	srcW   int
	srcH   int
}

type decodeJob struct {
	placementID uint64
	raw         []byte
	format      int // 0 = auto (PNG/JPG/GIF), 32 = RGBA, 24 = RGB
	srcW, srcH  int
	cropX       int
	cropY       int
	cropW       int
	cropH       int
	targetW     int
	targetH     int
}

type decodedResult struct {
	placementID uint64
	cacheKey    uint64
	pixelW      int
	pixelH      int
	pixels      []byte
	frames      []gifFrame
	loopCount   int
	ok          bool
}

type imageManager struct {
	mu          sync.Mutex
	nextID      uint64
	images      []*terminalImage
	transmitted map[uint32]transmittedAsset
	cache       *render.TextureCache
	decodeCh    chan decodeJob
	decodedCh   chan decodedResult
	done        chan struct{}
	closeOnce   sync.Once
}

func newImageManager() *imageManager {
	m := &imageManager{
		transmitted: make(map[uint32]transmittedAsset),
		cache:       render.NewTextureCache(render.DefaultMaxTextureVRAM),
		decodeCh:    make(chan decodeJob, maxDecodeQueue),
		decodedCh:   make(chan decodedResult, maxDecodeQueue),
		done:        make(chan struct{}),
	}
	go m.decodeWorker()
	return m
}

func (m *imageManager) decodeWorker() {
	for {
		select {
		case <-m.done:
			return
		case job := <-m.decodeCh:
			res := processDecodeJob(job)
			select {
			case m.decodedCh <- res:
			case <-m.done:
				return
			}
		}
	}
}

func (m *imageManager) close() {
	m.closeOnce.Do(func() {
		close(m.done)
	})
}

func (m *imageManager) unloadAll() {
	var toUnload []rl.Texture2D
	m.mu.Lock()
	for _, img := range m.images {
		if img.loaded && len(img.frames) > 1 {
			toUnload = append(toUnload, img.tex)
		}
	}
	m.images = nil
	m.transmitted = nil
	m.mu.Unlock()

	pendingReleaseMu.Lock()
	delete(pendingReleases, m)
	toUnload = append(toUnload, pendingTexUnloads[m]...)
	delete(pendingTexUnloads, m)
	pendingReleaseMu.Unlock()

	for _, tex := range toUnload {
		rl.UnloadTexture(tex)
	}
	m.cache.UnloadAll()
}

func (m *imageManager) hasImages(altScreen bool) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, img := range m.images {
		if img.altScreen == altScreen {
			return true
		}
	}
	return false
}

func (m *imageManager) scrollUp(altScreen bool, lines int) {
	if lines <= 0 {
		return
	}
	var toRelease []uint64
	var toUnload []rl.Texture2D

	m.mu.Lock()
	kept := m.images[:0]
	for _, img := range m.images {
		if img.altScreen == altScreen {
			img.row -= lines
			if img.row+img.heightRows <= -50 {
				collectRelease(img, &toRelease, &toUnload)
				continue
			}
		}
		kept = append(kept, img)
	}
	m.images = kept
	m.mu.Unlock()

	m.enqueueRelease(toRelease, toUnload)
}

func (m *imageManager) clearScreen(altScreen bool) {
	var toRelease []uint64
	var toUnload []rl.Texture2D

	m.mu.Lock()
	kept := m.images[:0]
	for _, img := range m.images {
		if img.altScreen == altScreen {
			collectRelease(img, &toRelease, &toUnload)
			continue
		}
		kept = append(kept, img)
	}
	m.images = kept
	m.mu.Unlock()

	m.enqueueRelease(toRelease, toUnload)
}

func (m *imageManager) eraseBelow(altScreen bool, fromRow int) {
	var toRelease []uint64
	var toUnload []rl.Texture2D

	m.mu.Lock()
	kept := m.images[:0]
	for _, img := range m.images {
		if img.altScreen == altScreen && img.row+img.heightRows > fromRow {
			collectRelease(img, &toRelease, &toUnload)
			continue
		}
		kept = append(kept, img)
	}
	m.images = kept
	m.mu.Unlock()

	m.enqueueRelease(toRelease, toUnload)
}

func (m *imageManager) eraseAbove(altScreen bool, toRow int) {
	var toRelease []uint64
	var toUnload []rl.Texture2D

	m.mu.Lock()
	kept := m.images[:0]
	for _, img := range m.images {
		if img.altScreen == altScreen && img.row <= toRow {
			collectRelease(img, &toRelease, &toUnload)
			continue
		}
		kept = append(kept, img)
	}
	m.images = kept
	m.mu.Unlock()

	m.enqueueRelease(toRelease, toUnload)
}

func (m *imageManager) deleteAll() {
	m.deleteByKittyID(0)
}

func (m *imageManager) deleteByKittyID(id uint32) {
	var toRelease []uint64
	var toUnload []rl.Texture2D

	m.mu.Lock()
	kept := m.images[:0]
	for _, img := range m.images {
		if id == 0 || img.kittyID == id {
			collectRelease(img, &toRelease, &toUnload)
			continue
		}
		kept = append(kept, img)
	}
	m.images = kept
	if id == 0 {
		m.transmitted = make(map[uint32]transmittedAsset)
	} else {
		delete(m.transmitted, id)
	}
	m.mu.Unlock()

	m.enqueueRelease(toRelease, toUnload)
}

func (m *imageManager) deleteByPlacement(imageID, placementID uint32, freeIfUnused bool) {
	var toRelease []uint64
	var toUnload []rl.Texture2D

	m.mu.Lock()
	kept := m.images[:0]
	remainingForID := false
	for _, img := range m.images {
		match := false
		if imageID > 0 && placementID > 0 {
			match = img.kittyID == imageID && img.placementID == placementID
		} else if imageID > 0 {
			match = img.kittyID == imageID
		} else if placementID > 0 {
			match = img.placementID == placementID
		}
		if match {
			collectRelease(img, &toRelease, &toUnload)
			continue
		}
		if imageID > 0 && img.kittyID == imageID {
			remainingForID = true
		}
		kept = append(kept, img)
	}
	m.images = kept
	if freeIfUnused && imageID > 0 && !remainingForID {
		delete(m.transmitted, imageID)
	}
	m.mu.Unlock()

	m.enqueueRelease(toRelease, toUnload)
}

func (m *imageManager) deleteAtCursor(altScreen bool, curX, curY int, freeIfUnused bool) {
	var toRelease []uint64
	var toUnload []rl.Texture2D
	candidateIDs := make(map[uint32]struct{})

	m.mu.Lock()
	kept := m.images[:0]
	for _, img := range m.images {
		intersects := img.altScreen == altScreen &&
			curX >= img.col && curX < img.col+img.widthCols &&
			curY >= img.row && curY < img.row+img.heightRows
		if intersects {
			collectRelease(img, &toRelease, &toUnload)
			if img.kittyID > 0 {
				candidateIDs[img.kittyID] = struct{}{}
			}
			continue
		}
		kept = append(kept, img)
	}
	m.images = kept
	if freeIfUnused && len(candidateIDs) > 0 {
		for _, img := range m.images {
			delete(candidateIDs, img.kittyID)
		}
		for id := range candidateIDs {
			delete(m.transmitted, id)
		}
	}
	m.mu.Unlock()

	m.enqueueRelease(toRelease, toUnload)
}

var pendingReleaseMu sync.Mutex
var pendingReleases = make(map[*imageManager][]uint64)
var pendingTexUnloads = make(map[*imageManager][]rl.Texture2D)

func collectRelease(img *terminalImage, keys *[]uint64, texs *[]rl.Texture2D) {
	if !img.loaded {
		return
	}
	if len(img.frames) > 1 {
		*texs = append(*texs, img.tex)
	} else {
		*keys = append(*keys, img.cacheKey)
	}
}

func (m *imageManager) enqueueRelease(keys []uint64, texs []rl.Texture2D) {
	if len(keys) == 0 && len(texs) == 0 {
		return
	}
	pendingReleaseMu.Lock()
	if len(keys) > 0 {
		pendingReleases[m] = append(pendingReleases[m], keys...)
	}
	if len(texs) > 0 {
		pendingTexUnloads[m] = append(pendingTexUnloads[m], texs...)
	}
	pendingReleaseMu.Unlock()
}

func (m *imageManager) flushReleases() {
	pendingReleaseMu.Lock()
	keys := pendingReleases[m]
	if len(keys) > 0 {
		delete(pendingReleases, m)
	}
	texs := pendingTexUnloads[m]
	if len(texs) > 0 {
		delete(pendingTexUnloads, m)
	}
	pendingReleaseMu.Unlock()

	for _, k := range keys {
		m.cache.Release(k)
	}
	for _, tex := range texs {
		rl.UnloadTexture(tex)
	}
}

func (m *imageManager) addPlacement(
	cmd imageCommand,
	raw []byte,
	srcW, srcH int,
	col, row int,
	termCols, termRows int,
	cellW, cellH int,
	altScreen bool,
) (heightRows int, moveCursor bool) {
	effW, effH, ok := effectiveCropDims(cmd, srcW, srcH)
	if !ok {
		return 0, false
	}
	wCols, hRows := computePlacementGrid(cmd, effW, effH, termCols, termRows, cellW, cellH)
	if wCols < 1 {
		wCols = 1
	}
	if hRows < 1 {
		hRows = 1
	}

	targetW := wCols * cellW
	targetH := hRows * cellH

	var toRelease []uint64
	var toUnload []rl.Texture2D
	m.mu.Lock()
	if cmd.Protocol == protoKitty && cmd.PlacementID > 0 {
		kept := m.images[:0]
		for _, existing := range m.images {
			if existing.altScreen == altScreen && existing.kittyID == cmd.ImageID && existing.placementID == cmd.PlacementID {
				collectRelease(existing, &toRelease, &toUnload)
				continue
			}
			kept = append(kept, existing)
		}
		m.images = kept
	}
	m.nextID++
	pid := m.nextID
	img := &terminalImage{
		id:          pid,
		kittyID:     cmd.ImageID,
		placementID: cmd.PlacementID,
		altScreen:   altScreen,
		col:         col,
		row:         row,
		widthCols:   wCols,
		heightRows:  hRows,
		zIndex:      cmd.ZIndex,
	}
	m.images = append(m.images, img)
	m.mu.Unlock()
	m.enqueueRelease(toRelease, toUnload)

	job := decodeJob{
		placementID: pid,
		raw:         raw,
		format:      cmd.Format,
		srcW:        srcW,
		srcH:        srcH,
		cropX:       cmd.CropX,
		cropY:       cmd.CropY,
		cropW:       cmd.CropW,
		cropH:       cmd.CropH,
		targetW:     targetW,
		targetH:     targetH,
	}

	select {
	case m.decodeCh <- job:
	case <-m.done:
		return hRows, !cmd.NoMoveCursor
	default:
		m.mu.Lock()
		img.failed = true
		m.mu.Unlock()
	}

	moveCursor = !cmd.NoMoveCursor
	return hRows, moveCursor
}

func (m *imageManager) saveAsset(id uint32, asset transmittedAsset) {
	if id == 0 {
		return
	}
	m.mu.Lock()
	if m.transmitted == nil {
		m.mu.Unlock()
		return
	}
	if len(m.transmitted) >= maxTransmittedKeep {
		for k := range m.transmitted {
			delete(m.transmitted, k)
			break
		}
	}
	m.transmitted[id] = asset
	m.mu.Unlock()
}

func (m *imageManager) getAsset(id uint32) (transmittedAsset, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	a, ok := m.transmitted[id]
	return a, ok
}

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

func decodeBase64Payload(b64 []byte) ([]byte, error) {
	clean := bytes.Map(func(r rune) rune {
		if r == '\n' || r == '\r' || r == ' ' {
			return -1
		}
		return r
	}, b64)
	out := make([]byte, base64.StdEncoding.DecodedLen(len(clean)))
	n, err := base64.StdEncoding.Decode(out, clean)
	if err != nil {
		return nil, err
	}
	return out[:n], nil
}

func decompressZlib(data []byte) ([]byte, error) {
	r, err := zlib.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	defer r.Close()
	out, err := io.ReadAll(io.LimitReader(r, maxImagePayloadBytes+1))
	if err != nil {
		return nil, err
	}
	if len(out) > maxImagePayloadBytes {
		return nil, fmt.Errorf("zlib payload exceeded limit")
	}
	return out, nil
}

func effectiveCropDims(cmd imageCommand, srcW, srcH int) (int, int, bool) {
	if srcW <= 0 || srcH <= 0 {
		return 0, 0, false
	}
	if cmd.Protocol != protoKitty || (cmd.CropX == 0 && cmd.CropY == 0 && cmd.CropW == 0 && cmd.CropH == 0) {
		return srcW, srcH, true
	}
	cx := clampInt(cmd.CropX, 0, srcW)
	cy := clampInt(cmd.CropY, 0, srcH)
	cw := cmd.CropW
	if cw <= 0 || cx+cw > srcW {
		cw = srcW - cx
	}
	ch := cmd.CropH
	if ch <= 0 || cy+ch > srcH {
		ch = srcH - cy
	}
	if cw <= 0 || ch <= 0 {
		return 0, 0, false
	}
	return cw, ch, true
}

func probeImageDimensions(raw []byte, cmd imageCommand) (int, int, bool) {
	if cmd.Protocol == protoKitty && (cmd.Format == 32 || cmd.Format == 24) {
		if cmd.SrcWidth <= 0 || cmd.SrcHeight <= 0 || cmd.SrcWidth > 16384 || cmd.SrcHeight > 16384 {
			return 0, 0, false
		}
		bpp := 4
		if cmd.Format == 24 {
			bpp = 3
		}
		if len(raw) < cmd.SrcWidth*cmd.SrcHeight*bpp {
			return 0, 0, false
		}
		return cmd.SrcWidth, cmd.SrcHeight, true
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 {
		return 0, 0, false
	}
	return cfg.Width, cfg.Height, true
}

func computePlacementGrid(cmd imageCommand, srcW, srcH, termCols, termRows, cellW, cellH int) (int, int) {
	if cellW <= 0 {
		cellW = 10
	}
	if cellH <= 0 {
		cellH = 20
	}

	wCols := cmd.Cols
	hRows := cmd.Rows

	if cmd.Protocol == protoITerm2 {
		wCols = parseITermDimension(cmd.WidthSpec, termCols, cellW)
		hRows = parseITermDimension(cmd.HeightSpec, termRows, cellH)
	}

	aspect := float64(srcW) / float64(srcH)

	switch {
	case wCols > 0 && hRows > 0:
		if cmd.Protocol == protoITerm2 && cmd.PreserveAspectRatio {
			boxPxW := float64(wCols * cellW)
			boxPxH := float64(hRows * cellH)
			boxAspect := boxPxW / boxPxH
			if boxAspect > aspect {
				pxW := boxPxH * aspect
				wCols = clampInt(int(math.Ceil(pxW/float64(cellW))), 1, wCols)
			} else if boxAspect < aspect {
				pxH := boxPxW / aspect
				hRows = clampInt(int(math.Ceil(pxH/float64(cellH))), 1, hRows)
			}
		}
	case wCols > 0:
		pxW := float64(wCols * cellW)
		pxH := pxW / aspect
		hRows = int(math.Ceil(pxH / float64(cellH)))
	case hRows > 0:
		pxH := float64(hRows * cellH)
		pxW := pxH * aspect
		wCols = int(math.Ceil(pxW / float64(cellW)))
	default:
		wCols = int(math.Ceil(float64(srcW) / float64(cellW)))
		hRows = int(math.Ceil(float64(srcH) / float64(cellH)))
	}

	maxCols := termCols
	if maxCols < 1 {
		maxCols = 1
	}
	maxRows := termRows - 1
	if maxRows < 1 {
		maxRows = 1
	}

	if wCols > maxCols {
		scale := float64(maxCols) / float64(wCols)
		wCols = maxCols
		if cmd.PreserveAspectRatio || cmd.Protocol == protoKitty {
			hRows = int(math.Max(1, math.Round(float64(hRows)*scale)))
		}
	}
	hasExplicitHeight := (cmd.HeightSpec != "" && !strings.EqualFold(strings.TrimSpace(cmd.HeightSpec), "auto")) || cmd.Rows > 0
	if hRows > maxRows && !hasExplicitHeight {
		scale := float64(maxRows) / float64(hRows)
		hRows = maxRows
		if cmd.PreserveAspectRatio || cmd.Protocol == protoKitty {
			wCols = int(math.Max(1, math.Round(float64(wCols)*scale)))
		}
	}

	return wCols, hRows
}

func parseITermDimension(spec string, termCells, cellPx int) int {
	spec = strings.TrimSpace(strings.ToLower(spec))
	if spec == "" || spec == "auto" {
		return 0
	}
	if strings.HasSuffix(spec, "px") {
		val, err := strconv.Atoi(strings.TrimSuffix(spec, "px"))
		if err != nil || val <= 0 {
			return 0
		}
		return int(math.Ceil(float64(val) / float64(cellPx)))
	}
	if strings.HasSuffix(spec, "%") {
		val, err := strconv.Atoi(strings.TrimSuffix(spec, "%"))
		if err != nil || val <= 0 {
			return 0
		}
		return int(math.Ceil(float64(termCells) * float64(val) / 100.0))
	}
	val, err := strconv.Atoi(spec)
	if err != nil || val <= 0 {
		return 0
	}
	return val
}

func computeCacheKey(raw []byte, cropX, cropY, cropW, cropH, targetW, targetH int) uint64 {
	h := fnv.New64a()
	var dimBuf [24]byte
	binary.LittleEndian.PutUint32(dimBuf[0:4], uint32(cropX))
	binary.LittleEndian.PutUint32(dimBuf[4:8], uint32(cropY))
	binary.LittleEndian.PutUint32(dimBuf[8:12], uint32(cropW))
	binary.LittleEndian.PutUint32(dimBuf[12:16], uint32(cropH))
	binary.LittleEndian.PutUint32(dimBuf[16:20], uint32(targetW))
	binary.LittleEndian.PutUint32(dimBuf[20:24], uint32(targetH))
	h.Write(dimBuf[:])
	h.Write(raw)
	sum := h.Sum64()
	if sum == 0 {
		return 1
	}
	return sum
}

func processDecodeJob(job decodeJob) decodedResult {
	var nrgba *image.NRGBA

	if job.format == 32 && job.srcW > 0 && job.srcH > 0 {
		expected := job.srcW * job.srcH * 4
		if len(job.raw) < expected {
			return decodedResult{placementID: job.placementID, ok: false}
		}
		nrgba = &image.NRGBA{
			Pix:    job.raw[:expected],
			Stride: job.srcW * 4,
			Rect:   image.Rect(0, 0, job.srcW, job.srcH),
		}
	} else if job.format == 24 && job.srcW > 0 && job.srcH > 0 {
		expected := job.srcW * job.srcH * 3
		if len(job.raw) < expected {
			return decodedResult{placementID: job.placementID, ok: false}
		}
		pix := make([]byte, job.srcW*job.srcH*4)
		for i, j := 0, 0; i < expected; i, j = i+3, j+4 {
			pix[j] = job.raw[i]
			pix[j+1] = job.raw[i+1]
			pix[j+2] = job.raw[i+2]
			pix[j+3] = 255
		}
		nrgba = &image.NRGBA{
			Pix:    pix,
			Stride: job.srcW * 4,
			Rect:   image.Rect(0, 0, job.srcW, job.srcH),
		}
	} else if isGIF(job.raw) {
		if res, handled := decodeAnimatedGIF(job); handled {
			return res
		}
		img, _, err := image.Decode(bytes.NewReader(job.raw))
		if err != nil {
			return decodedResult{placementID: job.placementID, ok: false}
		}
		nrgba = imageToNRGBA(img)
		if nrgba == nil {
			return decodedResult{placementID: job.placementID, ok: false}
		}
	} else {
		img, _, err := image.Decode(bytes.NewReader(job.raw))
		if err != nil {
			return decodedResult{placementID: job.placementID, ok: false}
		}
		nrgba = imageToNRGBA(img)
		if nrgba == nil {
			return decodedResult{placementID: job.placementID, ok: false}
		}
	}

	outPixels, outW, outH, ok := cropAndScaleNRGBA(nrgba, job)
	if !ok {
		return decodedResult{placementID: job.placementID, ok: false}
	}

	return decodedResult{
		placementID: job.placementID,
		cacheKey:    computeCacheKey(job.raw, job.cropX, job.cropY, job.cropW, job.cropH, outW, outH),
		pixelW:      outW,
		pixelH:      outH,
		pixels:      outPixels,
		ok:          true,
	}
}

func isGIF(raw []byte) bool {
	return bytes.HasPrefix(raw, []byte("GIF87a")) || bytes.HasPrefix(raw, []byte("GIF89a"))
}

func imageToNRGBA(img image.Image) *image.NRGBA {
	bounds := img.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	if w <= 0 || h <= 0 {
		return nil
	}
	if existing, ok := img.(*image.NRGBA); ok && bounds.Min.X == 0 && bounds.Min.Y == 0 && existing.Stride == w*4 {
		return existing
	}
	nrgba := image.NewNRGBA(image.Rect(0, 0, w, h))
	draw.Draw(nrgba, nrgba.Bounds(), img, bounds.Min, draw.Src)
	return nrgba
}

func cropAndScaleNRGBA(nrgba *image.NRGBA, job decodeJob) ([]byte, int, int, bool) {
	srcW := nrgba.Rect.Dx()
	srcH := nrgba.Rect.Dy()

	if job.cropX > 0 || job.cropY > 0 || job.cropW > 0 || job.cropH > 0 {
		cx := clampInt(job.cropX, 0, srcW)
		cy := clampInt(job.cropY, 0, srcH)
		cw := job.cropW
		if cw <= 0 || cx+cw > srcW {
			cw = srcW - cx
		}
		ch := job.cropH
		if ch <= 0 || cy+ch > srcH {
			ch = srcH - cy
		}
		if cw <= 0 || ch <= 0 {
			return nil, 0, 0, false
		}
		cropped := image.NewNRGBA(image.Rect(0, 0, cw, ch))
		draw.Draw(cropped, cropped.Bounds(), nrgba, image.Pt(cx, cy), draw.Src)
		nrgba = cropped
		srcW = cw
		srcH = ch
	}

	if job.targetW > 0 && job.targetH > 0 && (srcW > job.targetW || srcH > job.targetH) {
		return downscaleBilinearNRGBA(nrgba, job.targetW, job.targetH), job.targetW, job.targetH, true
	}
	return nrgba.Pix, srcW, srcH, true
}

func decodeAnimatedGIF(job decodeJob) (decodedResult, bool) {
	g, err := gif.DecodeAll(bytes.NewReader(job.raw))
	if err != nil {
		return decodedResult{placementID: job.placementID, ok: false}, true
	}
	if len(g.Image) <= 1 {
		return decodedResult{}, false
	}

	canvasW, canvasH := g.Config.Width, g.Config.Height
	if canvasW <= 0 || canvasH <= 0 {
		b := g.Image[0].Bounds()
		canvasW, canvasH = b.Dx(), b.Dy()
	}
	if canvasW <= 0 || canvasH <= 0 {
		return decodedResult{placementID: job.placementID, ok: false}, true
	}

	frameCount := len(g.Image)
	if frameCount > maxGIFFrames {
		frameCount = maxGIFFrames
	}

	canvas := image.NewNRGBA(image.Rect(0, 0, canvasW, canvasH))
	frames := make([]gifFrame, 0, frameCount)
	var outW, outH int

	for i := 0; i < frameCount; i++ {
		frameImg := g.Image[i]
		frameRect := frameImg.Bounds()
		var disposal byte
		if i < len(g.Disposal) {
			disposal = g.Disposal[i]
		}

		var prevPix []byte
		if disposal == gif.DisposalPrevious {
			prevPix = make([]byte, len(canvas.Pix))
			copy(prevPix, canvas.Pix)
		}

		draw.Draw(canvas, frameRect, frameImg, frameRect.Min, draw.Over)

		pixels, w, h, ok := cropAndScaleNRGBA(canvas, job)
		if !ok {
			return decodedResult{placementID: job.placementID, ok: false}, true
		}
		outW, outH = w, h

		// Ensure each frame owns its own pixel buffer when not downscaled.
		if len(pixels) == len(canvas.Pix) && &pixels[0] == &canvas.Pix[0] {
			owned := make([]byte, len(pixels))
			copy(owned, pixels)
			pixels = owned
		}

		d := 0
		if i < len(g.Delay) {
			d = g.Delay[i]
		}
		var delay time.Duration
		switch {
		case d <= 0:
			delay = 100 * time.Millisecond
		case d == 1:
			delay = 20 * time.Millisecond
		default:
			delay = time.Duration(d) * 10 * time.Millisecond
		}

		frames = append(frames, gifFrame{
			pixels: pixels,
			delay:  delay,
		})

		switch disposal {
		case gif.DisposalBackground:
			draw.Draw(canvas, frameRect, image.Transparent, image.Point{}, draw.Src)
		case gif.DisposalPrevious:
			copy(canvas.Pix, prevPix)
		}
	}

	return decodedResult{
		placementID: job.placementID,
		pixelW:      outW,
		pixelH:      outH,
		frames:      frames,
		loopCount:   g.LoopCount,
		ok:          true,
	}, true
}

func downscaleBilinearNRGBA(src *image.NRGBA, dstW, dstH int) []byte {
	srcW := src.Rect.Dx()
	srcH := src.Rect.Dy()
	dst := make([]byte, dstW*dstH*4)

	xRatio := float64(srcW-1) / float64(maxInt(dstW-1, 1))
	yRatio := float64(srcH-1) / float64(maxInt(dstH-1, 1))

	for dy := 0; dy < dstH; dy++ {
		sy := float64(dy) * yRatio
		y0 := int(sy)
		y1 := minInt(y0+1, srcH-1)
		wy := sy - float64(y0)
		wy0 := 1.0 - wy

		row0 := y0 * src.Stride
		row1 := y1 * src.Stride
		dstRow := dy * dstW * 4

		for dx := 0; dx < dstW; dx++ {
			sx := float64(dx) * xRatio
			x0 := int(sx)
			x1 := minInt(x0+1, srcW-1)
			wx := sx - float64(x0)
			wx0 := 1.0 - wx

			w00 := wx0 * wy0
			w10 := wx * wy0
			w01 := wx0 * wy
			w11 := wx * wy

			i00 := row0 + x0*4
			i10 := row0 + x1*4
			i01 := row1 + x0*4
			i11 := row1 + x1*4
			di := dstRow + dx*4

			for c := 0; c < 4; c++ {
				v := float64(src.Pix[i00+c])*w00 +
					float64(src.Pix[i10+c])*w10 +
					float64(src.Pix[i01+c])*w01 +
					float64(src.Pix[i11+c])*w11
				dst[di+c] = uint8(v + 0.5)
			}
		}
	}
	return dst
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
