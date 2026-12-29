package gfx

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/Geraldoaf/flange/bindings/go"
)

//go:embed spv/*.spv
var embeddedSPV embed.FS

const (
	uniformLocOpacity      int32 = 1
	uniformLocPasswordMode int32 = 2
	uniformLocCursor       int32 = 3
	uniformLocPrevCursor   int32 = 4
	uniformLocCursorTime   int32 = 5
	uniformLocMouse        int32 = 6
	uniformLocTime         int32 = 7
	uniformLocResolution   int32 = 8
)

type shaderEntry struct {
	spv      []byte
	uniforms flange.PostUniforms
}

var (
	reVersionLine = regexp.MustCompile(`(?m)^\s*#version\s+.*$`)
	reInDecl      = regexp.MustCompile(`(?m)^\s*in\s+vec[24]\s+(fragTexCoord|fragColor)\s*;(?:\s*//.*)?$`)
	reOutDecl     = regexp.MustCompile(`(?m)^\s*out\s+vec4\s+finalColor\s*;(?:\s*//.*)?$`)
	reUniformLine = regexp.MustCompile(`(?m)^\s*uniform\s+(sampler2D|vec[234]|float|int|bool)\s+([A-Za-z_][A-Za-z0-9_]*)\s*(=\s*[^;]+)?;\s*(?://.*)?$`)
	reMainFunc    = regexp.MustCompile(`\bvoid\s+main\s*\(\s*(?:void)?\s*\)`)
)

// translateGLSL330ToVulkan450 adapts a GemTty fragment shader (#version 330)
// to libflange's Vulkan 1.3 post-processing fragment shader interface.
func translateGLSL330ToVulkan450(fsCode string) string {
	body := reVersionLine.ReplaceAllString(fsCode, "")
	body = reInDecl.ReplaceAllString(body, "")
	body = reOutDecl.ReplaceAllString(body, "")

	var extraConsts strings.Builder
	body = reUniformLine.ReplaceAllStringFunc(body, func(line string) string {
		m := reUniformLine.FindStringSubmatch(line)
		if len(m) < 3 {
			return line
		}
		typ, name := m[1], m[2]
		switch name {
		case "texture0", "colDiffuse", "u_resolution", "u_time",
			"u_opacity", "u_password_mode", "u_cursor_time",
			"u_cursor", "u_prev_cursor", "u_mouse":
			return ""
		default:
			switch typ {
			case "float":
				extraConsts.WriteString(fmt.Sprintf("const float %s = 1.0;\n", name))
			case "int":
				extraConsts.WriteString(fmt.Sprintf("const int %s = 0;\n", name))
			case "bool":
				extraConsts.WriteString(fmt.Sprintf("const bool %s = false;\n", name))
			case "vec2":
				extraConsts.WriteString(fmt.Sprintf("const vec2 %s = vec2(0.0);\n", name))
			case "vec3":
				extraConsts.WriteString(fmt.Sprintf("const vec3 %s = vec3(0.0);\n", name))
			case "vec4":
				extraConsts.WriteString(fmt.Sprintf("const vec4 %s = vec4(0.0);\n", name))
			default:
				return line
			}
			return ""
		}
	})

	wrapped := false
	if reMainFunc.MatchString(body) {
		body = reMainFunc.ReplaceAllString(body, "void _gemtty_user_main()")
		wrapped = true
	}

	header := `#version 450
layout(location = 0) in vec2 v_uv;
layout(location = 0) out vec4 finalColor;
layout(set = 0, binding = 0) uniform sampler2D texture0;
layout(push_constant) uniform PostPushConstants {
    vec2 viewport_size;
    float time_sec;
    float opacity;
    vec4 cursor;
    vec4 prev_cursor;
    vec4 mouse;
    vec4 area_bounds;
    float cursor_time;
    float password_mode;
    float area_active;
    float _pad;
} pc;
#define fragTexCoord v_uv
const vec4 fragColor = vec4(1.0);
const vec4 colDiffuse = vec4(1.0);
#define u_resolution pc.viewport_size
#define u_time pc.time_sec
#define u_opacity pc.opacity
#define u_password_mode pc.password_mode
#define u_cursor vec4(pc.cursor.x, pc.viewport_size.y - pc.cursor.y - pc.cursor.w, pc.cursor.z, pc.cursor.w)
#define u_prev_cursor vec4(pc.prev_cursor.x, pc.viewport_size.y - pc.prev_cursor.y - pc.prev_cursor.w, pc.prev_cursor.z, pc.prev_cursor.w)
#define u_cursor_time pc.cursor_time
#define u_mouse vec2(pc.mouse.x, pc.viewport_size.y - pc.mouse.y)
`
	footer := ""
	if wrapped {
		footer = `
void main() {
    if (pc.area_active > 0.5) {
        vec2 px = v_uv * pc.viewport_size;
        if (px.x < pc.area_bounds.x || px.x > pc.area_bounds.x + pc.area_bounds.z ||
            px.y < pc.area_bounds.y || px.y > pc.area_bounds.y + pc.area_bounds.w) {
            finalColor = texture(texture0, v_uv);
            return;
        }
    }
    _gemtty_user_main();
}
`
	}
	return header + extraConsts.String() + body + footer
}

