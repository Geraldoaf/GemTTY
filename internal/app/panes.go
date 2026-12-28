package app

import (
	"fmt"
	"gemtty/internal/layout"
	"gemtty/internal/session"
	"gemtty/internal/terminal"
	"gemtty/internal/ui"
	"log"
	"strings"

	rl "gemtty/internal/gfx"
)

func (app *App) buildSessionItems() []ui.SessionItem {
	items := make([]ui.SessionItem, len(app.panes))
	for idx, pane := range app.panes {
		customName := ""
		if pane.customGroupID != "" {
			if group, ok := app.groups[pane.customGroupID]; ok {
				customName = group.customName
			}
		}
		progState, progVal := pane.instance.Progress()
		items[idx] = ui.SessionItem{
			ID:              pane.id,
			Title:           pane.instance.Title(),
			WorkingDir:      pane.instance.WorkingDir(),
			CustomGroupID:   pane.customGroupID,
			CustomGroupName: customName,
			Ungrouped:       pane.ungrouped || !app.cfg.IsAutoGroupByDir(),
			IsBusy:          pane.instance.IsBusy(),
			ProgressState:   progState,
			ProgressValue:   progVal,
		}
	}
	return items
}

func (app *App) syncGroups() bool {
	items := app.buildSessionItems()
	autoDirCounts := ui.CountAutoDirs(items)

	newMembers := make(map[string][]int, len(items))
	newPaneKeys := make(map[int]string, len(items))
	changed := false

	for idx, pane := range app.panes {
		groupKey := ui.ResolveGroupKey(items[idx], autoDirCounts)
		if groupKey == "" {
			groupKey = fmt.Sprintf("pane:%d", pane.id)
		}
		if app.paneGroupKey[pane.id] != groupKey {
			changed = true
		}
		newPaneKeys[pane.id] = groupKey
		newMembers[groupKey] = append(newMembers[groupKey], pane.id)
	}

	area := app.gridBounds()
	for groupKey, memberIDs := range newMembers {
		group, exists := app.groups[groupKey]
		if !exists {
			isCustom := strings.HasPrefix(groupKey, "custom:")
			group = &groupState{
				key:      groupKey,
				isCustom: isCustom,
			}
			app.groups[groupKey] = group
			changed = true
		}
		group.syncMembers(memberIDs, area, app.cfg.PaneGap)
	}

	for groupKey := range app.groups {
		if len(newMembers[groupKey]) == 0 {
			delete(app.groups, groupKey)
			if app.rename.groupKey == groupKey {
				app.rename.groupKey = ""
				app.rename.buffer = ""
			}
			changed = true
		}
	}

	app.groupMembers = newMembers
	app.paneGroupKey = newPaneKeys

	if activeGroup := app.activeGroup(); activeGroup != nil {
		activeGroup.focusedPaneID = app.activePaneID
	}
	return changed
}

func (app *App) activeGroup() *groupState {
	key := app.paneGroupKey[app.activePaneID]
	return app.groups[key]
}

func (app *App) activePane() *paneState {
	return app.paneByID[app.activePaneID]
}

func (app *App) indexOfPane(paneID int) int {
	for idx, pane := range app.panes {
		if pane.id == paneID {
			return idx
		}
	}
	return 0
}

func (app *App) allocatePaneID() int {
	paneID := app.nextPaneID
	app.nextPaneID++
	return paneID
}

func (app *App) resizeAllPanes() {
	area := app.gridBounds()
	for _, group := range app.groups {
		layouts, _ := group.computeLayout(area, app.cfg.PaneGap, group.focusedPaneID)
		if !group.tiled {
			for _, memberID := range app.groupMembers[group.key] {
				if pane := app.paneByID[memberID]; pane != nil {
					cols, rows := app.calcGrid(area)
					pane.instance.Resize(cols, rows)
				}
			}
			continue
		}
		for _, paneLayout := range layouts {
			if pane := app.paneByID[paneLayout.PaneID]; pane != nil {
				cols, rows := app.calcGrid(paneLayout.Rect)
				pane.instance.Resize(cols, rows)
			}
		}
	}
}

