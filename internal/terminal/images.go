package terminal

import (
	"gemtty/internal/render"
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