func shaderSPVKey(translatedGLSL string) string {
	sum := sha256.Sum256([]byte(translatedGLSL))
	return hex.EncodeToString(sum[:8])
}

func lookupEmbeddedSPV(translatedGLSL string) ([]byte, bool) {
	data, err := embeddedSPV.ReadFile("spv/" + shaderSPVKey(translatedGLSL) + ".spv")
	if err != nil || len(data) == 0 {
		return nil, false
	}
	return data, true
}

// compileFragmentGLSLToSPV resolves precompiled embedded SPIR-V for built-in
// shaders, falling back to glslc for custom user shaders.
func compileFragmentGLSLToSPV(fsCode string) ([]byte, error) {
	src := translateGLSL330ToVulkan450(fsCode)
	if spv, ok := lookupEmbeddedSPV(src); ok {
		return spv, nil
	}
	return compileTranslatedGLSLToSPV(src)
}

func compileTranslatedGLSLToSPV(src string) ([]byte, error) {
	if _, err := exec.LookPath("glslc"); err != nil {
		return nil, fmt.Errorf("glslc not found in PATH")
	}

	tmpDir, err := os.MkdirTemp("", "gemtty-spv-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmpDir)

	inPath := filepath.Join(tmpDir, "post.frag")
	outPath := filepath.Join(tmpDir, "post.frag.spv")
	if err := os.WriteFile(inPath, []byte(src), 0o600); err != nil {
		return nil, err
	}

	cmd := exec.Command("glslc", "-fshader-stage=frag", "--target-env=vulkan1.3", "-O", inPath, "-o", outPath)
	if out, err := cmd.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("glslc failed: %s", strings.TrimSpace(string(out)))
	}
	return os.ReadFile(outPath)
}

func LoadShaderFromMemory(_, fsCode string) Shader {
	if strings.TrimSpace(fsCode) == "" {
		return Shader{}
	}
	spv, err := compileFragmentGLSLToSPV(fsCode)
	if err != nil || len(spv) == 0 {
		return Shader{}
	}
	id := g.nextShaderID
	if id == 0 {
		id = 1
		g.nextShaderID = 2
	} else {
		g.nextShaderID++
	}
	if g.shaders == nil {
		g.shaders = make(map[uint32]shaderEntry)
	}
	g.shaders[id] = shaderEntry{
		spv: spv,
		uniforms: flange.PostUniforms{
			Opacity: 1.0,
		},
	}
	return Shader{ID: id}
}

var activeShaderChain []uint32

func UnloadShader(s Shader) {
	if s.ID == 0 {
		return
	}
	delete(g.shaders, s.ID)
	inChain := false
	for _, id := range activeShaderChain {
		if id == s.ID {
			inChain = true
			break
		}
	}
	if g.activeShaderID == s.ID || inChain {
		g.activeShaderID = 0
		activeShaderChain = nil
		if g.ctx != nil {
			g.ctx.PostClearShader()
		}
	}
}

func IsShaderValid(s Shader) bool {
	return s.ID != 0
}

func GetShaderLocation(s Shader, name string) int32 {
	if s.ID == 0 {
		return -1
	}
	switch name {
	case "u_opacity":
		return uniformLocOpacity
	case "u_password_mode":
		return uniformLocPasswordMode
	case "u_cursor":
		return uniformLocCursor
	case "u_prev_cursor":
		return uniformLocPrevCursor
	case "u_cursor_time":
		return uniformLocCursorTime
	case "u_mouse":
		return uniformLocMouse
	case "u_time":
		return uniformLocTime
	case "u_resolution":
		return uniformLocResolution
	default:
		return -1
	}
}

