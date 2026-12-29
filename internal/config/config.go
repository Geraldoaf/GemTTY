package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type ColorOverrides struct {
	Background  string   `json:"background,omitempty"`
	Foreground  string   `json:"foreground,omitempty"`
	UIText      string   `json:"ui_text,omitempty"`
	Accent      string   `json:"accent,omitempty"`
	Cursor      string   `json:"cursor,omitempty"`
	Sidebar        string   `json:"sidebar,omitempty"`
	WindowBorder   string   `json:"window_border,omitempty"`
	TerminalBorder string   `json:"terminal_border,omitempty"`
	ButtonBorder   string   `json:"button_border,omitempty"`
	BorderFocus    string   `json:"border_focus,omitempty"`
	Border         string   `json:"border,omitempty"`
	Gap            string   `json:"gap,omitempty"`
	ANSI        []string `json:"ansi,omitempty"`
}

type Config struct {
	FontFamily        string                    `json:"font_family,omitempty"`
	FontWeight        string                    `json:"font_weight,omitempty"`
	FontSize          int                       `json:"font_size"`
	UIFontFamily      string                    `json:"ui_font_family,omitempty"`
	UIMonoFontFamily  string                    `json:"ui_mono_font_family,omitempty"`
	UIFontSize        int                       `json:"ui_font_size,omitempty"`
	UIMonoFontSize    int                       `json:"ui_mono_font_size,omitempty"`
	LineHeight        float32                   `json:"line_height,omitempty"`
	LetterSpacing     float32                   `json:"letter_spacing,omitempty"`
	FontFallback      []string                  `json:"font_fallback,omitempty"`
	Shell             string                    `json:"shell"`
	WorkingDirectory  string                    `json:"working_directory,omitempty"`
	InheritWorkingDir *bool                     `json:"inherit_working_dir,omitempty"`
	BackgroundOpacity float32                   `json:"background_opacity"`
	TerminalOpacity   *float32                  `json:"terminal_opacity,omitempty"`
	SidebarOpacity    *float32                  `json:"sidebar_opacity,omitempty"`
	TitlebarOpacity   *float32                  `json:"titlebar_opacity,omitempty"`
	Blur              bool                      `json:"blur,omitempty"`
	BlurRadius        float32                   `json:"blur_radius,omitempty"`
	WindowPaddingX    int                       `json:"window_padding_x"`
	WindowPaddingY    int                       `json:"window_padding_y"`
	WindowDecorations     *bool                     `json:"window_decorations,omitempty"`
	WindowButtonsPosition string                    `json:"window_buttons_position,omitempty"`
	CornerRadius          *float32                  `json:"corner_radius,omitempty"`
	WindowCornerRadius    *float32                  `json:"window_corner_radius,omitempty"`
	PreferDiscreteGPU     bool                      `json:"prefer_discrete_gpu,omitempty"`
	TargetFPS             int                       `json:"target_fps"`
	SessionUI           string                    `json:"session_ui"`
	SidebarPosition     string                    `json:"sidebar_position,omitempty"`
	SidebarDefaultState string                    `json:"sidebar_default_state,omitempty"`
	SidebarWidth      float32                   `json:"sidebar_width,omitempty"`
	PaneGap           float32                   `json:"pane_gap"`
	PaneBorderSize    float32                   `json:"pane_border_size"`
	CursorStyle       string                    `json:"cursor_style"`
	CursorBlink       *bool                     `json:"cursor_blink,omitempty"`
	ScrollbackLines   int                       `json:"scrollback_lines,omitempty"`
	ScrollMultiplier  int                       `json:"scroll_multiplier,omitempty"`
	CopyOnSelect      *bool                     `json:"copy_on_select,omitempty"`
	ConfirmClose      bool                      `json:"confirm_close,omitempty"`
	Bell              string                    `json:"bell,omitempty"`
	DesktopNotifications *bool                  `json:"desktop_notifications,omitempty"`
	UnsafePasteWarning *bool                    `json:"unsafe_paste_warning,omitempty"`
	VaultEnabled       *bool                    `json:"vault_enabled,omitempty"`
	AutoGroupByDir     *bool                    `json:"auto_group_by_dir,omitempty"`
	Theme              string                   `json:"theme,omitempty"`
	Colors            *ColorOverrides           `json:"colors,omitempty"`
	Shaders           []string                  `json:"shaders"`
	ShaderRegion      string                    `json:"shader_region,omitempty"`
	TerminalShader    string                    `json:"terminal_shader,omitempty"`
	SidebarShader     string                    `json:"sidebar_shader,omitempty"`
	ShaderParams      map[string]map[string]any `json:"shader_params"`
	Keybindings       map[string]string         `json:"keybindings,omitempty"`
	Env               map[string]string         `json:"env,omitempty"`
}

