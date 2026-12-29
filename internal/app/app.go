package app

import (
	"gemtty/internal/config"
	"gemtty/internal/layout"
	"gemtty/internal/render"
	"gemtty/internal/terminal"
	"gemtty/internal/ui"
	"gemtty/internal/vault"
	"gemtty/internal/vt"
	"log"
	"math"
	"time"

	rl "gemtty/internal/gfx"
)

type shaderPreset struct {
	label string
	paths []string
}

type mouseState struct {
	draggingSplit      *layout.Node
	selectingPaneID    int
	lastAutoScrollTime time.Time
	lastClickTime      time.Time
	lastClickCol       int
	lastClickRow       int
	clickCount         int
	mouseReportPaneID  int
	mouseReportBtn     int
}

type confirmState struct {
	closePaneID int
	quit        bool
}

type renameState struct {
	groupKey string
	buffer   string
}

type windowState struct {
	lastW           int
	lastH           int
	pendingResize   bool
	pendingResizeAt time.Time
	csdActive       bool
}

type toastState struct {
	text  string
	until time.Time
}

type App struct {
	cfg             config.Config
	font            rl.Font
	fonts           terminal.FontSet
	reloadFont            func(string, int, string) terminal.FontSet
	listFontStyles        func(string) []string
	availableFonts        []string
	availableFontStyles   []string
	appliedUIFontFamily   string
	appliedUIMonoFamily   string
	appliedUIFontSize     int
	appliedUIMonoFontSize int
	defaultFontSize int
	charWidth       int
	charHeight      int

	sessionUI     ui.SessionUI
	settings      *ui.SettingsModal
	searchBar     *ui.SearchBar
	vault         *vault.Vault
	vaultModal    *ui.VaultModal
	vaultUnlockCh chan error
	pipeline      *render.Pipeline

	opacity             float32
	shaderPresets       []shaderPreset
	presetIdx           int
	termEffectShader    rl.Shader
	termEffectID        uint32
	termEffectName      string
	sidebarEffectShader rl.Shader
	sidebarEffectID     uint32
	sidebarEffectName   string

	panes              []*paneState
	paneByID           map[int]*paneState
	groups             map[string]*groupState
	groupMembers       map[string][]int
	paneGroupKey       map[int]string
	activePaneID       int
	nextPaneID         int
	nextCustomGroupNum int
	notifiedPwdPrompt  bool
	shouldQuit         bool

	mouse   mouseState
	confirm confirmState
	rename  renameState
	window  windowState
	toast   toastState
}

func measureCellMetrics(font rl.Font, fontSize int) (int, int) {
	glyphSize := rl.MeasureTextEx(font, "MMMMMMMMMM", float32(fontSize), 0)
	cw := int(math.Round(float64(glyphSize.X) / 10.0))
	ch := int(math.Round(float64(glyphSize.Y)))
	if cw < 6 {
		cw = 6
	}
	if ch < 10 {
		ch = 10
	}
	return cw, ch
}