func (app *App) spawnPane(customGroupID, workDir string, enableTiling bool) error {
	area := app.gridBounds()
	cols, rows := app.calcGrid(area)
	sess, err := session.Open(session.Options{
		Kind:    session.KindLocal,
		Rows:    rows,
		Cols:    cols,
		Shell:   app.cfg.Shell,
		WorkDir: workDir,
	})
	if err != nil {
		return err
	}

	inst := terminal.NewInstance(sess, cols, rows)
	inst.OnNotification = func(title, body string) {
		if !app.cfg.IsDesktopNotifications() {
			return
		}
		msg := strings.TrimSpace(body)
		if title = strings.TrimSpace(title); title != "" && msg != "" {
			msg = title + ": " + msg
		} else if title != "" {
			msg = title
		}
		if msg != "" {
			app.showToast(msg)
		}
	}
	inst.VT.SetScrollbackMaxLines(app.cfg.ScrollbackLines)
	inst.SetCellSize(app.charWidth, app.charHeight)

	pane := &paneState{
		id:            app.allocatePaneID(),
		instance:      inst,
		customGroupID: customGroupID,
	}
	app.panes = append(app.panes, pane)
	app.paneByID[pane.id] = pane
	app.activePaneID = pane.id
	app.mouse.draggingSplit = nil

	app.syncGroups()
	if enableTiling {
		if group := app.activeGroup(); group != nil {
			group.tiled = true
			group.zoomed = false
		}
	}
	app.resizeAllPanes()
	return nil
}

func (app *App) createCustomGroup() {
	groupKey := fmt.Sprintf("custom:%d", app.nextCustomGroupNum)
	groupName := fmt.Sprintf("Grupo %d", app.nextCustomGroupNum)
	app.nextCustomGroupNum++

	app.groups[groupKey] = &groupState{
		key:        groupKey,
		isCustom:   true,
		customName: groupName,
	}

	workDir := ""
	if active := app.activePane(); active != nil {
		workDir = active.instance.WorkingDir()
	}
	if err := app.spawnPane(groupKey, workDir, false); err != nil {
		delete(app.groups, groupKey)
		log.Println("Erro ao criar grupo:", err)
		return
	}
	app.showToast(groupName + " criado (duplo clique para renomear)")
}

func (app *App) spawnInGroup(groupKey string, enableTiling bool) {
	var customGroupID string
	var workDir string

	if strings.HasPrefix(groupKey, "custom:") {
		customGroupID = groupKey
		if group, ok := app.groups[groupKey]; ok {
			if pane := app.paneByID[group.focusedPaneID]; pane != nil {
				workDir = pane.instance.WorkingDir()
			}
		}
	} else if strings.HasPrefix(groupKey, "dir:") {
		workDir = strings.TrimPrefix(groupKey, "dir:")
	} else if active := app.activePane(); active != nil {
		customGroupID = active.customGroupID
		workDir = active.instance.WorkingDir()
	}

	if err := app.spawnPane(customGroupID, workDir, enableTiling); err != nil {
		log.Println("Erro ao criar sessao no grupo:", err)
	}
}

func (app *App) splitActiveGroupDwindle() {
	groupKey := app.paneGroupKey[app.activePaneID]
	app.spawnInGroup(groupKey, true)
}

func (app *App) toggleGroupTiling(groupKey string) {
	if groupKey == "" {
		return
	}
	group, ok := app.groups[groupKey]
	if !ok {
		return
	}
	group.tiled = !group.tiled
	group.zoomed = false
	if group.focusedPaneID != 0 {
		app.focusPane(group.focusedPaneID)
	}
	app.resizeAllPanes()
	if group.tiled {
		app.showToast("Tiling ativado no grupo")
	} else {
		app.showToast("Modo abas ativado no grupo")
	}
}

func (app *App) focusPane(paneID int) {
	if _, ok := app.paneByID[paneID]; !ok {
		return
	}
	prevID := app.activePaneID
	if prevID != paneID {
		if prev := app.paneByID[prevID]; prev != nil && prev.instance != nil {
			prev.instance.SendFocus(false)
		}
	}
	app.activePaneID = paneID
	app.mouse.draggingSplit = nil
	if group := app.activeGroup(); group != nil {
		group.focusedPaneID = paneID
	}
	if pane := app.activePane(); pane != nil {
		pane.hasLastCursor = false
		if prevID != paneID && pane.instance != nil {
			pane.instance.SendFocus(true)
		}
	}
}

func (app *App) requestClosePane(paneID int) {
	if pane := app.paneByID[paneID]; pane != nil && (app.cfg.ConfirmClose || pane.instance.IsBusy()) {
		app.confirm.closePaneID = paneID
		app.confirm.quit = false
		return
	}
	app.closePaneByID(paneID)
}