const (
	defaultFontWeight          = "regular"
	defaultFontSize            = 18
	defaultUIFontSize          = 13
	defaultUIMonoFontSize      = 12
	defaultLineHeight          = float32(1.0)
	defaultLetterSpacing       = float32(0.0)
	defaultBackgroundOpacity   = float32(0.88)
	defaultBlurRadius          = float32(4.0)
	defaultWindowPaddingX      = 10
	defaultWindowPaddingY      = 6
	defaultTargetFPS           = 0
	defaultSessionUI           = "sidebar"
	defaultSidebarDefaultState = "auto-hide"
	defaultSidebarWidth        = float32(228)
	defaultPaneGap             = float32(6)
	defaultPaneBorderSize      = float32(2)
	defaultScrollbackLines     = 10000
	defaultScrollMultiplier    = 3
	defaultBell                = "visual"
	defaultShaderRegion        = "terminal"
	bundledShadersDir          = "shaders"
)

// ConfigPath retorna o caminho padrão ~/.config/gemtty/config.json.
func ConfigPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "gemtty", "config.json"), nil
}

// ShadersDir retorna o diretório de shaders do usuário (~/.config/gemtty/shaders).
func ShadersDir() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "gemtty", "shaders"), nil
}

// EnsureShadersDir cria ~/.config/gemtty/shaders se ainda não existir e retorna o caminho.
func EnsureShadersDir() (string, error) {
	dir, err := ShadersDir()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return dir, nil
}

// ResolveShaderPath resolve um nome ou caminho de shader na seguinte ordem de prioridade:
// 1. Caminho direto (absoluto, relativo ou com ~/);
// 2. Diretório de shaders do usuário (~/.config/gemtty/shaders/<entry>);
// 3. Diretório embutido do projeto (./shaders/<entry>).
func ResolveShaderPath(entry string) string {
	entry = strings.TrimSpace(entry)
	if entry == "" {
		return ""
	}

	expanded := expandHome(entry)
	if isRegularFile(expanded) {
		return expanded
	}

	if userDir, err := ShadersDir(); err == nil {
		candidate := filepath.Join(userDir, entry)
		if isRegularFile(candidate) {
			return candidate
		}
	}

	bundled := filepath.Join(bundledShadersDir, entry)
	if isRegularFile(bundled) {
		return bundled
	}

	return expanded
}

// DiscoverShaders encontra todas as shaders (*.fs e *.glsl) em ~/.config/gemtty/shaders
// e em ./shaders. Em caso de nomes iguais, a shader do usuário tem prioridade.
func DiscoverShaders() []string {
	seen := make(map[string]string)

	var dirs []string
	if userDir, err := ShadersDir(); err == nil {
		dirs = append(dirs, userDir)
	}
	dirs = append(dirs, bundledShadersDir)

	for _, dir := range dirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if entry.IsDir() || !isShaderFile(entry.Name()) {
				continue
			}
			base := entry.Name()
			if _, exists := seen[base]; exists {
				continue
			}
			seen[base] = filepath.Join(dir, base)
		}
	}

	names := make([]string, 0, len(seen))
	for base := range seen {
		names = append(names, base)
	}
	sort.Strings(names)

	result := make([]string, 0, len(names))
	for _, base := range names {
		result = append(result, seen[base])
	}
	return result
}

// ClampPaneGap garante um espaçamento válido entre painéis em tiling (0 a 32 px).
func ClampPaneGap(gap float32) float32 {
	if gap < 0 {
		return 0
	}
	if gap > 32 {
		return 32
	}
	return gap
}

// ClampPaneBorderSize garante uma espessura válida para as bordas dos painéis (0 a 10 px).
func ClampPaneBorderSize(size float32) float32 {
	if size < 0 {
		return 0
	}
	if size > 10 {
		return 10
	}
	return size
}

