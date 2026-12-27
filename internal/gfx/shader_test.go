package gfx

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGenerateBuiltinSPV(t *testing.T) {
	if os.Getenv("GEMTTY_GEN_SPV") == "" {
		t.Skip("set GEMTTY_GEN_SPV=1 to regenerate internal/gfx/spv/*.spv")
	}
	matches, err := filepath.Glob(filepath.Join("..", "..", "shaders", "*.fs"))
	if err != nil || len(matches) == 0 {
		t.Fatalf("glob shaders: %v (count=%d)", err, len(matches))
	}
	if err := os.MkdirAll("spv", 0o755); err != nil {
		t.Fatalf("mkdir spv: %v", err)
	}
	for _, path := range matches {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read %s: %v", path, err)
		}
		src := translateGLSL330ToVulkan450(string(data))
		spv, err := compileTranslatedGLSLToSPV(src)
		if err != nil {
			t.Fatalf("compile %s: %v", filepath.Base(path), err)
		}
		outPath := filepath.Join("spv", shaderSPVKey(src)+".spv")
		if err := os.WriteFile(outPath, spv, 0o644); err != nil {
			t.Fatalf("write %s: %v", outPath, err)
		}
	}
}

func TestBuiltinShadersLoadFromEmbeddedSPVWithoutGLSLC(t *testing.T) {
	t.Setenv("PATH", "")

	matches, err := filepath.Glob(filepath.Join("..", "..", "shaders", "*.fs"))
	if err != nil || len(matches) == 0 {
		t.Fatalf("glob shaders: %v (count=%d)", err, len(matches))
	}
	for _, path := range matches {
		name := filepath.Base(path)
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		spv, err := compileFragmentGLSLToSPV(string(data))
		if err != nil {
			t.Fatalf("embedded SPV load failed for %s without glslc: %v", name, err)
		}
		if len(spv) < 20 || len(spv)%4 != 0 {
			t.Fatalf("invalid SPIR-V output for %s: %d bytes", name, len(spv))
		}
	}
}

func TestShaderUniformsAndAreaBounds(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "shaders", "crt.fs"))
	if err != nil {
		t.Fatalf("read crt.fs: %v", err)
	}
	s := LoadShaderFromMemory("", string(data))
	if !IsShaderValid(s) {
		t.Fatal("expected valid shader")
	}
	defer UnloadShader(s)

	if loc := GetShaderLocation(s, "u_opacity"); loc < 0 {
		t.Fatalf("expected valid u_opacity location, got %d", loc)
	} else {
		SetShaderValue(s, loc, []float32{0.75}, ShaderUniformFloat)
	}
	if loc := GetShaderLocation(s, "u_password_mode"); loc < 0 {
		t.Fatalf("expected valid u_password_mode location, got %d", loc)
	} else {
		SetShaderValue(s, loc, []float32{1.0}, ShaderUniformFloat)
	}
	if loc := GetShaderLocation(s, "u_cursor_time"); loc < 0 {
		t.Fatalf("expected valid u_cursor_time location, got %d", loc)
	} else {
		SetShaderValue(s, loc, []float32{3.5}, ShaderUniformFloat)
	}
	if loc := GetShaderLocation(s, "u_cursor"); loc < 0 {
		t.Fatalf("expected valid u_cursor location, got %d", loc)
	} else {
		SetShaderValue(s, loc, []float32{10, 20, 8, 16}, ShaderUniformVec4)
	}
	if loc := GetShaderLocation(s, "u_prev_cursor"); loc < 0 {
		t.Fatalf("expected valid u_prev_cursor location, got %d", loc)
	} else {
		SetShaderValue(s, loc, []float32{2, 4, 8, 16}, ShaderUniformVec4)
	}
	if loc := GetShaderLocation(s, "u_mouse"); loc < 0 {
		t.Fatalf("expected valid u_mouse location, got %d", loc)
	} else {
		SetShaderValue(s, loc, []float32{120, 240}, ShaderUniformVec2)
	}
	SetShaderAreaBounds(s, Rectangle{X: 200, Y: 32, Width: 800, Height: 568})

	se := g.shaders[s.ID]
	if se.uniforms.Opacity != 0.75 || se.uniforms.PasswordMode != 1.0 || se.uniforms.CursorTime != 3.5 {
		t.Fatalf("unexpected scalar uniforms: %+v", se.uniforms)
	}
	if se.uniforms.Cursor != [4]float32{10, 20, 8, 16} || se.uniforms.PrevCursor != [4]float32{2, 4, 8, 16} {
		t.Fatalf("unexpected cursor uniforms: %+v", se.uniforms)
	}
	if se.uniforms.Mouse[0] != 120 || se.uniforms.Mouse[1] != 240 {
		t.Fatalf("unexpected mouse uniform: %+v", se.uniforms.Mouse)
	}
	if se.uniforms.AreaBounds.X != 200 || se.uniforms.AreaBounds.Y != 32 ||
		se.uniforms.AreaBounds.W != 800 || se.uniforms.AreaBounds.H != 568 {
		t.Fatalf("unexpected area bounds: %+v", se.uniforms.AreaBounds)
	}
}
