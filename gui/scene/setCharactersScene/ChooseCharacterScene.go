package setcharactersscene

import (
	"fmt"

	"github.com/KONshougun/K-game/game/combat"
	"github.com/KONshougun/K-game/gui"
	backendbridge "github.com/KONshougun/K-game/gui/backendBridge"
	"github.com/KONshougun/K-game/gui/component"
	"github.com/KONshougun/K-game/gui/component/container"

	guihandler "github.com/KONshougun/K-game/gui/guiHandler"
	"github.com/KONshougun/K-game/model/entity"
	"github.com/KONshougun/K-game/model/entity/character"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

const (
	maxParty = 4 //posti disponibili sul campo di battaglia

	cardWidth  = 196.0
	cardHeight = 254.0
	cardGap    = 14.0
	sideX      = 888.0
	sideWidth  = 360.0
)

// SetCharacterScene fa scegliere chi parteciperà allo scontro.
// Alla conferma restituisce ChooseCharacterData, con "Indietro" non restituisce nulla.
type SetCharacterScene struct {
	*container.SceneData

	CharactersBtns *container.ButtonGroup //un pulsante per ogni posto dell'inventario
	Selectable     int

	Characters []character.Character
	BtlData    *combat.BattleData

	confirm *component.Button
}

// NewSetCharacterScene riceve i posti dell'inventario (nil = personaggio non ancora ottenuto).
// isFallen indica i personaggi sconfitti in uno scontro precedente.
func NewSetCharacterScene(characters []character.Character, btlData *combat.BattleData, isFallen func(*entity.EntityData) bool) *SetCharacterScene {
	s := &SetCharacterScene{
		SceneData:  container.NewScene(guihandler.LoadImage("asset/background/ui/Menu_Background.png")),
		Characters: characters,
		Selectable: min(len(btlData.Opponents), maxParty),
		BtlData:    btlData,
	}

	grid := guihandler.Area{X: 32, Y: 104, Width: 4*cardWidth + 3*cardGap, Height: 2*cardHeight + cardGap}
	s.CharactersBtns = container.NewButtonGroup(grid, s.Selectable)
	available := []*component.Button{}
	for i, c := range characters {
		area := guihandler.Area{
			X: grid.X + float64(i%4)*(cardWidth+cardGap), Y: grid.Y + float64(i/4)*(cardHeight+cardGap),
			Width: cardWidth, Height: cardHeight,
		}
		btn := newCharacterCard(character.CharacterName(i), c, area, isFallen)
		s.CharactersBtns.AddChild(container.Child{C: btn})
		if !btn.Locked {
			available = append(available, btn)
		}
	}
	s.CharactersBtns.OnChange = s.refresh

	back := component.NewTextButton("Indietro", guihandler.NormalSize,
		guihandler.Area{X: sideX, Y: 646, Width: 130, Height: 48}, goBack)
	s.confirm = component.NewTextButton("Combatti", guihandler.MediumSize,
		guihandler.Area{X: sideX + 146, Y: 646, Width: sideWidth - 146, Height: 48}, s.confirmTeam)
	s.confirm.Shortcuts = []ebiten.Key{ebiten.KeyEnter, ebiten.KeyNumpadEnter}
	s.AddChild(container.Child{C: s.CharactersBtns}, container.Child{C: back}, container.Child{C: s.confirm})

	//Se c'è posto per tutti li propongo già selezionati
	if len(available) <= s.Selectable {
		for _, btn := range available {
			s.CharactersBtns.Toggle(btn)
		}
	}
	s.refresh()
	return s
}

func newCharacterCard(name character.CharacterName, c character.Character, area guihandler.Area, isFallen func(*entity.EntityData) bool) *component.Button {
	status, level := "Non ancora ottenuto", ""
	current, maximum := 0.0, 0.0
	fallen := false
	title := name.String()
	if c != nil {
		e := c.GetCharacter().GetEntity()
		title = e.Name
		current, maximum = backendbridge.GetHp(e)
		level = fmt.Sprintf("Lv. %d", e.Level)
		status = "HP " + guihandler.FormatNumber(current) + "/" + guihandler.FormatNumber(maximum)
		if fallen = isFallen(e); fallen {
			status = "Sconfitto"
		}
	}

	avatar := guihandler.GetAvatar(title, entity.Character)
	btn := component.NewCardButton(area, func(screen *ebiten.Image, b *component.Button) {
		brightness := 1.0
		if b.Locked {
			brightness = 0.28
		}
		portrait := guihandler.Area{X: area.X + 8, Y: area.Y + 10, Width: area.Width - 16, Height: area.Height - 72}
		guihandler.DrawImageFit(screen, avatar, portrait, guihandler.Tint(brightness, 1))

		nameColor, statusColor := guihandler.Parchment, guihandler.Muted
		if b.Locked {
			nameColor = guihandler.WithAlpha(guihandler.Muted, 0.6)
		}
		if b.Selected {
			nameColor = guihandler.Gold
			tag := guihandler.Area{X: area.X + area.Width - 92, Y: area.Y + 8, Width: 84, Height: 22}
			guihandler.FillArea(screen, tag, guihandler.GoldDark)
			guihandler.DrawText(screen, "Scelto", guihandler.SmallSize, guihandler.Parchment, tag.CenterX(), tag.CenterY(), text.AlignCenter, text.AlignCenter)
		}
		if fallen {
			statusColor = guihandler.Danger
		}
		y := area.Y + area.Height
		guihandler.DrawText(screen, title, guihandler.NormalSize, nameColor, area.X+12, y-44, text.AlignStart, text.AlignCenter)
		guihandler.DrawText(screen, level, guihandler.SmallSize, guihandler.Muted, area.X+area.Width-12, y-43, text.AlignEnd, text.AlignCenter)
		guihandler.DrawText(screen, status, guihandler.SmallSize, statusColor, area.X+12, y-22, text.AlignStart, text.AlignCenter)
	}, nil)
	btn.Locked = c == nil || fallen
	switch {
	case c == nil:
		btn.Tooltip = "Questo personaggio non fa ancora parte dell'avventura"
	case fallen:
		btn.Tooltip = "È stato sconfitto: deve essere curato prima di tornare a combattere"
	}
	return btn
}

func (s *SetCharacterScene) refresh() {
	n := len(s.CharactersBtns.GetSelected())
	s.confirm.Locked = n == 0
	s.confirm.Tooltip = ""
	if n == 0 {
		s.confirm.Tooltip = "Scegli almeno un personaggio"
	}
}

func (s *SetCharacterScene) team() []*entity.EntityData {
	team := make([]*entity.EntityData, 0, maxParty)
	for _, i := range s.CharactersBtns.GetSelected() {
		team = append(team, s.Characters[i].GetCharacter().GetEntity())
	}
	return team
}

func (s *SetCharacterScene) confirmTeam() {
	s.BtlData.Team = s.team()
	gui.Game.RemoveScene(&guihandler.ChooseCharacterData{BtlData: s.BtlData})
}

func goBack() {
	gui.Game.RemoveScene(nil)
}

func (s *SetCharacterScene) Update() error {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		goBack()
		return nil
	}
	return s.Panel.Update()
}
func (s *SetCharacterScene) Draw(screen *ebiten.Image) {
	s.Panel.Draw(screen)

	guihandler.DrawText(screen, "Scegli i personaggi", guihandler.VeryLargeSize, guihandler.Gold, 32, 44, text.AlignStart, text.AlignCenter)
	guihandler.DrawText(screen, fmt.Sprintf("Puoi schierarne al massimo %d, uno per ogni avversario", s.Selectable),
		guihandler.NormalSize, guihandler.Muted, 32, 80, text.AlignStart, text.AlignCenter)

	selected := s.CharactersBtns.GetSelected()
	s.drawSlots(screen, fmt.Sprintf("Il tuo gruppo (%d/%d)", len(selected), s.Selectable), 104, s.Selectable, func(i int) *entity.EntityData {
		if i >= len(selected) {
			return nil
		}
		return s.Characters[selected[i]].GetCharacter().GetEntity()
	})
	s.drawSlots(screen, "Avversari", 380, len(s.BtlData.Opponents), func(i int) *entity.EntityData {
		return s.BtlData.Opponents[i]
	})
}