func NormalizeCursorStyle(style string) string {
	switch strings.ToLower(strings.TrimSpace(style)) {
	case "block", "bar", "underline":
		return strings.ToLower(strings.TrimSpace(style))
	default:
		return "block"
	}
}

func (c Config) IsCursorBlink() bool {
	if c.CursorBlink == nil {
		return true
	}
	return *c.CursorBlink
}

func (c Config) IsCopyOnSelect() bool {
	if c.CopyOnSelect == nil {
		return true
	}
	return *c.CopyOnSelect
}

func (c Config) IsDesktopNotifications() bool {
	if c.DesktopNotifications == nil {
		return true
	}
	return *c.DesktopNotifications
}

func (c Config) IsUnsafePasteWarning() bool {
	if c.UnsafePasteWarning == nil {
		return true
	}
	return *c.UnsafePasteWarning
}

func (c Config) IsVaultEnabled() bool {
	if c.VaultEnabled == nil {
		return true
	}
	return *c.VaultEnabled
}

func (c Config) IsAutoGroupByDir() bool {
	if c.AutoGroupByDir == nil {
		return true
	}
	return *c.AutoGroupByDir
}

func (c Config) IsInheritWorkingDir() bool {
	if c.InheritWorkingDir == nil {
		return true
	}
	return *c.InheritWorkingDir
}

func (c Config) IsWindowDecorations() bool {
	if c.WindowDecorations == nil {
		return true
	}
	return *c.WindowDecorations
}

func ClampWindowPadding(px int) int {
	if px < 0 {
		return 0
	}
	if px > 48 {
		return 48
	}
	return px
}

func ClampLineHeight(lh float32) float32 {
	if lh <= 0 {
		return defaultLineHeight
	}
	if lh < 0.8 {
		return 0.8
	}
	if lh > 2.0 {
		return 2.0
	}
	return lh
}

func ClampLetterSpacing(ls float32) float32 {
	if ls < -2.0 {
		return -2.0
	}
	if ls > 6.0 {
		return 6.0
	}
	return ls
}

func ClampBlurRadius(r float32) float32 {
	if r <= 0 {
		return defaultBlurRadius
	}
	if r < 0.5 {
		return 0.5
	}
	if r > 16.0 {
		return 16.0
	}
	return r
}

func ClampSidebarWidth(w float32) float32 {
	if w <= 0 {
		return defaultSidebarWidth
	}
	if w < 160 {
		return 160
	}
	if w > 360 {
		return 360
	}
	return w
}

func ClampScrollbackLines(n int) int {
	if n <= 0 {
		return defaultScrollbackLines
	}
	if n < 500 {
		return 500
	}
	if n > 100000 {
		return 100000
	}
	return n
}

func ClampScrollMultiplier(n int) int {
	if n <= 0 {
		return defaultScrollMultiplier
	}
	if n < 1 {
		return 1
	}
	if n > 12 {
		return 12
	}
	return n
}

func NormalizeSidebarDefaultState(state string) string {
	switch strings.ToLower(strings.TrimSpace(state)) {
	case "pinned", "auto-hide", "closed":
		return strings.ToLower(strings.TrimSpace(state))
	default:
		return defaultSidebarDefaultState
	}
}

func NormalizeBell(bell string) string {
	switch strings.ToLower(strings.TrimSpace(bell)) {
	case "visual", "toast", "none":
		return strings.ToLower(strings.TrimSpace(bell))
	default:
		return defaultBell
	}
}

// DefaultKeybindings returns the default shortcut map for GemTty actions.
func DefaultKeybindings() map[string]string {
	return map[string]string{
		"new_tab":        "Ctrl+Shift+T",
		"close_pane":     "Ctrl+Shift+W",
		"split_vertical": "Ctrl+Shift+D",
		"split_horiz":    "Ctrl+Shift+E",
		"find":           "Ctrl+Shift+F",
		"settings":       "Ctrl+,",
		"toggle_shaders": "Ctrl+Shift+S",
		"toggle_sidebar": "Ctrl+Shift+B",
		"prompt_prev":    "Ctrl+Shift+Up",
		"prompt_next":    "Ctrl+Shift+Down",
		"copy":           "Ctrl+Shift+C",
		"paste":          "Ctrl+Shift+V",
	}
}

const defaultCornerRadius = float32(10)