func New(cfg config.Config, fonts terminal.FontSet, reloadFont func(string, int, string) terminal.FontSet, availableFonts []string, listFontStyles func(string) []string) (*App, error) {
	if _, err := config.EnsureShadersDir(); err != nil {
		log.Println("Aviso: não foi possível criar diretório de shaders do usuário:", err)
	}

	font := fonts.Regular
	charWidth, charHeight := measureCellMetrics(font, cfg.FontSize)

	ui.RegisterCustomThemes(config.LoadCustomThemes())
	ui.ApplyTheme(cfg.Theme, cfg.Colors)
	ui.InitTypography(fonts.Regular, cfg.UIFontFamily, cfg.UIMonoFontFamily, cfg.UIFontSize, cfg.UIMonoFontSize)

	opacity := clampOpacity(cfg.BackgroundOpacity)
	bgColor := bgColorWithOpacity(opacity)
	pipeline := render.NewPipeline(bgColor)
	pipeline.SetParamOverrides(cfg.ShaderParams)

	presets := buildShaderPresets(cfg)
	presetIdx := 0
	var initialToast string
	if len(cfg.Shaders) > 0 && len(presets) > 1 {
		presetIdx = 1
		if errMsg := pipeline.LoadShaders(presets[presetIdx].paths); errMsg != "" {
			initialToast = "Erro shader: " + errMsg
		}
	}

	vaultPath, _ := vault.DefaultPath()

	var fontStyles []string
	if listFontStyles != nil {
		fontStyles = listFontStyles(cfg.FontFamily)
	}
	if len(fontStyles) == 0 {
		fontStyles = []string{"Regular"}
	}

	application := &App{
		cfg:                 cfg,
		font:                font,
		fonts:               fonts,
		reloadFont:          reloadFont,
		listFontStyles:      listFontStyles,
		availableFonts:      availableFonts,
		availableFontStyles: fontStyles,
		appliedUIFontFamily: cfg.UIFontFamily,
		appliedUIMonoFamily: cfg.UIMonoFontFamily,
		appliedUIFontSize:   cfg.UIFontSize,
		appliedUIMonoFontSize: cfg.UIMonoFontSize,
		defaultFontSize:    cfg.FontSize,
		charWidth:          charWidth,
		charHeight:         charHeight,
		sessionUI:          ui.NewSessionUI(cfg.SessionUI),
		settings:           ui.NewSettingsModal(),
		searchBar:          ui.NewSearchBar(),
		vault:              vault.New(vaultPath),
		vaultModal:         ui.NewVaultModal(),
		vaultUnlockCh:      make(chan error, 1),
		pipeline:           pipeline,
		opacity:            opacity,
		shaderPresets:      presets,
		presetIdx:          presetIdx,
		paneByID:           make(map[int]*paneState),
		groups:             make(map[string]*groupState),
		groupMembers:       make(map[string][]int),
		paneGroupKey:       make(map[int]string),
		nextPaneID:         1,
		nextCustomGroupNum: 1,
		window: windowState{
			lastW:     rl.GetRenderWidth(),
			lastH:     rl.GetRenderHeight(),
			csdActive: !cfg.IsWindowDecorations(),
		},
	}
	if sb, ok := application.sessionUI.(*ui.Sidebar); ok {
		sb.SetConfigWidth(config.ClampSidebarWidth(cfg.SidebarWidth))
		sb.SetDefaultState(cfg.SidebarDefaultState)
		sb.SetPosition(cfg.SidebarPosition)
		if cfg.SidebarOpacity != nil {
			sb.SetOpacity(*cfg.SidebarOpacity)
		} else {
			sb.SetOpacity(-1)
		}
		if application.window.csdActive {
			sb.SetTopOffset(ui.TitleBarHeight)
		}
	}
	if application.window.csdActive {
		application.syncCSDHitTest()
	}
	application.syncBackdropBlur()
	if initialToast != "" {
		application.showToast(initialToast)
	}

	if err := application.spawnPane("", "", false); err != nil {
		return nil, err
	}
	application.syncRegionShaders()
	return application, nil
}

func clampOpacity(opacity float32) float32 {
	if opacity < 0.20 {
		return 0.20
	}
	if opacity > 1.0 {
		return 1.0
	}
	return opacity
}

func bgColorWithOpacity(opacity float32) rl.Color {
	base := terminal.DefaultBGColor
	return rl.NewColor(base.R, base.G, base.B, uint8(math.Round(float64(opacity)*255)))
}

func (app *App) ShouldQuit() bool {
	return app.shouldQuit
}

func (app *App) RequestQuit() bool {
	for _, pane := range app.panes {
		if pane.instance.IsBusy() {
			app.confirm.quit = true
			app.confirm.closePaneID = 0
			return false
		}
	}
	app.shouldQuit = true
	return true
}

func (app *App) showToast(msg string) {
	app.toast.text = msg
	app.toast.until = time.Now().Add(2500 * time.Millisecond)
}

func (app *App) terminalBounds() rl.Rectangle {
	return app.sessionUI.TerminalBounds(float32(rl.GetScreenWidth()), float32(rl.GetScreenHeight()))
}

func (app *App) gridBounds() rl.Rectangle {
	return app.sessionUI.GridBounds(float32(rl.GetScreenWidth()), float32(rl.GetScreenHeight()))
}

