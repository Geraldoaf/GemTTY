package ui

import (
	"fmt"
	"gemtty/internal/vault"
	"strings"
	"unicode/utf8"

	rl "gemtty/internal/gfx"
)

type VaultModal struct {
	Open           bool
	Floating       bool
	Adding         bool
	Busy           bool
	MasterInput    string
	NameInput      string
	SecretInput    string
	FilterInput    string
	FilterFocused  bool
	OnlyFavorites  bool
	FocusField     int // 0 = name, 1 = secret
	SelectedIdx    int
	ErrorMsg       string
	Revealed       map[string]bool
	ScrollY        float32
	maxScroll      float32
	maxScrollKnown bool
}

type VaultAction struct {
	UnlockMaster string
	SaveEntry    *vault.Entry
	DeleteName   string
	FillEntry    *vault.Entry
	LockVault    bool
	Close        bool
}

func NewVaultModal() *VaultModal {
	return &VaultModal{
		Revealed: make(map[string]bool),
	}
}

func (m *VaultModal) Toggle() {
	if m.Open && m.Floating {
		m.Floating = false
		m.FilterFocused = false
		m.ErrorMsg = ""
		return
	}
	m.Open = !m.Open
	m.Floating = false
	m.ErrorMsg = ""
	m.Adding = false
	m.FilterFocused = false
	m.MasterInput = ""
	m.NameInput = ""
	m.SecretInput = ""
}

// OpenFloating opens the compact bottom floating prompt with search bar and "Abrir cofre" button.
func (m *VaultModal) OpenFloating() {
	m.Open = true
	m.Floating = true
	m.Adding = false
	m.FilterInput = ""
	m.FilterFocused = true
	m.SelectedIdx = 0
	m.ErrorMsg = ""
}

func popLastRune(s string) string {
	if len(s) == 0 {
		return s
	}
	_, size := utf8.DecodeLastRuneInString(s)
	return s[:len(s)-size]
}

func readTypedChars(target *string) {
	for key := rl.GetCharPressed(); key > 0; key = rl.GetCharPressed() {
		if key >= 32 {
			*target += string(key)
		}
	}
}

func (m *VaultModal) filterEntries(entries []vault.Entry) []vault.Entry {
	q := strings.ToLower(strings.TrimSpace(m.FilterInput))
	favs := make([]vault.Entry, 0, len(entries))
	rest := make([]vault.Entry, 0, len(entries))
	for _, e := range entries {
		if !m.Floating && m.OnlyFavorites && !e.Favorite {
			continue
		}
		if q != "" && !strings.Contains(strings.ToLower(e.Name), q) {
			continue
		}
		if e.Favorite {
			favs = append(favs, e)
		} else {
			rest = append(rest, e)
		}
	}
	return append(favs, rest...)
}