// ClampCornerRadius limita o raio dos cantos em pixels lógicos (0..24).
func ClampCornerRadius(r float32) float32 {
	if r < 0 {
		return 0
	}
	if r > 24 {
		return 24
	}
	return r
}

// EffectiveCornerRadius retorna o raio configurado para o terminal interno ou o padrão (10px).
func (c Config) EffectiveCornerRadius() float32 {
	if c.CornerRadius == nil {
		return defaultCornerRadius
	}
	return ClampCornerRadius(*c.CornerRadius)
}

// EffectiveWindowCornerRadius retorna o raio configurado para os cantos externos da janela (modo Flange) ou o padrão (10px).
func (c Config) EffectiveWindowCornerRadius() float32 {
	if c.WindowCornerRadius == nil {
		return defaultCornerRadius
	}
	return ClampCornerRadius(*c.WindowCornerRadius)
}

// NormalizeWindowButtonsPosition garante "left" ou "right".
func NormalizeWindowButtonsPosition(pos string) string {
	if strings.ToLower(strings.TrimSpace(pos)) == "left" {
		return "left"
	}
	return "right"
}

// NormalizeSidebarPosition garante "left" ou "right".
func NormalizeSidebarPosition(pos string) string {
	if strings.ToLower(strings.TrimSpace(pos)) == "right" {
		return "right"
	}
	return "left"
}

// NormalizeSessionUI garante um modo de UI válido ("sidebar" ou "none").
func NormalizeSessionUI(mode string) string {
	if strings.ToLower(strings.TrimSpace(mode)) == "none" {
		return "none"
	}
	return defaultSessionUI
}

// Load lê a configuração do disco ou retorna os valores padrão caso o arquivo não exista.
func Load() Config {
	cfg := Config{
		FontWeight:            defaultFontWeight,
		FontSize:            defaultFontSize,
		UIFontSize:          defaultUIFontSize,
		UIMonoFontSize:      defaultUIMonoFontSize,
		LineHeight:          defaultLineHeight,
		LetterSpacing:       defaultLetterSpacing,
		Shell:               os.Getenv("SHELL"),
		BackgroundOpacity:   defaultBackgroundOpacity,
		BlurRadius:          defaultBlurRadius,
		WindowPaddingX:      defaultWindowPaddingX,
		WindowPaddingY:      defaultWindowPaddingY,
		TargetFPS:           defaultTargetFPS,
		SessionUI:             defaultSessionUI,
		SidebarPosition:       "left",
		WindowButtonsPosition: "right",
		SidebarDefaultState:   defaultSidebarDefaultState,
		SidebarWidth:        defaultSidebarWidth,
		PaneGap:             defaultPaneGap,
		PaneBorderSize:      defaultPaneBorderSize,
		ScrollbackLines:     defaultScrollbackLines,
		ScrollMultiplier:    defaultScrollMultiplier,
		Bell:                defaultBell,
		ShaderRegion:        defaultShaderRegion,
	}

	path, err := ConfigPath()
	if err != nil {
		return cfg
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return cfg
	}

	_ = json.Unmarshal(data, &cfg)

	normalizeConfig(&cfg)
	return cfg
}

func NormalizeFontWeight(w string) string {
	trimmed := strings.TrimSpace(w)
	if trimmed == "" {
		return "Regular"
	}
	return trimmed
}

func ClampUIFontSize(s int) int {
	if s <= 0 {
		return defaultUIFontSize
	}
	if s < 10 {
		return 10
	}
	if s > 18 {
		return 18
	}
	return s
}

// EffectiveSidebarOpacity returns the configured sidebar opacity (0.2..1.0),
// or fallback when unset so it follows the global background opacity.
func (c *Config) EffectiveSidebarOpacity(fallback float32) float32 {
	return effectivePartOpacity(c, c.SidebarOpacity, fallback)
}

// EffectiveTerminalOpacity returns the configured terminal background opacity (0.2..1.0),
// or fallback when unset so it follows the global background opacity.
func (c *Config) EffectiveTerminalOpacity(fallback float32) float32 {
	return effectivePartOpacity(c, c.TerminalOpacity, fallback)
}

// EffectiveTitlebarOpacity returns the configured title bar opacity (0.2..1.0),
// or fallback when unset so it follows the global background opacity.
func (c *Config) EffectiveTitlebarOpacity(fallback float32) float32 {
	return effectivePartOpacity(c, c.TitlebarOpacity, fallback)
}