func (app *App) calcGrid(bounds rl.Rectangle) (int, int) {
	availW := bounds.Width - 18
	availH := bounds.Height - 12
	cols := int(availW) / app.charWidth
	rows := int(availH) / app.charHeight
	if cols < 1 {
		cols = 1
	}
	if rows < 1 {
		rows = 1
	}
	return cols, rows
}

func (app *App) Update() {
	if app.handleConfirmModalInput() {
		return
	}
	app.pollVaultUnlock()
	if app.reapExitedPanes() {
		return
	}

	uiLayoutChanged := app.updateWindowAndLayout()
	if app.handleGroupRenameInput() {
		return
	}

	ctrlHeld := rl.IsKeyDown(rl.KeyLeftControl) || rl.IsKeyDown(rl.KeyRightControl)
	shiftHeld := rl.IsKeyDown(rl.KeyLeftShift) || rl.IsKeyDown(rl.KeyRightShift)
	altHeld := rl.IsKeyDown(rl.KeyLeftAlt) || rl.IsKeyDown(rl.KeyRightAlt)
	uiShortcutUsed := uiLayoutChanged

	if !app.settings.IsOpen && app.handlePaneMouseInteraction() {
		uiShortcutUsed = true
	}
	if app.handleGlobalShortcuts(ctrlHeld, shiftHeld, altHeld) {
		uiShortcutUsed = true
	}

	app.syncPasswordPrompt()
	if !uiShortcutUsed && !app.settings.IsOpen && !app.vaultModal.Open {
		app.forwardTerminalInput()
	}
}

func (app *App) pollVaultUnlock() {
	select {
	case err := <-app.vaultUnlockCh:
		app.vaultModal.Busy = false
		if err != nil {
			app.vaultModal.ErrorMsg = err.Error()
		} else {
			app.vaultModal.ErrorMsg = ""
		}
	default:
	}
}

func (app *App) reapExitedPanes() bool {
	var exitedIDs []int
	for _, pane := range app.panes {
		if pane.instance != nil && pane.instance.Exited() {
			exitedIDs = append(exitedIDs, pane.id)
		}
	}
	if len(exitedIDs) == 0 {
		return false
	}
	if len(app.panes)-len(exitedIDs) <= 0 {
		app.shouldQuit = true
		return true
	}
	for _, id := range exitedIDs {
		app.closePaneByID(id)
	}
	return false
}

func (app *App) updateWindowAndLayout() bool {
	currWinW := rl.GetRenderWidth()
	currWinH := rl.GetRenderHeight()
	windowChanged := (currWinW != app.window.lastW) || (currWinH != app.window.lastH)
	app.window.lastW, app.window.lastH = currWinW, currWinH

	if reloaded, errMsg := app.pipeline.CheckHotReload(); errMsg != "" {
		app.showToast("Erro shader: " + errMsg)
	} else if reloaded {
		app.showToast("Hot-reload: " + app.pipeline.ActiveSummary())
	}

	groupsChanged := app.syncGroups()
	uiLayoutChanged := !app.settings.IsOpen && app.sessionUI.Update()
	if groupsChanged || uiLayoutChanged {
		app.window.pendingResize = false
		app.resizeAllPanes()
	} else if windowChanged {
		app.window.pendingResize = true
		app.window.pendingResizeAt = time.Now().Add(50 * time.Millisecond)
		rl.RequestRedraw()
	} else if app.window.pendingResize {
		if time.Now().After(app.window.pendingResizeAt) {
			app.window.pendingResize = false
			app.resizeAllPanes()
		} else {
			rl.RequestRedraw()
		}
	}
	return uiLayoutChanged
}

