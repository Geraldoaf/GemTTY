package ui

import (
	"hash/fnv"
	"os"
	"path/filepath"
	"strings"

	rl "gemtty/internal/gfx"
)

type SessionGroup struct {
	Key        string
	Label      string
	IsCustom   bool
	IsTiled    bool
	WorkingDir string
	Color      rl.Color
	MemberPos  []int
	HasActive  bool
}

type SessionEntry struct {
	IsGroup bool
	Group   SessionGroup
	ItemPos int
	Item    SessionItem
}

var groupPalette = [6]rl.Color{
	rl.NewColor(0x60, 0xA5, 0xFA, 255), // folder-blue
	rl.NewColor(0x34, 0xD3, 0x99, 255), // folder-green
	rl.NewColor(0xA7, 0x8B, 0xFA, 255), // folder-purple
	rl.NewColor(0xFB, 0xBF, 0x24, 255), // tertiary/warning
	rl.NewColor(0x9D, 0xD2, 0xB6, 255), // secondary
	rl.NewColor(0xFF, 0xB4, 0xAB, 255), // error
}

func ResolveGroupKey(item SessionItem, autoDirCounts map[string]int) string {
	if item.CustomGroupID != "" {
		return item.CustomGroupID
	}
	if item.Ungrouped {
		return ""
	}
	normDir := normalizeWorkingDir(item.WorkingDir)
	if normDir != "" && autoDirCounts[normDir] >= 2 {
		return "dir:" + normDir
	}
	return ""
}

func CountAutoDirs(items []SessionItem) map[string]int {
	counts := make(map[string]int, len(items))
	for _, item := range items {
		if item.CustomGroupID != "" || item.Ungrouped {
			continue
		}
		normDir := normalizeWorkingDir(item.WorkingDir)
		if normDir != "" {
			counts[normDir]++
		}
	}
	return counts
}

func buildSessionEntries(items []SessionItem, activePaneID int, tiledGroups map[string]bool) []SessionEntry {
	autoDirCounts := CountAutoDirs(items)
	groupMembers := make(map[string][]int, len(items))
	itemGroupKeys := make([]string, len(items))

	for itemPos, item := range items {
		groupKey := ResolveGroupKey(item, autoDirCounts)
		itemGroupKeys[itemPos] = groupKey
		if groupKey != "" {
			groupMembers[groupKey] = append(groupMembers[groupKey], itemPos)
		}
	}

	emittedGroups := make(map[string]bool, len(groupMembers))
	entries := make([]SessionEntry, 0, len(items))

	for itemPos, item := range items {
		groupKey := itemGroupKeys[itemPos]
		if groupKey != "" {
			if emittedGroups[groupKey] {
				continue
			}
			emittedGroups[groupKey] = true

			members := groupMembers[groupKey]
			hasActive := false
			for _, memberPos := range members {
				if items[memberPos].ID == activePaneID {
					hasActive = true
					break
				}
			}

			isCustom := item.CustomGroupID != ""
			normDir := normalizeWorkingDir(item.WorkingDir)
			label := formatFolderLabel(normDir)
			if isCustom {
				label = strings.TrimSpace(item.CustomGroupName)
				if label == "" {
					label = "Grupo"
				}
			}

			entries = append(entries, SessionEntry{
				IsGroup: true,
				Group: SessionGroup{
					Key:        groupKey,
					Label:      label,
					IsCustom:   isCustom,
					IsTiled:    tiledGroups[groupKey],
					WorkingDir: normDir,
					Color:      groupAccentColor(groupKey),
					MemberPos:  members,
					HasActive:  hasActive,
				},
			})
			continue
		}

		entries = append(entries, SessionEntry{
			IsGroup: false,
			ItemPos: itemPos,
			Item:    item,
		})
	}

	return entries
}

func pruneCollapsedGroups(collapsed map[string]bool, entries []SessionEntry) {
	if len(collapsed) == 0 {
		return
	}
	activeGroups := make(map[string]bool, len(entries))
	for _, entry := range entries {
		if entry.IsGroup {
			activeGroups[entry.Group.Key] = true
		}
	}
	for groupKey := range collapsed {
		if !activeGroups[groupKey] {
			delete(collapsed, groupKey)
		}
	}
}

func normalizeWorkingDir(dir string) string {
	trimmed := strings.TrimSpace(dir)
	if trimmed == "" {
		return ""
	}
	return filepath.Clean(trimmed)
}

func formatFolderLabel(dir string) string {
	if dir == "" {
		return "Pasta"
	}
	if homeDir, err := os.UserHomeDir(); err == nil && homeDir != "" {
		if dir == filepath.Clean(homeDir) {
			return "~"
		}
	}
	if dir == "/" {
		return "/"
	}
	base := filepath.Base(dir)
	if base == "" || base == "." {
		return dir
	}
	return base
}

func groupAccentColor(groupKey string) rl.Color {
	hasher := fnv.New32a()
	_, _ = hasher.Write([]byte(groupKey))
	colorIdx := int(hasher.Sum32()) % len(groupPalette)
	return groupPalette[colorIdx]
}

func truncateLabel(text string, maxRunes int) string {
	runes := []rune(text)
	if len(runes) <= maxRunes {
		return text
	}
	if maxRunes <= 3 {
		return string(runes[:maxRunes])
	}
	return string(runes[:maxRunes-3]) + "..."
}
