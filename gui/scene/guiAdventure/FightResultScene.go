package guiadventure

import (
	"fmt"
	"strings"

	"github.com/KONshougun/K-game/game/adventure"
	"github.com/KONshougun/K-game/gui"
	backendbridge "github.com/KONshougun/K-game/gui/backendBridge"
	"github.com/KONshougun/K-game/gui/component"
	"github.com/KONshougun/K-game/gui/component/container"
	guihandler "github.com/KONshougun/K-game/gui/guiHandler"
	inventoryscene "github.com/KONshougun/K-game/gui/scene/inventoryScene"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// FightResultScene mostra l'esito dello scontro e, dopo una vittoria, fa distribuire l'esperienza
type FightResultScene struct {
	*container.SceneData
	data *guihandler.FightData

	total  int
	grants []backendbridge.XpGrant
	loot   []string

	rows      *container.Panel //pulsanti + e -
	confirm   *component.Button
	message   string
	granted   bool
	intro     container.Layer
	rowsStart float64
}

var (
	lootArea = guihandler.Area{X: 100, Y: 150, Width: 380, Height: 440}
	xpArea   = guihandler.Area{X: 500, Y: 150, Width: 680, Height: 440}
)

func newFightResultScene(adv *adventure.Adventure, data *guihandler.FightData, canContinue bool) *FightResultScene {
	s := &FightResultScene{
		SceneData: container.NewScene(guihandler.LoadImage("asset/background/ui/Menu_Background.png")),
		data:      data,
		intro:     container.Layer{Duration: 18, DY: 30, Scale: 0.97},
		rowsStart: xpArea.Y + 64,
	}
	if !data.HasWon {
		s.buildDefeat(canContinue)
		return s
	}

	s.total = int(data.Reward.Xp)
	for _, e := range data.Party {
		if c := backendbridge.FindCharacter(adv, e); c != nil {
			s.grants = append(s.grants, backendbridge.XpGrant{Character: c})
		}
	}
	s.describeLoot()
	s.split()
	s.buildXpRows()

	s.confirm = component.NewTextButton("Conferma", guihandler.MediumSize,
		guihandler.Area{X: xpArea.X + xpArea.Width - 260, Y: 616, Width: 260, Height: 54}, s.onConfirm)
	s.confirm.Shortcuts = []ebiten.Key{ebiten.KeyEnter, ebiten.KeyNumpadEnter}
	s.AddChild(container.Child{C: s.rows}, container.Child{C: s.confirm})
	if s.total == 0 || len(s.grants) == 0 {
		s.finish("Nessuna esperienza ottenuta.")
	}
	s.refresh()
	return s
}

// SCONFITTA

func (s *FightResultScene) buildDefeat(canContinue bool) {
	button := func(str string, x float64, f func()) {
		s.AddChild(container.Child{C: component.NewTextButton(str, guihandler.MediumSize,
			guihandler.Area{X: x, Y: 470, Width: 260, Height: 56}, f)})
	}
	if canContinue {
		s.message = "Il gruppo è stato sconfitto, ma altri compagni possono ancora combattere."
		button("Torna alla mappa", container.GameWidth/2-130, func() { gui.Game.RemoveScene(nil) })
		return
	}
	s.message = "Nessuno è più in grado di combattere: l'avventura finisce qui."
	button("Nuova avventura", container.GameWidth/2-280, func() {
		gui.Game.ReturnToRoot()
		gui.Game.AddScene(StartAdventureScene())
	})
	button("Menu principale", container.GameWidth/2+20, gui.Game.ReturnToRoot)
}

// VITTORIA

func (s *FightResultScene) describeLoot() {
	r := s.data.Reward
	for i := range r.Weapons {
		s.loot = append(s.loot, fmt.Sprintf("%s (rarità %d)", guihandler.WeaponName(r.Weapons[i].Type, r.Weapons[i].Set), r.Weapons[i].Rarity))
	}
	for i := range r.ArmorPieces {
		s.loot = append(s.loot, fmt.Sprintf("Pezzo d'armatura (rarità %d)", r.ArmorPieces[i].Rarity))
	}
	if n := len(r.Items); n > 0 {
		//droptable.Item non rende leggibili tipo e quantità
		s.loot = append(s.loot, fmt.Sprintf("Oggetti: %d (tipo non leggibile)", n))
	}
}

// split divide l'esperienza in parti uguali; l'eventuale resto va ai primi
func (s *FightResultScene) split() {
	n := len(s.grants)
	for i := range s.grants {
		s.grants[i].Amount = float64(s.total / n)
		if i < s.total%n {
			s.grants[i].Amount++
		}
	}
}

func (s *FightResultScene) remaining() int {
	left := s.total
	for _, g := range s.grants {
		left -= int(g.Amount)
	}
	return left
}

func (s *FightResultScene) rowArea(i int) guihandler.Area {
	return guihandler.Area{X: xpArea.X + 20, Y: s.rowsStart + float64(i)*78, Width: xpArea.Width - 40, Height: 70}
}

func (s *FightResultScene) buildXpRows() {
	s.rows = container.NewPanel(xpArea, nil)
	step := max(1, s.total/10)
	for i := range s.grants {
		row := s.rowArea(i)
		change := func(delta int) func() {
			return func() {
				amount := int(s.grants[i].Amount) + delta
				s.grants[i].Amount = float64(min(max(amount, 0), int(s.grants[i].Amount)+s.remaining()))
				s.refresh()
			}
		}
		s.rows.AddChild(
			container.Child{C: component.NewTextButton("-", guihandler.MediumSize,
				guihandler.Area{X: row.X + row.Width - 172, Y: row.Y + 15, Width: 40, Height: 40}, change(-step))},
			container.Child{C: component.NewTextButton("+", guihandler.MediumSize,
				guihandler.Area{X: row.X + row.Width - 52, Y: row.Y + 15, Width: 40, Height: 40}, change(step))})
	}
	equal := component.NewTextButton("Dividi in parti uguali", guihandler.NormalSize,
		guihandler.Area{X: xpArea.X + 20, Y: xpArea.Y + xpArea.Height - 58, Width: 220, Height: 40}, func() {
			s.split()
			s.refresh()
		})
	s.rows.AddChild(container.Child{C: equal})
}

func (s *FightResultScene) refresh() {
	alone := len(s.grants) < 2
	for _, c := range s.rows.GetChildren() {
		btn := c.(*component.Button)
		btn.Locked = alone || s.granted
		if alone && !s.granted {
			btn.Tooltip = "Con un solo personaggio l'esperienza va tutta a lui"
		}
	}
	if s.granted {
		return
	}
	left := s.remaining()
	if !alone {
		//Per ogni personaggio ci sono due pulsanti, "-" e "+"
		for i, c := range s.rows.GetChildren()[:2*len(s.grants)] {
			c.(*component.Button).Locked = i%2 == 0 && s.grants[i/2].Amount == 0 || i%2 == 1 && left == 0
		}
	}
	s.confirm.Locked = left != 0
	s.confirm.Tooltip = ""
	if left != 0 {
		s.confirm.Tooltip = "Assegna tutta l'esperienza prima di proseguire"
	}
	s.message = fmt.Sprintf("Da assegnare: %d", left)
}

func (s *FightResultScene) onConfirm() {
	if s.granted {
		gui.Game.RemoveScene(nil)
		return
	}
	message := "Esperienza assegnata."
	for _, r := range backendbridge.GrantXp(s.grants) {
		if r.NewLevel == r.OldLevel {
			continue
		}
		message = fmt.Sprintf("%s sale al livello %d!", r.Character.Name, r.NewLevel)
		component.Notify(message, component.SuccessToast)
		if len(r.Unlocked) > 0 {
			component.Notify("Nuova abilità: "+strings.Join(r.Unlocked, ", "), component.SuccessToast)
		}
	}
	s.finish(message)
	s.refresh()
}

// finish chiude la distribuzione: da qui si può solo tornare alla mappa
func (s *FightResultScene) finish(message string) {
	s.granted = true
	s.message = message
	s.confirm.Content = "Torna alla mappa"
	s.confirm.Locked = false
	s.confirm.Tooltip = ""
}

func (s *FightResultScene) Update() error {
	s.intro.Update()
	return s.Panel.Update()
}

func (s *FightResultScene) Draw(screen *ebiten.Image) {
	s.Background.Draw(screen)
	s.intro.Draw(screen, s.drawContent)
}

func (s *FightResultScene) drawContent(screen *ebiten.Image) {
	if !s.data.HasWon {
		panel := guihandler.Area{X: 290, Y: 180, Width: 700, Height: 380}
		guihandler.DrawFrame(screen, panel, guihandler.PanelColor)
		guihandler.DrawText(screen, "Sconfitta", 44, guihandler.Danger, panel.CenterX(), panel.Y+90, text.AlignCenter, text.AlignCenter)
		guihandler.DrawText(screen, s.message, guihandler.NormalSize, guihandler.Parchment, panel.CenterX(), panel.Y+180, text.AlignCenter, text.AlignCenter)
		s.Panel.DrawChildren(screen)
		return
	}

	guihandler.DrawText(screen, "Vittoria!", 44, guihandler.Gold, container.GameWidth/2, 88, text.AlignCenter, text.AlignCenter)
	s.drawLoot(screen)
	s.drawXp(screen)
	s.Panel.DrawChildren(screen)
}

func (s *FightResultScene) drawLoot(screen *ebiten.Image) {
	a := lootArea
	guihandler.DrawFrame(screen, a, guihandler.PanelColor)
	guihandler.DrawText(screen, "Avversari sconfitti", guihandler.MediumSize, guihandler.Gold, a.X+22, a.Y+32, text.AlignStart, text.AlignCenter)
	for i, e := range s.data.Defeated {
		icon := guihandler.Area{X: a.X + 22 + float64(i)*86, Y: a.Y + 58, Width: 76, Height: 76}
		guihandler.DrawImageCover(screen, guihandler.GetIcon(e.Name, e.EntityType), icon, guihandler.Tint(0.75, 1))
		guihandler.StrokeArea(screen, icon, 1, guihandler.GoldDark)
	}
	guihandler.DrawText(screen, "Bottino", guihandler.MediumSize, guihandler.Gold, a.X+22, a.Y+170, text.AlignStart, text.AlignCenter)
	if len(s.loot) == 0 {
		guihandler.DrawText(screen, "Nessun oggetto trovato", guihandler.NormalSize, guihandler.Muted, a.X+22, a.Y+204, text.AlignStart, text.AlignCenter)
		return
	}
	for i, str := range s.loot[:min(len(s.loot), 6)] {
		guihandler.DrawText(screen, str, guihandler.NormalSize, guihandler.Parchment, a.X+22, a.Y+204+float64(i)*26, text.AlignStart, text.AlignCenter)
	}
	guihandler.DrawText(screen, "Il bottino non entra ancora nell'inventario:\nl'operazione manca nel backend.", guihandler.SmallSize, guihandler.Muted,
		a.X+22, a.Y+a.Height-38, text.AlignStart, text.AlignCenter)
}

func (s *FightResultScene) drawXp(screen *ebiten.Image) {
	a := xpArea
	guihandler.DrawFrame(screen, a, guihandler.PanelColor)
	guihandler.DrawText(screen, "Esperienza", guihandler.MediumSize, guihandler.Gold, a.X+22, a.Y+32, text.AlignStart, text.AlignCenter)
	guihandler.DrawText(screen, fmt.Sprintf("Totale: %d XP", s.total), guihandler.NormalSize, guihandler.Parchment, a.X+a.Width-22, a.Y+32, text.AlignEnd, text.AlignCenter)

	for i, g := range s.grants {
		row, c := s.rowArea(i), g.Character
		guihandler.FillArea(screen, row, guihandler.SlotColor)
		guihandler.StrokeArea(screen, row, 1, guihandler.GoldDark)
		guihandler.DrawImageCover(screen, guihandler.GetIcon(c.Name, c.EntityType), guihandler.Area{X: row.X + 6, Y: row.Y + 6, Width: 58, Height: 58}, guihandler.Tint(1, 1))
		guihandler.DrawText(screen, c.Name, guihandler.NormalSize, guihandler.Parchment, row.X+78, row.Y+22, text.AlignStart, text.AlignCenter)
		guihandler.DrawText(screen, fmt.Sprintf("Lv. %d", c.Level), guihandler.SmallSize, guihandler.Muted, row.X+430, row.Y+23, text.AlignEnd, text.AlignCenter)
		inventoryscene.DrawXpBar(screen, guihandler.Area{X: row.X + 78, Y: row.Y + 40, Width: 352, Height: 16}, c)
		guihandler.DrawText(screen, fmt.Sprintf("+%.0f", g.Amount), guihandler.MediumSize, guihandler.Gold, row.X+row.Width-92, row.CenterY(), text.AlignCenter, text.AlignCenter)
	}
	guihandler.DrawText(screen, s.message, guihandler.NormalSize, guihandler.Parchment, a.X+a.Width-22, a.Y+a.Height-38, text.AlignEnd, text.AlignCenter)
}

func (s *FightResultScene) GetSceneData() *container.SceneData {
	return s.SceneData
}

func (s *FightResultScene) Layout(outsideWidth, outsideHeight int) (int, int) {
	return container.GameWidth, container.GameHeight
}