func (app *App) handleGlobalShortcuts(ctrlHeld, shiftHeld, altHeld bool) bool {
	openSettingsShortcut := ctrlHeld && !altHeld && (rl.IsKeyPressed(rl.KeyComma) ||
		(shiftHeld && (rl.IsKeyPressed(rl.KeyEqual) || rl.IsKeyPressed(rl.KeyKpAdd))))

	if openSettingsShortcut {
		app.settings.Toggle()
		return true
	} else if app.settings.IsOpen {
		if app.settings.EditingField == "" && rl.IsKeyPressed(rl.KeyEscape) {
			app.settings.IsOpen = false
		} else {
			act := app.settings.HandleInput()
			app.handleSettingsAction(act)
		}
		return true
	} else if ctrlHeld && shiftHeld && !altHeld && rl.IsKeyPressed(rl.KeyP) {
		app.vaultModal.Toggle()
		return true
	} else if app.vaultModal.Open {
		act := app.vaultModal.HandleInput(app.vault.IsUnlocked(), app.vault.Entries())
		app.handleVaultAction(act)
		return true
	} else if ctrlHeld && shiftHeld && !altHeld && rl.IsKeyPressed(rl.KeyF) {
		app.searchBar.Toggle()
		app.updateSearchHighlights(true)
		return true
	} else if ctrlHeld && shiftHeld && !altHeld && rl.IsKeyPressed(rl.KeyB) {
		return app.cycleSidebarState()
	} else if app.searchBar.Open {
		act := app.searchBar.HandleInput()
		if act.Closed {
			app.updateSearchHighlights(false)
		} else if act.QueryChanged {
			app.searchBar.CurrentIdx = 0
			app.updateSearchHighlights(true)
		} else if act.Next && app.searchBar.MatchCount > 0 {
			app.searchBar.CurrentIdx = (app.searchBar.CurrentIdx + 1) % app.searchBar.MatchCount
			app.updateSearchHighlights(true)
		} else if act.Prev && app.searchBar.MatchCount > 0 {
			app.searchBar.CurrentIdx = (app.searchBar.CurrentIdx - 1 + app.searchBar.MatchCount) % app.searchBar.MatchCount
			app.updateSearchHighlights(true)
		}
		return true
	} else if ctrlHeld && !shiftHeld && !altHeld && (rl.IsKeyPressed(rl.KeyEqual) || rl.IsKeyPressed(rl.KeyKpAdd)) {
		app.adjustFontSize(2)
		return true
	} else if ctrlHeld && !shiftHeld && !altHeld && (rl.IsKeyPressed(rl.KeyMinus) || rl.IsKeyPressed(rl.KeyKpSubtract)) {
		app.adjustFontSize(-2)
		return true
	} else if ctrlHeld && !shiftHeld && !altHeld && (rl.IsKeyPressed(rl.KeyZero) || rl.IsKeyPressed(rl.KeyKp0)) {
		app.resetFontSize()
		return true
	} else if !ctrlHeld && shiftHeld && !altHeld && (rl.IsKeyPressed(rl.KeyPageUp) || rl.IsKeyPressedRepeat(rl.KeyPageUp)) {
		if focused := app.activePane(); focused != nil && focused.instance != nil {
			focused.instance.ScrollLines(max(1, focused.instance.Rows/2))
		}
		return true
	} else if !ctrlHeld && shiftHeld && !altHeld && (rl.IsKeyPressed(rl.KeyPageDown) || rl.IsKeyPressedRepeat(rl.KeyPageDown)) {
		if focused := app.activePane(); focused != nil && focused.instance != nil {
			focused.instance.ScrollLines(-max(1, focused.instance.Rows/2))
		}
		return true
	} else if app.handleTilingShortcuts(ctrlHeld, shiftHeld, altHeld) {
		return true
	} else if ctrlHeld && shiftHeld && rl.IsKeyPressed(rl.KeyT) {
		if err := app.spawnPane("", "", false); err != nil {
			log.Println("Erro ao criar sessao:", err)
		}
		return true
	} else if ctrlHeld && shiftHeld && !altHeld && rl.IsKeyPressed(rl.KeyC) {
		if focused := app.activePane(); focused != nil {
			app.copySelection(focused.instance)
		}
		return true
	} else if ctrlHeld && shiftHeld && rl.IsKeyPressed(rl.KeyW) {
		app.requestClosePane(app.activePaneID)
		return true
	} else if ctrlHeld && shiftHeld && rl.IsKeyPressed(rl.KeyS) {
		if altHeld {
			app.cycleShader(-1)
		} else {
			app.cycleShader(1)
		}
		return true
	} else if ctrlHeld && shiftHeld && rl.IsKeyPressed(rl.KeyR) {
		app.reloadShadersAndConfig()
		return true
	} else if ctrlHeld && shiftHeld && !altHeld && (rl.IsKeyPressed(rl.KeyUp) || rl.IsKeyPressedRepeat(rl.KeyUp)) {
		if focused := app.activePane(); focused != nil && focused.instance != nil {
			focused.instance.ScrollPrompt(-1)
		}
		return true
	} else if ctrlHeld && shiftHeld && !altHeld && (rl.IsKeyPressed(rl.KeyDown) || rl.IsKeyPressedRepeat(rl.KeyDown)) {
		if focused := app.activePane(); focused != nil && focused.instance != nil {
			focused.instance.ScrollPrompt(1)
		}
		return true
	} else if ctrlHeld && shiftHeld && altHeld && (rl.IsKeyPressed(rl.KeyUp) || rl.IsKeyPressedRepeat(rl.KeyUp)) {
		app.adjustOpacity(0.05)
		return true
	} else if ctrlHeld && shiftHeld && altHeld && (rl.IsKeyPressed(rl.KeyDown) || rl.IsKeyPressedRepeat(rl.KeyDown)) {
		app.adjustOpacity(-0.05)
		return true
	} else if ctrlHeld && rl.IsKeyPressed(rl.KeyTab) && len(app.panes) > 1 {
		currIdx := app.indexOfPane(app.activePaneID)
		if shiftHeld {
			currIdx = (currIdx - 1 + len(app.panes)) % len(app.panes)
		} else {
			currIdx = (currIdx + 1) % len(app.panes)
		}
		app.focusPane(app.panes[currIdx].id)
		return true
	} else if ctrlHeld && !shiftHeld {
		for keyCode := int32(rl.KeyOne); keyCode <= int32(rl.KeyNine); keyCode++ {
			if rl.IsKeyPressed(keyCode) {
				idx := int(keyCode - rl.KeyOne)
				if idx < len(app.panes) {
					app.focusPane(app.panes[idx].id)
				}
				return true
			}
		}
	}
	return false
}