func (m *VaultModal) HandleInput(unlocked bool, entries []vault.Entry) VaultAction {
	var act VaultAction
	if !m.Open {
		return act
	}

	if rl.IsKeyPressed(rl.KeyEscape) {
		if m.Adding {
			m.Adding = false
			m.NameInput = ""
			m.SecretInput = ""
			m.ErrorMsg = ""
			return act
		}
		if m.Floating && unlocked && !m.Adding {
			readTypedChars(&m.FilterInput)
			if rl.IsKeyPressed(rl.KeyBackspace) || rl.IsKeyPressedRepeat(rl.KeyBackspace) {
				m.FilterInput = popLastRune(m.FilterInput)
				m.SelectedIdx = 0
			}
			filtered := m.filterEntries(entries)
			if len(filtered) > 0 {
				if rl.IsKeyPressed(rl.KeyDown) {
					m.SelectedIdx = (m.SelectedIdx + 1) % len(filtered)
				}
				if rl.IsKeyPressed(rl.KeyUp) {
					m.SelectedIdx = (m.SelectedIdx - 1 + len(filtered)) % len(filtered)
				}
				if rl.IsKeyPressed(rl.KeyEnter) || rl.IsKeyPressed(rl.KeyKpEnter) {
					if m.SelectedIdx >= 0 && m.SelectedIdx < len(filtered) {
						e := filtered[m.SelectedIdx]
						act.FillEntry = &e
						return act
					}
				}
			}
			return act
		}

		if m.FilterFocused {
			m.FilterFocused = false
			return act
		}
		m.Open = false
		m.MasterInput = ""
		m.ErrorMsg = ""
		act.Close = true
		return act
	}

	if !unlocked {
		if m.Busy {
			return act
		}
		readTypedChars(&m.MasterInput)
		if rl.IsKeyPressed(rl.KeyBackspace) || rl.IsKeyPressedRepeat(rl.KeyBackspace) {
			m.MasterInput = popLastRune(m.MasterInput)
		}
		if rl.IsKeyPressed(rl.KeyEnter) || rl.IsKeyPressed(rl.KeyKpEnter) {
			act.UnlockMaster = m.MasterInput
			m.MasterInput = ""
		}
		return act
	}

	if m.Adding {
		if rl.IsKeyPressed(rl.KeyTab) {
			m.FocusField = (m.FocusField + 1) % 2
		}
		if m.FocusField == 0 {
			readTypedChars(&m.NameInput)
			if rl.IsKeyPressed(rl.KeyBackspace) || rl.IsKeyPressedRepeat(rl.KeyBackspace) {
				m.NameInput = popLastRune(m.NameInput)
			}
		} else {
			readTypedChars(&m.SecretInput)
			if rl.IsKeyPressed(rl.KeyBackspace) || rl.IsKeyPressedRepeat(rl.KeyBackspace) {
				m.SecretInput = popLastRune(m.SecretInput)
			}
		}
		if rl.IsKeyPressed(rl.KeyEnter) || rl.IsKeyPressed(rl.KeyKpEnter) {
			name := strings.TrimSpace(m.NameInput)
			if name != "" && m.SecretInput != "" {
				act.SaveEntry = &vault.Entry{
					Name:      name,
					Secret:    m.SecretInput,
					SendEnter: true,
				}
				m.Adding = false
				m.NameInput = ""
				m.SecretInput = ""
			} else {
				m.ErrorMsg = "Preencha nome e senha"
			}
		}
		return act
	}

	if m.Floating && unlocked && !m.Adding {
		readTypedChars(&m.FilterInput)
		if rl.IsKeyPressed(rl.KeyBackspace) || rl.IsKeyPressedRepeat(rl.KeyBackspace) {
			m.FilterInput = popLastRune(m.FilterInput)
			m.SelectedIdx = 0
		}
		filtered := m.filterEntries(entries)
		if len(filtered) > 0 {
			if rl.IsKeyPressed(rl.KeyDown) {
				m.SelectedIdx = (m.SelectedIdx + 1) % len(filtered)
			}
			if rl.IsKeyPressed(rl.KeyUp) {
				m.SelectedIdx = (m.SelectedIdx - 1 + len(filtered)) % len(filtered)
			}
			if rl.IsKeyPressed(rl.KeyEnter) || rl.IsKeyPressed(rl.KeyKpEnter) {
				if m.SelectedIdx >= 0 && m.SelectedIdx < len(filtered) {
					e := filtered[m.SelectedIdx]
					act.FillEntry = &e
					return act
				}
			}
		}
		return act
	}

	if m.FilterFocused {
		readTypedChars(&m.FilterInput)
		if rl.IsKeyPressed(rl.KeyBackspace) || rl.IsKeyPressedRepeat(rl.KeyBackspace) {
			m.FilterInput = popLastRune(m.FilterInput)
		}
		if rl.IsKeyPressed(rl.KeyEnter) || rl.IsKeyPressed(rl.KeyKpEnter) {
			m.FilterFocused = false
		}
		return act
	}

	filtered := m.filterEntries(entries)
	if len(filtered) > 0 {
		if rl.IsKeyPressed(rl.KeyDown) {
			m.SelectedIdx = (m.SelectedIdx + 1) % len(filtered)
		}
		if rl.IsKeyPressed(rl.KeyUp) {
			m.SelectedIdx = (m.SelectedIdx - 1 + len(filtered)) % len(filtered)
		}
		if rl.IsKeyPressed(rl.KeyEnter) || rl.IsKeyPressed(rl.KeyKpEnter) {
			if m.SelectedIdx >= 0 && m.SelectedIdx < len(filtered) {
				e := filtered[m.SelectedIdx]
				act.FillEntry = &e
				return act
			}
		}
		if rl.IsKeyPressed(rl.KeyDelete) {
			if m.SelectedIdx >= 0 && m.SelectedIdx < len(filtered) {
				act.DeleteName = filtered[m.SelectedIdx].Name
				if m.SelectedIdx > 0 && m.SelectedIdx >= len(filtered)-1 {
					m.SelectedIdx--
				}
				return act
			}
		}
	}

	if rl.IsKeyPressed(rl.KeyN) || rl.IsKeyPressed(rl.KeyEqual) || rl.IsKeyPressed(rl.KeyKpAdd) {
		m.Adding = true
		m.FocusField = 0
		m.ErrorMsg = ""
	}

	return act
}