func effectivePartOpacity(c *Config, ptr *float32, fallback float32) float32 {
	if c == nil || ptr == nil {
		return fallback
	}
	v := *ptr
	if v < 0.2 {
		return 0.2
	}
	if v > 1.0 {
		return 1.0
	}
	return v
}

func ClampUIMonoFontSize(s int) int {
	if s <= 0 {
		return defaultUIMonoFontSize
	}
	if s < 10 {
		return 10
	}
	if s > 18 {
		return 18
	}
	return s
}

func NormalizeShaderRegion(region string) string {
	switch strings.ToLower(strings.TrimSpace(region)) {
	case "window", "fullscreen":
		return "window"
	default:
		return defaultShaderRegion
	}
}

func normalizeConfig(cfg *Config) {
	cfg.ShaderRegion = NormalizeShaderRegion(cfg.ShaderRegion)
	cfg.FontWeight = NormalizeFontWeight(cfg.FontWeight)
	cfg.UIFontSize = ClampUIFontSize(cfg.UIFontSize)
	cfg.UIMonoFontSize = ClampUIMonoFontSize(cfg.UIMonoFontSize)
	if cfg.FontSize <= 0 {
		cfg.FontSize = defaultFontSize
	}
	cfg.LineHeight = ClampLineHeight(cfg.LineHeight)
	cfg.LetterSpacing = ClampLetterSpacing(cfg.LetterSpacing)
	if cfg.TargetFPS < 0 {
		cfg.TargetFPS = defaultTargetFPS
	} else if cfg.TargetFPS > 240 {
		cfg.TargetFPS = 240
	}
	if cfg.BackgroundOpacity <= 0 {
		cfg.BackgroundOpacity = defaultBackgroundOpacity
	} else if cfg.BackgroundOpacity > 1.0 {
		cfg.BackgroundOpacity = 1.0
	}
	cfg.BlurRadius = ClampBlurRadius(cfg.BlurRadius)
	cfg.WindowPaddingX = ClampWindowPadding(cfg.WindowPaddingX)
	cfg.WindowPaddingY = ClampWindowPadding(cfg.WindowPaddingY)
	if cfg.Shell == "" {
		cfg.Shell = os.Getenv("SHELL")
	}
	cfg.SessionUI = NormalizeSessionUI(cfg.SessionUI)
	cfg.SidebarPosition = NormalizeSidebarPosition(cfg.SidebarPosition)
	cfg.WindowButtonsPosition = NormalizeWindowButtonsPosition(cfg.WindowButtonsPosition)
	cfg.SidebarDefaultState = NormalizeSidebarDefaultState(cfg.SidebarDefaultState)
	cfg.SidebarWidth = ClampSidebarWidth(cfg.SidebarWidth)
	cfg.CursorStyle = NormalizeCursorStyle(cfg.CursorStyle)
	cfg.ScrollbackLines = ClampScrollbackLines(cfg.ScrollbackLines)
	cfg.ScrollMultiplier = ClampScrollMultiplier(cfg.ScrollMultiplier)
	cfg.Bell = NormalizeBell(cfg.Bell)
	if strings.TrimSpace(cfg.Theme) == "" {
		cfg.Theme = "canario"
	} else {
		cfg.Theme = strings.ToLower(strings.TrimSpace(cfg.Theme))
	}
	cfg.PaneGap = ClampPaneGap(cfg.PaneGap)
	cfg.PaneBorderSize = ClampPaneBorderSize(cfg.PaneBorderSize)

	if len(cfg.Shaders) > 0 {
		cleaned := cfg.Shaders[:0]
		for _, shaderEntry := range cfg.Shaders {
			if trimmed := strings.TrimSpace(shaderEntry); trimmed != "" {
				cleaned = append(cleaned, trimmed)
			}
		}
		cfg.Shaders = cleaned
	}
}

// Save persiste a configuração atual em ~/.config/gemtty/config.json.
func Save(cfg Config) error {
	path, err := ConfigPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	normalizeConfig(&cfg)
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
}

func isShaderFile(name string) bool {
	ext := strings.ToLower(filepath.Ext(name))
	return ext == ".fs" || ext == ".glsl"
}

func isRegularFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func expandHome(path string) string {
	if !strings.HasPrefix(path, "~/") {
		return path
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return path
	}
	return filepath.Join(home, path[2:])
}