func (app *App) syncPasswordPrompt() {
	focused := app.activePane()
	if focused == nil || focused.instance == nil {
		return
	}
	if focused.instance.PasswordPromptActive() {
		if !app.notifiedPwdPrompt && !app.settings.IsOpen && app.cfg.IsVaultEnabled() {
			if !app.vaultModal.Open {
				app.vaultModal.OpenFloating()
			}
			app.notifiedPwdPrompt = true
		}
	} else {
		app.notifiedPwdPrompt = false
		if app.vaultModal.Open && app.vaultModal.Floating {
			app.vaultModal.Open = false
			app.vaultModal.Floating = false
		}
	}
}

func (app *App) forwardTerminalInput() {
	focused := app.activePane()
	if focused == nil || focused.instance == nil {
		return
	}
	focused.instance.VT.Lock()
	appCursor := focused.instance.VT.Mode()&vt.ModeAppCursor != 0
	focused.instance.VT.Unlock()
	if terminal.HandleInput(focused.instance.Session, appCursor, focused.instance.BracketedPaste()) {
		focused.instance.ResetScroll()
		focused.instance.ClearPasswordPrompt()
	}
}

func (app *App) syncCSDHitTest() {
	if !app.window.csdActive {
		return
	}
	const buttonsReserve = 132 // 8px pad + 3 * 38px + gaps
	excludeLeft, excludeRight := 0, buttonsReserve
	if config.NormalizeWindowButtonsPosition(app.cfg.WindowButtonsPosition) == "left" {
		excludeLeft, excludeRight = buttonsReserve, 0
	}
	rl.SetCSDHitTest(int(ui.TitleBarHeight), 6, excludeLeft, excludeRight)
}

func (app *App) syncBackdropBlur() {
	blurRadius := float32(0)
	if app.window.csdActive {
		blurRadius = app.cfg.EffectiveWindowCornerRadius()
	}
	rl.SetBackgroundBlur(app.cfg.Blur, blurRadius)
}

func (app *App) Close() {
	for _, pane := range app.panes {
		pane.instance.Close()
	}
	app.releaseRegionShaders()
	ui.Typography.Unload()
	app.pipeline.Close()
}
