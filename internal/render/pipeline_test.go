package render

import (
	"testing"

	rl "gemtty/internal/gfx"
)

func TestParseAnimateDirective(t *testing.T) {
	tests := []struct {
		name     string
		src      string
		wantMode ShaderAnimateMode
		wantDur  float32
	}{
		{
			name:     "default is auto",
			src:      "void main() {}",
			wantMode: AnimateAuto,
			wantDur:  0,
		},
		{
			name:     "never",
			src:      "// @gemtty animate: never\nvoid main() {}",
			wantMode: AnimateNever,
			wantDur:  0,
		},
		{
			name:     "static alias",
			src:      "// @gemtty animate: static\nvoid main() {}",
			wantMode: AnimateNever,
			wantDur:  0,
		},
		{
			name:     "always",
			src:      "// @gemtty animate: always\nvoid main() {}",
			wantMode: AnimateAlways,
			wantDur:  0,
		},
		{
			name:     "cursor default duration",
			src:      "// @gemtty animate: cursor\nvoid main() {}",
			wantMode: AnimateCursor,
			wantDur:  0.5,
		},
		{
			name:     "cursor custom duration",
			src:      "// @gemtty animate: cursor 2.0\nvoid main() {}",
			wantMode: AnimateCursor,
			wantDur:  2.0,
		},
		{
			name:     "password",
			src:      "// @gemtty animate: password\nvoid main() {}",
			wantMode: AnimatePassword,
			wantDur:  0,
		},
		{
			name:     "invalid directive falls back to auto",
			src:      "// @gemtty animate: invalid_mode\nvoid main() {}",
			wantMode: AnimateAuto,
			wantDur:  0,
		},
		{
			name:     "invalid cursor duration falls back to auto",
			src:      "// @gemtty animate: cursor -1\nvoid main() {}",
			wantMode: AnimateAuto,
			wantDur:  0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			meta := ParseShaderMeta("test.fs", tc.src)
			if meta.AnimateMode != tc.wantMode || meta.AnimateDuration != tc.wantDur {
				t.Fatalf("ParseShaderMeta() = (%v, %v), want (%v, %v)",
					meta.AnimateMode, meta.AnimateDuration, tc.wantMode, tc.wantDur)
			}
		})
	}
}

func TestNeedsAnimationRedraw(t *testing.T) {
	cursorActive := FrameUniforms{
		Cursor:         rl.Rectangle{X: 10, Y: 20, Width: 8, Height: 16},
		CursorMoveTime: 10.0,
	}

	tests := []struct {
		name     string
		passes   []shaderPass
		now      float32
		uniforms FrameUniforms
		want     bool
	}{
		{
			name:     "auto without u_time is static",
			passes:   []shaderPass{{meta: ShaderMeta{AnimateMode: AnimateAuto}, usesTime: false}},
			now:      10.1,
			uniforms: cursorActive,
			want:     false,
		},
		{
			name:     "auto with u_time always animates",
			passes:   []shaderPass{{meta: ShaderMeta{AnimateMode: AnimateAuto}, usesTime: true}},
			now:      10.1,
			uniforms: FrameUniforms{},
			want:     true,
		},
		{
			name:     "never overrides u_time",
			passes:   []shaderPass{{meta: ShaderMeta{AnimateMode: AnimateNever}, usesTime: true}},
			now:      10.1,
			uniforms: cursorActive,
			want:     false,
		},
		{
			name:     "always animates even without u_time",
			passes:   []shaderPass{{meta: ShaderMeta{AnimateMode: AnimateAlways}, usesTime: false}},
			now:      10.1,
			uniforms: FrameUniforms{},
			want:     true,
		},
		{
			name:     "cursor animates within duration",
			passes:   []shaderPass{{meta: ShaderMeta{AnimateMode: AnimateCursor, AnimateDuration: 0.5}, usesTime: true}},
			now:      10.2,
			uniforms: cursorActive,
			want:     true,
		},
		{
			name:     "cursor stops after duration",
			passes:   []shaderPass{{meta: ShaderMeta{AnimateMode: AnimateCursor, AnimateDuration: 0.5}, usesTime: true}},
			now:      10.6,
			uniforms: cursorActive,
			want:     false,
		},
		{
			name:     "cursor custom longer duration stays active",
			passes:   []shaderPass{{meta: ShaderMeta{AnimateMode: AnimateCursor, AnimateDuration: 2.0}, usesTime: true}},
			now:      11.5,
			uniforms: cursorActive,
			want:     true,
		},
		{
			name:     "cursor stops when cursor size is zero",
			passes:   []shaderPass{{meta: ShaderMeta{AnimateMode: AnimateCursor, AnimateDuration: 0.5}, usesTime: true}},
			now:      10.1,
			uniforms: FrameUniforms{CursorMoveTime: 10.0},
			want:     false,
		},
		{
			name:     "password does not redraw when inactive",
			passes:   []shaderPass{{meta: ShaderMeta{AnimateMode: AnimatePassword}, usesTime: true}},
			now:      10.1,
			uniforms: FrameUniforms{PasswordMode: 0},
			want:     false,
		},
		{
			name:     "password redraws when active",
			passes:   []shaderPass{{meta: ShaderMeta{AnimateMode: AnimatePassword}, usesTime: true}},
			now:      10.1,
			uniforms: FrameUniforms{PasswordMode: 1},
			want:     true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			p := &Pipeline{passes: tc.passes}
			got := p.needsAnimationRedraw(tc.now, tc.uniforms)
			if got != tc.want {
				t.Fatalf("needsAnimationRedraw() = %v, want %v", got, tc.want)
			}
		})
	}
}