func SetShaderValue(s Shader, loc int32, value []float32, _ ShaderUniformDataType) {
	if s.ID == 0 || loc < 0 || len(value) == 0 {
		return
	}
	se, ok := g.shaders[s.ID]
	if !ok {
		return
	}
	scale := currentDisplayScale()
	switch loc {
	case uniformLocOpacity:
		se.uniforms.Opacity = value[0]
	case uniformLocPasswordMode:
		se.uniforms.PasswordMode = value[0]
	case uniformLocCursorTime:
		se.uniforms.CursorTime = value[0]
	case uniformLocCursor:
		for i := 0; i < 4 && i < len(value); i++ {
			se.uniforms.Cursor[i] = value[i] * scale
		}
	case uniformLocPrevCursor:
		for i := 0; i < 4 && i < len(value); i++ {
			se.uniforms.PrevCursor[i] = value[i] * scale
		}
	case uniformLocMouse:
		for i := 0; i < 4 && i < len(value); i++ {
			se.uniforms.Mouse[i] = value[i] * scale
		}
	default:
		return
	}
	g.shaders[s.ID] = se
	if g.activeShaderID == s.ID && g.ctx != nil {
		_ = g.ctx.PostSetUniforms(se.uniforms)
	}
}

// SetShaderAreaBounds restricts post-processing output for s to the given pixel rectangle.
func SetShaderAreaBounds(s Shader, bounds Rectangle) {
	if s.ID == 0 {
		return
	}
	se, ok := g.shaders[s.ID]
	if !ok {
		return
	}
	se.uniforms.AreaBounds = flange.Rect{
		X: bounds.X,
		Y: bounds.Y,
		W: bounds.Width,
		H: bounds.Height,
	}
	g.shaders[s.ID] = se
	if g.activeShaderID == s.ID && g.ctx != nil {
		_ = g.ctx.PostSetUniforms(se.uniforms)
	}
}

func BeginShaderMode(s Shader) {
	if s.ID == 0 || g.ctx == nil {
		return
	}
	se, ok := g.shaders[s.ID]
	if !ok {
		return
	}
	changed := g.activeShaderID != s.ID || len(activeShaderChain) > 0
	if changed {
		if err := g.ctx.PostSetShaderSPV(se.spv); err == nil {
			g.activeShaderID = s.ID
			activeShaderChain = nil
		}
	}
	if g.activeShaderID == s.ID {
		_ = g.ctx.PostSetUniforms(se.uniforms)
	}
	if changed {
		RequestRedraw()
	}
}

// SetShaderChain activates a multi-pass post-processing shader chain in sequence.
func SetShaderChain(shaders []Shader) {
	if g.ctx == nil {
		return
	}
	if len(shaders) == 0 {
		if len(activeShaderChain) > 0 || g.activeShaderID != 0 {
			g.ctx.PostClearShader()
			g.activeShaderID = 0
			activeShaderChain = nil
		}
		return
	}
	if len(shaders) == 1 {
		BeginShaderMode(shaders[0])
		return
	}

	ids := make([]uint32, 0, len(shaders))
	spvs := make([][]byte, 0, len(shaders))
	var uniforms flange.PostUniforms
	for _, s := range shaders {
		if s.ID == 0 {
			continue
		}
		se, ok := g.shaders[s.ID]
		if !ok {
			continue
		}
		ids = append(ids, s.ID)
		spvs = append(spvs, se.spv)
		uniforms = se.uniforms
	}
	if len(spvs) == 0 {
		return
	}

	changed := len(ids) != len(activeShaderChain)
	if !changed {
		for i := range ids {
			if ids[i] != activeShaderChain[i] {
				changed = true
				break
			}
		}
	}
	if changed {
		if err := g.ctx.PostSetShadersSPV(spvs); err == nil {
			g.activeShaderID = 0
			activeShaderChain = ids
		}
	}
	_ = g.ctx.PostSetUniforms(uniforms)
	if changed {
		RequestRedraw()
	}
}

func EndShaderMode() {}

var (
	postEffects     = make(map[uint32]flange.Handle)
	nextPostEffect  uint32 = 1
)

// CreatePostEffectFromShader compiles/registers a standalone flange post-effect
// handle from an already loaded Shader, suitable for BeginPostRegionWithEffect.
func CreatePostEffectFromShader(s Shader) uint32 {
	if g.ctx == nil || s.ID == 0 {
		return 0
	}
	se, ok := g.shaders[s.ID]
	if !ok || len(se.spv) == 0 {
		return 0
	}
	h, err := g.ctx.CreatePostEffectSPV(se.spv)
	if err != nil {
		return 0
	}
	id := nextPostEffect
	nextPostEffect++
	postEffects[id] = h
	return id
}

// DestroyPostEffect releases a standalone post-effect handle created with CreatePostEffectFromShader.
func DestroyPostEffect(id uint32) {
	if g.ctx == nil || id == 0 {
		return
	}
	if h, ok := postEffects[id]; ok {
		g.ctx.DestroyPostEffect(h)
		delete(postEffects, id)
	}
}