// drawSlots disegna un riquadro con fino a quattro posti, due per riga
func (s *SetCharacterScene) drawSlots(screen *ebiten.Image, title string, y float64, n int, get func(i int) *entity.EntityData) {
	panel := guihandler.Area{X: sideX, Y: y, Width: sideWidth, Height: 250}
	guihandler.DrawFrame(screen, panel, guihandler.PanelColor)
	guihandler.DrawText(screen, title, guihandler.NormalSize, guihandler.Gold, panel.X+18, panel.Y+24, text.AlignStart, text.AlignCenter)
	for i := range min(n, maxParty) {
		slot := guihandler.Area{X: panel.X + 16 + float64(i%2)*168, Y: panel.Y + 48 + float64(i/2)*96, Width: 160, Height: 86}
		guihandler.FillArea(screen, slot, guihandler.SlotColor)
		guihandler.StrokeArea(screen, slot, 1, guihandler.GoldDark)
		e := get(i)
		if e == nil {
			guihandler.DrawText(screen, "Posto libero", guihandler.SmallSize, guihandler.Muted, slot.CenterX(), slot.CenterY(), text.AlignCenter, text.AlignCenter)
			continue
		}
		guihandler.DrawImageCover(screen, guihandler.GetIcon(e.Name, e.EntityType),
			guihandler.Area{X: slot.X + 6, Y: slot.Y + 6, Width: 74, Height: 74}, guihandler.Tint(1, 1))
		guihandler.DrawText(screen, guihandler.WrapText(e.Name, guihandler.SmallSize, 72), guihandler.SmallSize, guihandler.Parchment, slot.X+88, slot.Y+32, text.AlignStart, text.AlignCenter)
		guihandler.DrawText(screen, fmt.Sprintf("Lv. %d", e.Level), guihandler.SmallSize, guihandler.Muted, slot.X+88, slot.Y+58, text.AlignStart, text.AlignCenter)
	}
}
func (s *SetCharacterScene) GetSceneData() *container.SceneData {
	return s.SceneData
}

func (s *SetCharacterScene) Layout(outsideWidth, outsideHeight int) (int, int) {
	return container.GameWidth, container.GameHeight
}