func (m *VaultModal) Draw(font rl.Font, bounds rl.Rectangle, exists, unlocked bool, entries []vault.Entry) VaultAction {
	var act VaultAction
	if !m.Open {
		return act
	}
	if m.Revealed == nil {
		m.Revealed = make(map[string]bool)
	}

	mouse := rl.GetMousePosition()
	headFont := FontOr(Typography.Heading, font)
	bodyFont := FontOr(Typography.Body, font)
	labelFont := FontOr(Typography.Label, font)
	monoFont := FontOr(Typography.MonoMedium, font)

	padX := float32(28)
	innerW := bounds.Width - padX*2
	if innerW > 880 {
		innerW = 880
	}
	baseX := bounds.X + (bounds.Width-innerW)*0.5
	rightEdge := baseX + innerW

	// Header row
	headerY := bounds.Y + 24
	rl.DrawTextEx(headFont, "Cofre de senhas", rl.NewVector2(baseX, headerY), TypeHeadlineLg, TrackHeadlineLg, Theme.OnChromeFrame)

	titleSz := rl.MeasureTextEx(headFont, "Cofre de senhas", TypeHeadlineLg, TrackHeadlineLg)
	badgeLabel := fmt.Sprintf("%d segredos", len(entries))
	if len(entries) == 1 {
		badgeLabel = "1 segredo"
	}
	bSz := rl.MeasureTextEx(labelFont, badgeLabel, TypeLabelSm, 0)
	badgeRect := rl.NewRectangle(baseX+titleSz.X+12, headerY+3, bSz.X+16, 22)
	rl.DrawRectangleRounded(badgeRect, 1.0, 10, Theme.SurfaceContainerHigh)
	rl.DrawRectangleRoundedLinesEx(badgeRect, 1.0, 10, 1, Theme.OutlineVariant)
	rl.DrawTextEx(labelFont, badgeLabel, rl.NewVector2(badgeRect.X+8, badgeRect.Y+(badgeRect.Height-bSz.Y)/2), TypeLabelSm, 0, Theme.OnChromeMuted)

	rl.DrawTextEx(bodyFont, "Criptografia local Argon2id · AES-256-GCM", rl.NewVector2(baseX, headerY+29), TypeBodySm, 0, Theme.OnChromeMuted)

	closeBtn := rl.NewRectangle(rightEdge-74, headerY+4, 74, 32)
	if DrawButton(labelFont, closeBtn, "Fechar", false, rl.CheckCollisionPointRec(mouse, closeBtn)) {
		m.Open = false
		m.MasterInput = ""
		m.ErrorMsg = ""
		act.Close = true
		return act
	}

	if unlocked && !m.Adding {
		newBtn := rl.NewRectangle(closeBtn.X-154, headerY+4, 144, 32)
		if DrawButton(labelFont, newBtn, "+ Nova credencial", true, rl.CheckCollisionPointRec(mouse, newBtn)) {
			m.Adding = true
			m.FilterFocused = false
			m.FocusField = 0
			m.ErrorMsg = ""
		}

		filterRect := rl.NewRectangle(newBtn.X-220, headerY+4, 210, 32)
		DrawInputBox(bodyFont, filterRect, m.FilterInput, "Filtrar chave...", m.FilterFocused, false)
		if rl.IsMouseButtonPressed(rl.MouseLeftButton) {
			m.FilterFocused = rl.CheckCollisionPointRec(mouse, filterRect)
		}
	}

	// Sub-bar
	subY := headerY + 58
	if unlocked && !m.Adding {
		allLabel := "Todos"
		allSz := rl.MeasureTextEx(labelFont, allLabel, TypeLabelSm, TrackLabelSm)
		allRect := rl.NewRectangle(baseX, subY, allSz.X+24, 26)
		allHover := rl.CheckCollisionPointRec(mouse, allRect)
		allTextCol := Theme.OnChromeMuted
		if !m.OnlyFavorites {
			rl.DrawRectangleRounded(allRect, 1.0, 10, Theme.ChromeActive)
			allTextCol = Theme.OnChromeActive
		} else if allHover {
			rl.DrawRectangleRounded(allRect, 1.0, 10, Theme.ChromeHover)
			allTextCol = Theme.OnChromeFrame
		}
		rl.DrawTextEx(labelFont, allLabel, rl.NewVector2(allRect.X+12, allRect.Y+(allRect.Height-allSz.Y)/2), TypeLabelSm, TrackLabelSm, allTextCol)
		if allHover && rl.IsMouseButtonPressed(rl.MouseLeftButton) {
			m.OnlyFavorites = false
			m.SelectedIdx = 0
		}

		favLabel := "Favoritas"
		favSz := rl.MeasureTextEx(labelFont, favLabel, TypeLabelSm, TrackLabelSm)
		favRect := rl.NewRectangle(allRect.X+allRect.Width+8, subY, favSz.X+24, 26)
		favHover := rl.CheckCollisionPointRec(mouse, favRect)
		favTextCol := Theme.OnChromeMuted
		if m.OnlyFavorites {
			rl.DrawRectangleRounded(favRect, 1.0, 10, Theme.ChromeActive)
			favTextCol = Theme.OnChromeActive
		} else if favHover {
			rl.DrawRectangleRounded(favRect, 1.0, 10, Theme.ChromeHover)
			favTextCol = Theme.OnChromeFrame
		}
		rl.DrawTextEx(labelFont, favLabel, rl.NewVector2(favRect.X+12, favRect.Y+(favRect.Height-favSz.Y)/2), TypeLabelSm, TrackLabelSm, favTextCol)
		if favHover && rl.IsMouseButtonPressed(rl.MouseLeftButton) {
			m.OnlyFavorites = true
			m.SelectedIdx = 0
		}

		lockLabel := "Bloquear cofre"
		lSz := rl.MeasureTextEx(labelFont, lockLabel, TypeLabelSm, 0)
		lockRect := rl.NewRectangle(rightEdge-lSz.X-16, subY, lSz.X+16, 26)
		lockHover := rl.CheckCollisionPointRec(mouse, lockRect)
		if lockHover {
			rl.DrawRectangleRounded(lockRect, roundnessForRadius(lockRect, 6), 6, Theme.ChromeHover)
		}
		rl.DrawTextEx(labelFont, lockLabel, rl.NewVector2(lockRect.X+8, lockRect.Y+(lockRect.Height-lSz.Y)/2), TypeLabelSm, 0, Theme.Warning)
		if lockHover && rl.IsMouseButtonPressed(rl.MouseLeftButton) {
			act.LockVault = true
		}
	}

	divY := subY + 38
	rl.DrawLineEx(rl.NewVector2(bounds.X, divY), rl.NewVector2(bounds.X+bounds.Width, divY), 1, Theme.OutlineVariant)

	contentRect := rl.NewRectangle(bounds.X, divY+1, bounds.Width, bounds.Y+bounds.Height-divY-1)

	// Locked state
	if !unlocked {
		cardW := float32(440)
		if cardW > innerW {
			cardW = innerW
		}
		cardH := float32(210)
		card := rl.NewRectangle(bounds.X+(bounds.Width-cardW)*0.5, contentRect.Y+48, cardW, cardH)
		drawSettingsCardBg(card)

		title := "Desbloquear cofre"
		if !exists {
			title = "Criar cofre de senhas"
		}
		rl.DrawTextEx(headFont, title, rl.NewVector2(card.X+24, card.Y+24), TypeHeadlineMd, TrackHeadlineMd, Theme.OnChromeFrame)
		rl.DrawTextEx(bodyFont, "Senha mestra", rl.NewVector2(card.X+24, card.Y+66), TypeBodyMd, 0, Theme.OnChromeMuted)

		inputBox := rl.NewRectangle(card.X+24, card.Y+88, card.Width-48, 38)
		DrawInputBox(bodyFont, inputBox, m.MasterInput, "Digite a senha mestra", !m.Busy, true)

		if m.Busy {
			rl.DrawTextEx(bodyFont, "Desbloqueando...", rl.NewVector2(card.X+24, card.Y+138), TypeBodyMd, 0, Theme.Primary)
		} else if m.ErrorMsg != "" {
			rl.DrawTextEx(bodyFont, m.ErrorMsg, rl.NewVector2(card.X+24, card.Y+138), TypeBodyMd, 0, Theme.Error)
		}

		kx := DrawKeycap(bodyFont, card.X+24, card.Y+card.Height-36, "Enter", "confirmar")
		DrawKeycap(bodyFont, kx, card.Y+card.Height-36, "Esc", "fechar")
		return act
	}

	// Adding state
	if m.Adding {
		cardW := float32(460)
		if cardW > innerW {
			cardW = innerW
		}
		cardH := float32(280)
		card := rl.NewRectangle(bounds.X+(bounds.Width-cardW)*0.5, contentRect.Y+36, cardW, cardH)
		drawSettingsCardBg(card)

		rl.DrawTextEx(headFont, "Nova credencial", rl.NewVector2(card.X+24, card.Y+22), TypeHeadlineMd, TrackHeadlineMd, Theme.OnChromeFrame)
		rl.DrawTextEx(bodyFont, "Nome (ex: PG_PROD_PASSWORD)", rl.NewVector2(card.X+24, card.Y+62), TypeBodyMd, 0, Theme.OnChromeMuted)
		box1 := rl.NewRectangle(card.X+24, card.Y+84, card.Width-48, 36)
		DrawInputBox(monoFont, box1, m.NameInput, "Nome da credencial", m.FocusField == 0, false)
		if rl.IsMouseButtonPressed(rl.MouseLeftButton) && rl.CheckCollisionPointRec(mouse, box1) {
			m.FocusField = 0
		}

		rl.DrawTextEx(bodyFont, "Senha", rl.NewVector2(card.X+24, card.Y+132), TypeBodyMd, 0, Theme.OnChromeMuted)
		box2 := rl.NewRectangle(card.X+24, card.Y+154, card.Width-48, 36)
		DrawInputBox(monoFont, box2, m.SecretInput, "Senha", m.FocusField == 1, true)
		if rl.IsMouseButtonPressed(rl.MouseLeftButton) && rl.CheckCollisionPointRec(mouse, box2) {
			m.FocusField = 1
		}

		if m.ErrorMsg != "" {
			rl.DrawTextEx(bodyFont, m.ErrorMsg, rl.NewVector2(card.X+24, card.Y+200), TypeBodyMd, 0, Theme.Error)
		}

		cancelBtn := rl.NewRectangle(card.X+card.Width-24-198, card.Y+card.Height-48, 92, 32)
		saveBtn := rl.NewRectangle(card.X+card.Width-24-96, card.Y+card.Height-48, 96, 32)
		if DrawButton(labelFont, cancelBtn, "Cancelar", false, rl.CheckCollisionPointRec(mouse, cancelBtn)) {
			m.Adding = false
			m.NameInput = ""
			m.SecretInput = ""
			m.ErrorMsg = ""
		}
		if DrawButton(labelFont, saveBtn, "Salvar", true, rl.CheckCollisionPointRec(mouse, saveBtn)) {
			name := strings.TrimSpace(m.NameInput)
			if name != "" && m.SecretInput != "" {
				act.SaveEntry = &vault.Entry{
					Name:      name,
					Secret:    m.SecretInput,
					SendEnter: true,
				}
				m.Adding = false
				m.NameInput = ""
				m.SecretInput = ""
			} else {
				m.ErrorMsg = "Preencha nome e senha"
			}
		}
		return act
	}

	// Scrollable entries list
	filtered := m.filterEntries(entries)
	if rl.CheckCollisionPointRec(mouse, contentRect) {
		if wheel := rl.GetMouseWheelMove(); wheel != 0 {
			m.ScrollY -= wheel * 34
			if m.ScrollY < 0 {
				m.ScrollY = 0
			}
			if m.maxScrollKnown && m.ScrollY > m.maxScroll {
				m.ScrollY = m.maxScroll
			}
		}
	}

	const rowH = float32(64)
	const rowGap = float32(10)

	rl.BeginScissorMode(int32(contentRect.X), int32(contentRect.Y), int32(contentRect.Width), int32(contentRect.Height))
	y := contentRect.Y + 20 - m.ScrollY
	if len(filtered) == 0 {
		msg := "Nenhuma credencial salva. Clique em \"+ Nova credencial\" para adicionar."
		if strings.TrimSpace(m.FilterInput) != "" {
			msg = "Nenhuma credencial encontrada para esse filtro."
		}
		rl.DrawTextEx(bodyFont, msg, rl.NewVector2(baseX, y+8), TypeBodyMd, 0, Theme.OnChromeMuted)
		y += 40
	} else {
		for i, entry := range filtered {
			card := rl.NewRectangle(baseX, y, innerW, rowH)
			hovered := rl.CheckCollisionPointRec(mouse, card)
			selected := i == m.SelectedIdx
			bg := WithUIOpacity(Theme.SurfaceContainerLow)
			border := Theme.OutlineVariant
			if selected {
				bg = WithUIOpacity(Theme.SurfaceContainer)
				border = Theme.Primary
			} else if hovered {
				bg = WithUIOpacity(Theme.SurfaceContainer)
			}
			r := roundnessForRadius(card, 8)
			rl.DrawRectangleRounded(card, r, 10, bg)
			rl.DrawRectangleRoundedLinesEx(card, r, 10, 1, border)

			// Line 1: Entry name + badge pill
			nameText := truncateLabel(entry.Name, 36)
			rl.DrawTextEx(monoFont, nameText, rl.NewVector2(card.X+18, card.Y+13), TypeMonoMd, 0, Theme.OnChromeFrame)
			nSz := rl.MeasureTextEx(monoFont, nameText, TypeMonoMd, 0)
			tagRect := rl.NewRectangle(card.X+18+nSz.X+10, card.Y+12, 54, 19)
			rl.DrawRectangleRounded(tagRect, 1.0, 8, Theme.PrimaryContainer)
			tSz := rl.MeasureTextEx(labelFont, "Senha", TypeLabelSm, 0)
			rl.DrawTextEx(labelFont, "Senha", rl.NewVector2(tagRect.X+(tagRect.Width-tSz.X)/2, tagRect.Y+(tagRect.Height-tSz.Y)/2), TypeLabelSm, 0, Theme.OnPrimaryContainer)

			// Line 2: Masked or revealed secret
			revealed := m.Revealed[entry.Name]
			secretDisplay := "••••••••••••"
			if revealed {
				secretDisplay = truncateLabel(entry.Secret, 48)
			}
			rl.DrawTextEx(monoFont, secretDisplay, rl.NewVector2(card.X+18, card.Y+36), TypeMonoSm, 0, Theme.OnChromeMuted)

			// Right actions: x | Inserir | Copiar | Ver | Favoritar
			delBtn := rl.NewRectangle(card.X+card.Width-16-28, card.Y+18, 28, 28)
			fillBtn := rl.NewRectangle(delBtn.X-74, card.Y+18, 66, 28)
			copyBtn := rl.NewRectangle(fillBtn.X-78, card.Y+18, 70, 28)
			eyeBtn := rl.NewRectangle(copyBtn.X-74, card.Y+18, 66, 28)
			favBtn := rl.NewRectangle(eyeBtn.X-36, card.Y+18, 28, 28)

			favHover := rl.CheckCollisionPointRec(mouse, favBtn)
			favCol := Theme.OnChromeMuted
			favGlyph := "☆"
			if entry.Favorite {
				favCol = Theme.Warning
				favGlyph = "★"
			}
			favR := roundnessForRadius(favBtn, 6)
			if favHover {
				rl.DrawRectangleRounded(favBtn, favR, 6, Theme.SurfaceContainerHighest)
			} else {
				rl.DrawRectangleRounded(favBtn, favR, 6, Theme.SurfaceContainerHigh)
			}
			rl.DrawRectangleRoundedLinesEx(favBtn, favR, 6, 1, Theme.OutlineVariant)
			fgSz := rl.MeasureTextEx(labelFont, favGlyph, TypeBodyMd, 0)
			rl.DrawTextEx(labelFont, favGlyph, rl.NewVector2(favBtn.X+(favBtn.Width-fgSz.X)/2, favBtn.Y+(favBtn.Height-fgSz.Y)/2), TypeBodyMd, 0, favCol)

			eyeLabel := "Ver"
			if revealed {
				eyeLabel = "Ocultar"
			}
			if favHover && rl.IsMouseButtonPressed(rl.MouseLeftButton) {
				e := entry
				e.Favorite = !e.Favorite
				act.SaveEntry = &e
			} else if DrawButton(labelFont, eyeBtn, eyeLabel, false, rl.CheckCollisionPointRec(mouse, eyeBtn)) {
				m.Revealed[entry.Name] = !revealed
			} else if DrawButton(labelFont, copyBtn, "Copiar", false, rl.CheckCollisionPointRec(mouse, copyBtn)) {
				rl.SetClipboardText(entry.Secret)
			} else if DrawButton(labelFont, fillBtn, "Inserir", false, rl.CheckCollisionPointRec(mouse, fillBtn)) {
				e := entry
				act.FillEntry = &e
			} else if DrawButton(labelFont, delBtn, "x", false, rl.CheckCollisionPointRec(mouse, delBtn)) {
				act.DeleteName = entry.Name
			} else if hovered && rl.IsMouseButtonPressed(rl.MouseLeftButton) {
				m.SelectedIdx = i
			}

			y += rowH + rowGap
		}
	}
	rl.EndScissorMode()

	totalH := float32(len(filtered))*(rowH+rowGap) + 40
	if len(filtered) == 0 {
		totalH = 80
	}
	maxScroll := totalH - contentRect.Height
	if maxScroll < 0 {
		maxScroll = 0
	}
	m.maxScroll = maxScroll
	m.maxScrollKnown = true
	if m.ScrollY > maxScroll {
		m.ScrollY = maxScroll
	}

	return act
}

