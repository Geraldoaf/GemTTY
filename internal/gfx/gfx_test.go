package gfx

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"
)

func TestEnsureGlyphScratchSizing(t *testing.T) {
	g.glyphScratch = nil

	s1 := ensureGlyphScratch(10)
	if len(s1) != 512 {
		t.Fatalf("expected minimum scratch size 512, got %d", len(s1))
	}

	longText := strings.Repeat("a", 1200)
	s2 := ensureGlyphScratch(len(longText))
	if len(s2) != 1200 {
		t.Fatalf("expected scratch size 1200 for >512-char text, got %d", len(s2))
	}
	if cap(g.glyphScratch) < 1200 {
		t.Fatalf("expected backing slice cap >= 1200, got %d", cap(g.glyphScratch))
	}

	// Subsequent smaller request should reuse backing slice without shrinking cap.
	s3 := ensureGlyphScratch(600)
	if len(s3) != 600 {
		t.Fatalf("expected scratch slice len 600, got %d", len(s3))
	}
	if cap(g.glyphScratch) < 1200 {
		t.Fatalf("expected backing slice cap to remain >= 1200, got %d", cap(g.glyphScratch))
	}
}

func TestDrawTextExLongLineNilCtxSafe(t *testing.T) {
	// Ensures DrawTextEx with >512 chars does not panic when headless (g.ctx == nil).
	longLine := strings.Repeat("X", 2048)
	DrawTextEx(Font{BaseSize: 16}, longLine, Vector2{X: 0, Y: 0}, 16, 0, White)
}

func TestLoadImageFromMemoryPNG(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 2, 2))
	src.SetNRGBA(0, 0, color.NRGBA{R: 255, G: 0, B: 0, A: 255})
	src.SetNRGBA(1, 0, color.NRGBA{R: 0, G: 255, B: 0, A: 255})
	src.SetNRGBA(0, 1, color.NRGBA{R: 0, G: 0, B: 255, A: 255})
	src.SetNRGBA(1, 1, color.NRGBA{R: 10, G: 20, B: 30, A: 128})

	var buf bytes.Buffer
	if err := png.Encode(&buf, src); err != nil {
		t.Fatalf("png.Encode failed: %v", err)
	}
	data := buf.Bytes()

	img := LoadImageFromMemory(".png", data, int32(len(data)))
	if img == nil {
		t.Fatal("expected non-nil Image")
	}
	if img.Width != 2 || img.Height != 2 {
		t.Fatalf("expected 2x2 image, got %dx%d", img.Width, img.Height)
	}
	if img.Format != UncompressedR8g8b8a8 {
		t.Fatalf("expected format %d, got %d", UncompressedR8g8b8a8, img.Format)
	}
	if len(img.Data) != 2*2*4 {
		t.Fatalf("expected 16 RGBA8 bytes, got %d", len(img.Data))
	}
	// Top-left pixel should be opaque red (255, 0, 0, 255).
	if img.Data[0] != 255 || img.Data[1] != 0 || img.Data[2] != 0 || img.Data[3] != 255 {
		t.Fatalf("unexpected top-left pixel: %v", img.Data[:4])
	}
	// Top-right pixel should be opaque green (0, 255, 0, 255).
	if img.Data[4] != 0 || img.Data[5] != 255 || img.Data[6] != 0 || img.Data[7] != 255 {
		t.Fatalf("unexpected top-right pixel: %v", img.Data[4:8])
	}

	UnloadImage(img)
	if img.Data != nil {
		t.Fatal("expected UnloadImage to clear img.Data")
	}
}

func TestLoadImageFromMemoryInvalid(t *testing.T) {
	if img := LoadImageFromMemory(".png", nil, 0); img == nil || len(img.Data) != 0 {
		t.Fatal("expected empty image for nil data")
	}
	if img := LoadImageFromMemory(".jpg", []byte("not-a-png"), 9); img == nil || len(img.Data) != 0 {
		t.Fatal("expected empty image for unsupported fileType")
	}
	if img := LoadImageFromMemory(".png", []byte("corrupt"), 7); img == nil || len(img.Data) != 0 {
		t.Fatal("expected empty image for corrupt PNG bytes")
	}
}

func TestUpdateTextureHeadlessSafe(t *testing.T) {
	// Should not panic when ctx is nil or texture is unknown.
	UpdateTexture(Texture2D{ID: 0}, []byte{1, 2, 3, 4})
	UpdateTexture(Texture2D{ID: 999, Width: 2, Height: 2}, make([]byte, 16))
	UpdateTexture(Texture2D{ID: 999, Width: 2, Height: 2}, nil)
}

func TestSetTargetFPS(t *testing.T) {
	SetTargetFPS(120)
	if g.targetFPS != 120 {
		t.Fatalf("expected targetFPS 120, got %d", g.targetFPS)
	}
	SetTargetFPS(-5)
	if g.targetFPS != 0 {
		t.Fatalf("expected negative targetFPS clamped to 0, got %d", g.targetFPS)
	}
}
