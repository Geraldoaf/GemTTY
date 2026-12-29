package ui

import rl "gemtty/internal/gfx"

type SessionItem struct {
	ID              int
	Title           string
	WorkingDir      string
	CustomGroupID   string
	CustomGroupName string
	Ungrouped       bool
	IsBusy          bool
	Process         string
	ProgressState   int
	ProgressValue   int
}

type CustomGroupInfo struct {
	Key  string
	Name string
}

type DrawState struct {
	Items            []SessionItem
	CustomGroups     []CustomGroupInfo
	ActivePaneID     int
	Opacity          float32
	TiledGroups      map[string]bool
	RenamingGroupKey string
	RenameBuffer     string
	VaultEnabled     bool
}

type UIAction struct {
	SelectedPaneID  int
	NewSession      bool
	NewSessionGroup string
	NewCustomGroup  bool
	ToggleTileGroup string
	StartRenameKey  string
	ClosePaneID     int
	OpenSettings    bool
	OpenVault       bool
	SetSessionUI    string
	MovePaneID      int
	MoveToGroupKey  string
	DropSplitPaneID int
	DropPos         rl.Vector2
}

type SessionUI interface {
	Update() bool
	TerminalBounds(screenWidth, screenHeight float32) rl.Rectangle
	GridBounds(screenWidth, screenHeight float32) rl.Rectangle
	Draw(font rl.Font, state DrawState) UIAction
}

func NewSessionUI(mode string) SessionUI {
	if mode == "none" {
		return &HiddenUI{}
	}
	return NewSidebar()
}

// HiddenUI representa o modo sem barra visível (controle 100% por atalhos),
// com uma pill flutuante discreta de 4px de inset para abrir configurações.
type HiddenUI struct{}

func (hiddenUI *HiddenUI) Update() bool { return false }

func (hiddenUI *HiddenUI) TerminalBounds(screenWidth, screenHeight float32) rl.Rectangle {
	return rl.NewRectangle(8, 8, screenWidth-16, screenHeight-16)
}

func (hiddenUI *HiddenUI) GridBounds(screenWidth, screenHeight float32) rl.Rectangle {
	return rl.NewRectangle(8, 8, screenWidth-16, screenHeight-16)
}

func (hiddenUI *HiddenUI) Draw(font rl.Font, state DrawState) UIAction {
	var action UIAction
	sw := float32(rl.GetScreenWidth())
	pill := rl.NewRectangle(sw-96, 4, 92, 24)
	mouse := rl.GetMousePosition()
	hovered := rl.CheckCollisionPointRec(mouse, pill)
	bg := Theme.QuickBar
	if hovered {
		bg = Theme.ChromeActive
	}
	rl.DrawRectangleRounded(pill, 1.0, 12, bg)
	rl.DrawRectangleRoundedLinesEx(pill, 1.0, 12, 1, Theme.OutlineVariant)
	labelFont := FontOr(Typography.Label, font)
	sz := rl.MeasureTextEx(labelFont, "Sessões", TypeLabelSm, TrackLabelSm)
	rl.DrawTextEx(labelFont, "Sessões", rl.NewVector2(pill.X+(pill.Width-sz.X)/2, pill.Y+(pill.Height-sz.Y)/2), TypeLabelSm, TrackLabelSm, Theme.OnQuickBar)
	if hovered && rl.IsMouseButtonPressed(rl.MouseLeftButton) {
		action.OpenSettings = true
	}
	return action
}
