package gfx

// Color represents an RGBA8 straight-alpha color.
type Color struct {
	R, G, B, A uint8
}

// Rectangle represents an axis-aligned 2D rectangle.
type Rectangle struct {
	X, Y, Width, Height float32
}

// Vector2 represents a 2D floating-point vector.
type Vector2 struct {
	X, Y float32
}

// Texture2D represents a GPU texture handle managed by libflange.
type Texture2D struct {
	ID      uint32
	Width   int32
	Height  int32
	Mipmaps int32
	Format  int32
}

// Font represents a loaded font face handle managed by libflange.
type Font struct {
	BaseSize     int32
	GlyphCount   int32
	GlyphPadding int32
	Texture      Texture2D
}

// Image holds CPU-side RGBA8 pixel data prior to GPU upload.
type Image struct {
	Data    []byte
	Width   int32
	Height  int32
	Mipmaps int32
	Format  int32
}

// Shader represents an optional post-processing shader handle.
type Shader struct {
	ID uint32
}

// RenderTexture2D represents an offscreen render target stub for compatibility.
type RenderTexture2D struct {
	ID      uint32
	Texture Texture2D
}

// ShaderUniformDataType mirrors raylib shader uniform types.
type ShaderUniformDataType int32

const (
	ShaderUniformFloat ShaderUniformDataType = iota
	ShaderUniformVec2
	ShaderUniformVec3
	ShaderUniformVec4
	ShaderUniformInt
)

// Pixel formats & texture filter constants.
const (
	UncompressedR8g8b8a8 int32 = 7
	FilterBilinear       int32 = 1
)

// Window configuration flags.
const (
	FlagWindowResizable   uint32 = 1 << 0
	FlagWindowTransparent uint32 = 1 << 1
	FlagWindowUndecorated uint32 = 1 << 2
	FlagPreferDiscreteGPU uint32 = 1 << 3
)

// Blend mode constants (compatibility).
const (
	BlendCustom         int32 = 6
	BlendCustomSeparate int32 = 7
)

// Mouse buttons.
const (
	MouseLeftButton   int32 = 0
	MouseRightButton  int32 = 1
	MouseMiddleButton int32 = 2
)

// Predefined colors matching raylib.
var (
	White     = Color{255, 255, 255, 255}
	RayWhite  = Color{245, 245, 245, 255}
	LightGray = Color{200, 200, 200, 255}
	Gray      = Color{130, 130, 130, 255}
	Blank     = Color{0, 0, 0, 0}
)

func NewColor(r, g, b, a uint8) Color {
	return Color{R: r, G: g, B: b, A: a}
}

func ColorAlpha(c Color, alpha float32) Color {
	if alpha < 0 {
		alpha = 0
	}
	if alpha > 1 {
		alpha = 1
	}
	c.A = uint8(alpha * 255.0)
	return c
}

func NewRectangle(x, y, width, height float32) Rectangle {
	return Rectangle{X: x, Y: y, Width: width, Height: height}
}

func NewVector2(x, y float32) Vector2 {
	return Vector2{X: x, Y: y}
}

func CheckCollisionPointRec(p Vector2, r Rectangle) bool {
	return p.X >= r.X && p.X <= r.X+r.Width &&
		p.Y >= r.Y && p.Y <= r.Y+r.Height
}