// DrawFloating renders the compact floating vault bar anchored at the bottom of bounds
// when the terminal detects a password prompt.
func (m *VaultModal) DrawFloating(font rl.Font, bounds rl.Rectangle, exists, unlocked bool, entries []vault.Entry) VaultAction {
	var act VaultAction
	if !m.Open {
		return act
	}

	mouse := rl.GetMousePosition()
	headFont := FontOr(Typography.Title, font)
	bodyFont := FontOr(Typography.Body, font)
	labelFont := FontOr(Typography.Label, font)
	monoFont := FontOr(Typography.MonoMedium, font)

	cardW := float32(540)
	if cardW > bounds.Width-32 {
		cardW = bounds.Width - 32
	}

	filtered := m.filterEntries(entries)
	maxRows := 4
	if len(filtered) < maxRows {
		maxRows = len(filtered)
	}

	var cardH float32
	if !unlocked {
		cardH = 126
	} else {
		cardH = 98 + float32(maxRows)*38
		if maxRows == 0 {
			cardH = 128
		}
	}

	card := rl.NewRectangle(
		bounds.X+(bounds.Width-cardW)*0.5,
		bounds.Y+bounds.Height-cardH-16,
		cardW,
		cardH,
	)
	r := roundnessForRadius(card, 10)
	rl.DrawRectangleRounded(card, r, 10, WithUIOpacity(Theme.SurfaceContainer))
	rl.DrawRectangleRoundedLinesEx(card, r, 10, 1, Theme.OutlineVariant)

	// Compact header
	rl.DrawTextEx(headFont, "Cofre de senhas", rl.NewVector2(card.X+16, card.Y+14), TypeTitleMd, 0, Theme.OnChromeFrame)

	closeBtn := rl.NewRectangle(card.X+card.Width-12-26, card.Y+10, 26, 26)
	openBtn := rl.NewRectangle(closeBtn.X-104, card.Y+10, 96, 26)

	if DrawButton(labelFont, openBtn, "Abrir cofre", false, rl.CheckCollisionPointRec(mouse, openBtn)) {
		m.Floating = false
		m.FilterFocused = false
		return act
	}
	if DrawButton(labelFont, closeBtn, "x", false, rl.CheckCollisionPointRec(mouse, closeBtn)) {
		m.Open = false
		m.Floating = false
		m.MasterInput = ""
		m.ErrorMsg = ""
		act.Close = true
		return act
	}

	if !unlocked {
		placeholder := "Digite a senha mestra"
		if !exists {
			placeholder = "Crie uma senha mestra"
		}
		inputBox := rl.NewRectangle(card.X+16, card.Y+50, card.Width-32, 36)
		DrawInputBox(bodyFont, inputBox, m.MasterInput, placeholder, !m.Busy, true)
		if m.Busy {
			rl.DrawTextEx(bodyFont, "Desbloqueando...", rl.NewVector2(card.X+16, card.Y+94), TypeBodySm, 0, Theme.Primary)
		} else if m.ErrorMsg != "" {
			rl.DrawTextEx(bodyFont, m.ErrorMsg, rl.NewVector2(card.X+16, card.Y+94), TypeBodySm, 0, Theme.Error)
		} else {
			rl.DrawTextEx(bodyFont, "Enter para desbloquear · Esc para fechar", rl.NewVector2(card.X+16, card.Y+94), TypeBodySm, 0, Theme.OnChromeMuted)
		}
		return act
	}

	// Search bar
	searchBox := rl.NewRectangle(card.X+16, card.Y+46, card.Width-32, 34)
	DrawInputBox(bodyFont, searchBox, m.FilterInput, "Buscar credencial...", m.FilterFocused, false)
	if rl.IsMouseButtonPressed(rl.MouseLeftButton) {
		m.FilterFocused = rl.CheckCollisionPointRec(mouse, searchBox)
	}

	// Filtered list
	y := card.Y + 88
	if maxRows == 0 {
		msg := "Nenhuma credencial encontrada."
		if len(entries) == 0 {
			msg = "Nenhuma credencial salva. Clique em \"Abrir cofre\"."
		}
		rl.DrawTextEx(bodyFont, msg, rl.NewVector2(card.X+18, y+6), TypeBodySm, 0, Theme.OnChromeMuted)
		return act
	}

	for i := 0; i < maxRows; i++ {
		entry := filtered[i]
		row := rl.NewRectangle(card.X+14, y, card.Width-28, 34)
		hovered := rl.CheckCollisionPointRec(mouse, row)
		selected := i == m.SelectedIdx
		if selected {
			rl.DrawRectangleRounded(row, roundnessForRadius(row, 6), 6, Theme.ChromeActive)
		} else if hovered {
			rl.DrawRectangleRounded(row, roundnessForRadius(row, 6), 6, Theme.ChromeHover)
		}
		nameText := truncateLabel(entry.Name, 36)
		nameX := row.X + 12
		if entry.Favorite {
			rl.DrawTextEx(labelFont, "★", rl.NewVector2(nameX, row.Y+(row.Height-TypeMonoSm)*0.5), TypeMonoSm, 0, Theme.Warning)
			nameX += 16
		}
		rl.DrawTextEx(monoFont, nameText, rl.NewVector2(nameX, row.Y+(row.Height-TypeMonoSm)*0.5), TypeMonoSm, 0, Theme.OnChromeFrame)

		fillBtn := rl.NewRectangle(row.X+row.Width-70, row.Y+5, 64, 24)
		if DrawButton(labelFont, fillBtn, "Inserir", selected, rl.CheckCollisionPointRec(mouse, fillBtn)) {
			e := entry
			act.FillEntry = &e
			return act
		}
		if hovered && rl.IsMouseButtonPressed(rl.MouseLeftButton) {
			e := entry
			act.FillEntry = &e
			return act
		}
		y += 38
	}

	return act
}
