package app

import (
	"os"

	rl "gemtty/internal/gfx"
)

func (app *App) availableShaderNames() []string {
	var names []string
	for _, p := range app.shaderPresets {
		if p.label == "Desligada" || p.label == "Config" || len(p.paths) == 0 {
			continue
		}
		names = append(names, p.label)
	}
	return names
}

func (app *App) findShaderPath(name string) string {
	if name == "" {
		return ""
	}
	for _, p := range app.shaderPresets {
		if p.label == name && len(p.paths) > 0 {
			return p.paths[0]
		}
	}
	return ""
}

func (app *App) syncOneRegionShader(name string, curName *string, curShader *rl.Shader, curEffectID *uint32) {
	if name == *curName {
		return
	}
	if *curEffectID != 0 {
		rl.DestroyPostEffect(*curEffectID)
		*curEffectID = 0
	}
	if curShader.ID != 0 {
		rl.UnloadShader(*curShader)
		*curShader = rl.Shader{}
	}
	*curName = name
	if name == "" {
		return
	}
	path := app.findShaderPath(name)
	if path == "" {
		return
	}
	src, err := os.ReadFile(path)
	if err != nil {
		return
	}
	sh := rl.LoadShaderFromMemory("", string(src))
	if sh.ID == 0 {
		return
	}
	effID := rl.CreatePostEffectFromShader(sh)
	if effID == 0 {
		rl.UnloadShader(sh)
		return
	}
	*curShader = sh
	*curEffectID = effID
}

func (app *App) syncRegionShaders() {
	app.syncOneRegionShader(app.cfg.TerminalShader, &app.termEffectName, &app.termEffectShader, &app.termEffectID)
	app.syncOneRegionShader(app.cfg.SidebarShader, &app.sidebarEffectName, &app.sidebarEffectShader, &app.sidebarEffectID)
}

func (app *App) releaseRegionShaders() {
	if app.termEffectID != 0 {
		rl.DestroyPostEffect(app.termEffectID)
		app.termEffectID = 0
	}
	if app.termEffectShader.ID != 0 {
		rl.UnloadShader(app.termEffectShader)
		app.termEffectShader = rl.Shader{}
	}
	if app.sidebarEffectID != 0 {
		rl.DestroyPostEffect(app.sidebarEffectID)
		app.sidebarEffectID = 0
	}
	if app.sidebarEffectShader.ID != 0 {
		rl.UnloadShader(app.sidebarEffectShader)
		app.sidebarEffectShader = rl.Shader{}
	}
}
