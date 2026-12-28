package app

import (
	"gemtty/internal/layout"
	"gemtty/internal/terminal"

	rl "gemtty/internal/gfx"
)

type paneState struct {
	id             int
	instance       *terminal.Instance
	customGroupID  string
	ungrouped      bool
	lastCursorRect rl.Rectangle
	prevCursorRect rl.Rectangle
	cursorMoveTime float32
	hasLastCursor  bool
}

type groupState struct {
	key           string
	isCustom      bool
	customName    string
	tiled         bool
	zoomed        bool
	root          *layout.Node
	focusedPaneID int
}

func (group *groupState) syncMembers(memberIDs []int, area rl.Rectangle, gap float32) {
	if len(memberIDs) == 0 {
		group.root = nil
		group.focusedPaneID = 0
		group.zoomed = false
		return
	}

	memberSet := make(map[int]bool, len(memberIDs))
	for _, paneID := range memberIDs {
		memberSet[paneID] = true
	}

	// Remove folhas que saíram do grupo (por cd ou fechamento)
	existingLeaves := collectLeafIDs(group.root)
	for _, leafID := range existingLeaves {
		if !memberSet[leafID] {
			var nextFocus int
			group.root, nextFocus, _ = layout.RemovePane(group.root, leafID)
			if group.focusedPaneID == leafID {
				group.focusedPaneID = nextFocus
			}
		}
	}

	// Garante foco válido dentro do grupo
	if !memberSet[group.focusedPaneID] {
		group.focusedPaneID = memberIDs[0]
	}

	// Adiciona novos membros à árvore BSP via split dwindle
	presentSet := make(map[int]bool, len(memberIDs))
	for _, leafID := range collectLeafIDs(group.root) {
		presentSet[leafID] = true
	}
	for _, paneID := range memberIDs {
		if presentSet[paneID] {
			continue
		}
		if group.root == nil {
			group.root = layout.NewLeaf(paneID)
		} else {
			targetID := group.focusedPaneID
			if !presentSet[targetID] {
				targetID = layout.FirstPaneID(group.root)
			}
			group.root, _ = layout.SplitDwindle(group.root, targetID, paneID, area, gap)
		}
		presentSet[paneID] = true
	}

	if len(memberIDs) <= 1 {
		group.zoomed = false
	}
}

func (group *groupState) computeLayout(area rl.Rectangle, gap float32, activePaneID int) ([]layout.PaneBounds, []layout.SplitGap) {
	if !group.tiled || group.zoomed || group.root == nil || group.root.IsLeaf() {
		targetID := activePaneID
		if targetID == 0 {
			targetID = group.focusedPaneID
		}
		return []layout.PaneBounds{{
			PaneID: targetID,
			Rect:   area,
		}}, nil
	}
	return layout.ComputeLayout(group.root, area, gap)
}

func (group *groupState) paneRect(area rl.Rectangle, gap float32, targetPaneID int) rl.Rectangle {
	panes, _ := group.computeLayout(area, gap, targetPaneID)
	for _, pane := range panes {
		if pane.PaneID == targetPaneID {
			return pane.Rect
		}
	}
	return area
}

func collectLeafIDs(node *layout.Node) []int {
	if node == nil {
		return nil
	}
	if node.IsLeaf() {
		return []int{node.PaneID}
	}
	left := collectLeafIDs(node.First)
	right := collectLeafIDs(node.Second)
	return append(left, right...)
}

type splitDropZone int

const (
	dropZoneNone splitDropZone = iota
	dropZoneLeft
	dropZoneRight
	dropZoneTop
	dropZoneBottom
)

func computeSplitDropZone(rect rl.Rectangle, pos rl.Vector2) splitDropZone {
	if rect.Width <= 0 || rect.Height <= 0 {
		return dropZoneNone
	}
	nx := (pos.X - rect.X) / rect.Width
	ny := (pos.Y - rect.Y) / rect.Height
	if nx < 0 {
		nx = 0
	} else if nx > 1 {
		nx = 1
	}
	if ny < 0 {
		ny = 0
	} else if ny > 1 {
		ny = 1
	}

	dLeft := nx
	dRight := 1 - nx
	dTop := ny
	dBottom := 1 - ny

	minD := dLeft
	zone := dropZoneLeft
	if dRight < minD {
		minD = dRight
		zone = dropZoneRight
	}
	if dTop < minD {
		minD = dTop
		zone = dropZoneTop
	}
	if dBottom < minD {
		zone = dropZoneBottom
	}
	return zone
}

func dropZonePreviewRect(rect rl.Rectangle, zone splitDropZone) rl.Rectangle {
	switch zone {
	case dropZoneLeft:
		return rl.NewRectangle(rect.X, rect.Y, rect.Width*0.5, rect.Height)
	case dropZoneRight:
		return rl.NewRectangle(rect.X+rect.Width*0.5, rect.Y, rect.Width*0.5, rect.Height)
	case dropZoneTop:
		return rl.NewRectangle(rect.X, rect.Y, rect.Width, rect.Height*0.5)
	case dropZoneBottom:
		return rl.NewRectangle(rect.X, rect.Y+rect.Height*0.5, rect.Width, rect.Height*0.5)
	default:
		return rect
	}
}

func splitInsertOnSide(root *layout.Node, targetPaneID, newPaneID int, zone splitDropZone) (*layout.Node, bool) {
	axis := layout.AxisVertical
	if zone == dropZoneTop || zone == dropZoneBottom {
		axis = layout.AxisHorizontal
	}
	nextRoot, ok := layout.SplitAxis(root, targetPaneID, newPaneID, axis)
	if !ok {
		return root, false
	}
	if zone == dropZoneLeft || zone == dropZoneTop {
		layout.SwapParentChildren(nextRoot, targetPaneID)
	}
	return nextRoot, true
}