func (app *App) closePaneByID(paneID int) {
	if len(app.panes) <= 1 {
		return
	}

	targetIdx := -1
	for idx, pane := range app.panes {
		if pane.id == paneID {
			targetIdx = idx
			break
		}
	}
	if targetIdx < 0 {
		return
	}

	oldGroupKey := app.paneGroupKey[paneID]
	app.panes[targetIdx].instance.Close()
	app.panes = append(app.panes[:targetIdx], app.panes[targetIdx+1:]...)
	delete(app.paneByID, paneID)

	if app.activePaneID == paneID {
		nextID := 0
		for _, memberID := range app.groupMembers[oldGroupKey] {
			if memberID != paneID {
				nextID = memberID
				break
			}
		}
		if nextID == 0 {
			nextIdx := targetIdx
			if nextIdx >= len(app.panes) {
				nextIdx = len(app.panes) - 1
			}
			nextID = app.panes[nextIdx].id
		}
		app.activePaneID = nextID
	}

	app.mouse.draggingSplit = nil
	app.syncGroups()
	app.resizeAllPanes()
}

func (app *App) cycleMemberInActiveGroup(forward bool) {
	group := app.activeGroup()
	if group == nil {
		return
	}
	members := app.groupMembers[group.key]
	if len(members) <= 1 {
		return
	}
	currPos := 0
	for idx, memberID := range members {
		if memberID == app.activePaneID {
			currPos = idx
			break
		}
	}
	step := 1
	if !forward {
		step = -1
	}
	nextPos := (currPos + step + len(members)) % len(members)
	app.focusPane(members[nextPos])
}

func (app *App) dropPaneOntoTerminal(draggedPaneID int, dropPos rl.Vector2) bool {
	draggedPane := app.paneByID[draggedPaneID]
	if draggedPane == nil {
		return false
	}
	termBounds := app.terminalBounds()
	if !rl.CheckCollisionPointRec(dropPos, termBounds) {
		return false
	}
	targetGroup := app.activeGroup()
	if targetGroup == nil {
		return false
	}
	paneLayouts, _ := targetGroup.computeLayout(termBounds, app.cfg.PaneGap, app.activePaneID)

	var targetPaneID int
	var targetRect rl.Rectangle
	for _, p := range paneLayouts {
		if rl.CheckCollisionPointRec(dropPos, p.Rect) {
			targetPaneID = p.PaneID
			targetRect = p.Rect
			break
		}
	}
	if targetPaneID == 0 || targetPaneID == draggedPaneID {
		return false
	}

	zone := computeSplitDropZone(targetRect, dropPos)
	if zone == dropZoneNone {
		return false
	}

	// Ensure draggedPane and targetGroup share the same group so syncGroups keeps them together.
	oldGroupKey := app.paneGroupKey[draggedPaneID]
	if targetGroup.isCustom {
		draggedPane.customGroupID = targetGroup.key
	} else if oldGroupKey != targetGroup.key {
		app.nextCustomGroupNum++
		newKey := fmt.Sprintf("custom:%d", app.nextCustomGroupNum)
		newGroup := &groupState{
			key:           newKey,
			isCustom:      true,
			customName:    fmt.Sprintf("Workspace %d", app.nextCustomGroupNum),
			tiled:         true,
			root:          targetGroup.root,
			focusedPaneID: targetPaneID,
		}
		for _, p := range app.panes {
			if app.paneGroupKey[p.id] == targetGroup.key {
				p.customGroupID = newKey
			}
		}
		draggedPane.customGroupID = newKey
		app.groups[newKey] = newGroup
		targetGroup.root = nil
		targetGroup = newGroup
	}

	// Detach draggedPaneID from its previous layout tree (or current tree if already in targetGroup).
	if oldGroup, ok := app.groups[oldGroupKey]; ok && oldGroup != nil && oldGroup != targetGroup {
		var nextFocus int
		oldGroup.root, nextFocus, _ = layout.RemovePane(oldGroup.root, draggedPaneID)
		if oldGroup.focusedPaneID == draggedPaneID {
			oldGroup.focusedPaneID = nextFocus
		}
	}
	targetGroup.root, _, _ = layout.RemovePane(targetGroup.root, draggedPaneID)
	if targetGroup.root == nil {
		targetGroup.root = layout.NewLeaf(targetPaneID)
	}

	nextRoot, ok := splitInsertOnSide(targetGroup.root, targetPaneID, draggedPaneID, zone)
	if !ok {
		return false
	}
	targetGroup.root = nextRoot
	targetGroup.tiled = true
	targetGroup.zoomed = false
	targetGroup.focusedPaneID = draggedPaneID

	app.syncGroups()
	app.focusPane(draggedPaneID)
	app.resizeAllPanes()
	app.showToast("Tela dividida")
	return true
}
