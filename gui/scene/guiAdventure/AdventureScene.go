package guiadventure

import (
	"fmt"

	"github.com/KONshougun/K-game/game/adventure"
	"github.com/KONshougun/K-game/game/areas"
	"github.com/KONshougun/K-game/game/combat"
	"github.com/KONshougun/K-game/gui"
	backendbridge "github.com/KONshougun/K-game/gui/backendBridge"
	"github.com/KONshougun/K-game/gui/component"
	"github.com/KONshougun/K-game/gui/component/container"

	guihandler "github.com/KONshougun/K-game/gui/guiHandler"
	battlescene "github.com/KONshougun/K-game/gui/scene/battleScene"
	inventoryscene "github.com/KONshougun/K-game/gui/scene/inventoryScene"
	pausescene "github.com/KONshougun/K-game/gui/scene/pauseScene"
	setcharactersscene "github.com/KONshougun/K-game/gui/scene/setCharactersScene"
	"github.com/KONshougun/K-game/model"
	"github.com/KONshougun/K-game/model/area"
	"github.com/KONshougun/K-game/model/entity"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// AdvenureManager è la mappa: da qui si sceglie la zona e qui si torna dopo ogni attività
type AdvenureManager struct {
	*container.SceneData
	AdvData *adventure.Adventure

	island     int //isola mostrata
	islandBtns []*component.Button
	areaBtns   *container.Panel
	travel     *component.Button

	selected  areas.AreaId
	details   container.Layer
	detailTxt string

	//Personaggi sconfitti: il backend non ne tiene traccia fuori dallo scontro
	fallen map[*entity.EntityData]bool
}

var detailArea = guihandler.Area{X: 520, Y: 126, Width: 728, Height: 562}

func NewAdvenureScene() *AdvenureManager {
	s := &AdvenureManager{
		SceneData: container.NewScene(guihandler.LoadImage("asset/background/ui/Menu_Background.png")),
		details:   container.Layer{Duration: 14, DX: 36},
		fallen:    map[*entity.EntityData]bool{},
	}
	return s
}

// setAdventure completa la scena quando arrivano i dati dell'avventura
func (s *AdvenureManager) setAdventure(adv *adventure.Adventure) {
	s.AdvData = adv
	for _, c := range backendbridge.GetCharacters(adv) {
		guihandler.PreloadEntity(c.Name, c.EntityType)
	}

	inventory := component.NewTextButton("Inventario", guihandler.NormalSize,
		guihandler.Area{X: container.GameWidth - 262, Y: 14, Width: 140, Height: 36}, func() { inventoryscene.Open(s.AdvData) })
	inventory.Shortcuts = []ebiten.Key{ebiten.KeyI}
	inventory.Tooltip = "Personaggi, armi, armature e oggetti (I)"
	menu := pausescene.NewMenuButton(guihandler.Area{X: container.GameWidth - 112, Y: 14, Width: 92, Height: 36},
		func() *adventure.Adventure { return s.AdvData })

	for i := range guihandler.IslandsCount() {
		island := i + 1
		btn := component.NewTextButton(fmt.Sprintf("Isola %d", island), guihandler.NormalSize,
			guihandler.Area{X: 32 + float64(i)*232, Y: 126, Width: 224, Height: 40}, func() { s.showIsland(island) })
		s.islandBtns = append(s.islandBtns, btn)
		s.AddChild(container.Child{C: btn})
	}

	s.travel = component.NewTextButton("", guihandler.MediumSize, guihandler.Area{
		X: detailArea.X + detailArea.Width - 264, Y: detailArea.Y + detailArea.Height - 72, Width: 240, Height: 50,
	}, func() {
		gui.Game.SetData(&guihandler.AdventureActionData{AreaId: s.selected})
	})
	s.travel.Shortcuts = []ebiten.Key{ebiten.KeyEnter, ebiten.KeyNumpadEnter}
	s.areaBtns = container.NewPanel(s.Panel.GetComponent().Area, nil)
	s.AddChild(container.Child{C: inventory}, container.Child{C: menu}, container.Child{C: s.areaBtns}, container.Child{C: s.travel})

	s.showIsland(max(1, adv.Inventory.Island))
	s.selectArea(adv.Inventory.Area)
}

func (s *AdvenureManager) showIsland(island int) {
	s.island = island
	for i, btn := range s.islandBtns {
		btn.Selected = i+1 == island
	}
	s.areaBtns.Clear()
	ids := guihandler.AreasOf(island)
	for i, id := range ids {
		cell := guihandler.Area{X: 32, Y: 178 + float64(i)*86, Width: 456, Height: 78}
		btn := component.NewCardButton(cell, s.paintArea(id, cell), func() { s.selectArea(id) })
		s.areaBtns.AddChild(container.Child{C: btn})
	}
	s.selectArea(ids[0])
}

func (s *AdvenureManager) selectArea(id areas.AreaId) {
	if s.selected != id {
		s.details.Restart()
	}
	s.selected = id
	for i, c := range s.areaBtns.GetChildren() {
		c.(*component.Button).Selected = guihandler.AreasOf(s.island)[i] == id
	}

	info := guihandler.GetAreaInfo(id)
	s.detailTxt = guihandler.WrapText(info.Description, guihandler.NormalSize, detailArea.Width-60)
	s.travel.Content = "Esplora"
	if !area.Areas[id].HasFight {
		s.travel.Content = "Entra"
	}
	s.travel.Locked = !s.isReachable(id)
	s.travel.Tooltip = ""
	if s.travel.Locked {
		s.travel.Tooltip = "Raggiungi l'isola successiva per visitare questa zona"
	}
}

// isReachable segue l'isola indicata dal backend
func (s *AdvenureManager) isReachable(id areas.AreaId) bool {
	return guihandler.GetAreaInfo(id).Island <= s.AdvData.Inventory.Island
}

func (s *AdvenureManager) areaKind(id areas.AreaId) string {
	switch {
	case !s.isReachable(id):
		return "Non ancora raggiungibile"
	case area.Areas[id].HasFight:
		return "Zona di combattimento"
	}
	return "Rifugio"
}

func (s *AdvenureManager) paintArea(id areas.AreaId, cell guihandler.Area) func(screen *ebiten.Image, b *component.Button) {
	info := guihandler.GetAreaInfo(id)
	background := guihandler.GetCombatBackground(id)
	kind := s.areaKind(id)
	reachable := s.isReachable(id)
	return func(screen *ebiten.Image, b *component.Button) {
		brightness, alpha := 1.0, 1.0
		if !reachable {
			brightness, alpha = 0.35, 0.55
		}
		thumb := guihandler.Area{X: cell.X + 7, Y: cell.Y + 7, Width: 104, Height: cell.Height - 14}
		guihandler.DrawImageCover(screen, background, thumb, guihandler.Tint(brightness, 1))
		guihandler.StrokeArea(screen, thumb, 1, guihandler.GoldDark)
		guihandler.DrawText(screen, info.Name, guihandler.MediumSize, guihandler.WithAlpha(guihandler.Parchment, alpha), cell.X+126, cell.Y+28, text.AlignStart, text.AlignCenter)
		guihandler.DrawText(screen, kind, guihandler.SmallSize, guihandler.WithAlpha(guihandler.Muted, alpha), cell.X+126, cell.Y+54, text.AlignStart, text.AlignCenter)
		if s.AdvData.Inventory.Area == id {
			guihandler.DrawText(screen, "Sei qui", guihandler.SmallSize, guihandler.Gold, cell.X+cell.Width-14, cell.Y+28, text.AlignEnd, text.AlignCenter)
		}
	}
}

func (s *AdvenureManager) Update() error {
	if sceneData := gui.Game.GetData(); sceneData != nil {
		s.handleData(sceneData)
		return nil
	}
	if s.AdvData == nil {
		return nil
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		pausescene.Open(s.AdvData)
		return nil
	}
	s.details.Update()
	return s.Panel.Update()
}

func (s *AdvenureManager) handleData(sceneData guihandler.Data) {
	switch data := sceneData.(type) {

	//Inizio di una nuova avventura
	case *guihandler.NewAdventureData:
		s.setAdventure(data.AdvData)

	//Spostamento in un'area
	case *guihandler.AdventureActionData:
		s.enterArea(data.AreaId)

	//Scelta dei personaggi in combattimento
	case *guihandler.ChooseCharacterData:
		gui.Game.AddScene(battlescene.NewBattleScene(data.BtlData))

	//Fine combattimento
	case *guihandler.FightData:
		for _, e := range data.Party {
			alive := false
			for _, survivor := range data.BtlData.Team {
				alive = alive || survivor == e
			}
			if !alive {
				s.fallen[e] = true
			}
		}
		gui.Game.AddScene(newFightResultScene(s.AdvData, data, s.canContinue()))
	}
}

func (s *AdvenureManager) enterArea(id areas.AreaId) {
	previous := s.AdvData.Inventory.Area
	s.AdvData.Inventory.Area = id
	if !area.Areas[id].HasFight {
		gui.Game.AddScene(NewCastleScene(s.AdvData))
		return
	}

	opponents, err := backendbridge.SpawnEnemies(s.AdvData)
	if err != nil {
		s.AdvData.Inventory.Area = previous
		component.Notify("Zona non disponibile: "+err.Error(), component.WarningToast)
		return
	}
	btlData := &combat.BattleData{
		Opponents: opponents,
		Area:      id,
	}
	gui.Game.AddScene(setcharactersscene.NewSetCharacterScene(s.AdvData.Inventory.Characters[:], btlData, s.isFallen))
}

func (s *AdvenureManager) isFallen(e *entity.EntityData) bool {
	return s.fallen[e]
}

// canContinue indica se resta almeno un personaggio in grado di combattere
func (s *AdvenureManager) canContinue() bool {
	for _, c := range backendbridge.GetCharacters(s.AdvData) {
		if !s.fallen[c.GetEntity()] {
			return true
		}
	}
	return false
}

func (s *AdvenureManager) Draw(screen *ebiten.Image) {
	if s.AdvData == nil {
		s.Background.Draw(screen)
		return
	}
	s.Background.Draw(screen)
	drawTopBar(screen, s.AdvData)
	guihandler.DrawText(screen, "Dove vuoi andare?", guihandler.LargeSize, guihandler.Gold, 32, 96, text.AlignStart, text.AlignCenter)
	s.details.Draw(screen, s.drawDetails)
	s.Panel.DrawChildren(screen)
}

func (s *AdvenureManager) drawDetails(screen *ebiten.Image) {
	info := guihandler.GetAreaInfo(s.selected)
	guihandler.DrawFrame(screen, detailArea, guihandler.PanelColor)
	picture := guihandler.Area{X: detailArea.X + 16, Y: detailArea.Y + 16, Width: detailArea.Width - 32, Height: 330}
	brightness := 1.0
	if !s.isReachable(s.selected) {
		brightness = 0.4
	}
	guihandler.DrawImageCover(screen, guihandler.GetCombatBackground(s.selected), picture, guihandler.Tint(brightness, 1))
	guihandler.StrokeArea(screen, picture, 2, guihandler.GoldDark)

	x, y := detailArea.X+30, picture.Y+picture.Height+34
	guihandler.DrawText(screen, info.Name, guihandler.VeryLargeSize, guihandler.Gold, x, y, text.AlignStart, text.AlignCenter)
	guihandler.DrawText(screen, s.areaKind(s.selected), guihandler.NormalSize, guihandler.Muted, detailArea.X+detailArea.Width-30, y+4, text.AlignEnd, text.AlignCenter)
	guihandler.DrawText(screen, s.detailTxt, guihandler.NormalSize, guihandler.Parchment, x, y+34, text.AlignStart, text.AlignStart)
}

// drawTopBar mostra i dati dell'avventura, in alto in tutte le scene fuori dal combattimento
func drawTopBar(screen *ebiten.Image, adv *adventure.Adventure) {
	bar := guihandler.Area{Width: container.GameWidth, Height: 64}
	guihandler.FillArea(screen, bar, guihandler.PanelColor)
	guihandler.FillArea(screen, guihandler.Area{Y: 62, Width: container.GameWidth, Height: 2}, guihandler.GoldDark)
	x := 32.0
	for _, entry := range [...]struct {
		name  string
		value int
	}{{"Giorno", adv.Inventory.Day}, {"Isola", adv.Inventory.Island}, {"Monete", adv.Inventory.ItemInv[model.Gold]}} {
		guihandler.DrawText(screen, entry.name, guihandler.NormalSize, guihandler.Muted, x, 32, text.AlignStart, text.AlignCenter)
		x += guihandler.TextWidth(entry.name, guihandler.NormalSize) + 8
		value := fmt.Sprint(entry.value)
		guihandler.DrawText(screen, value, guihandler.MediumSize, guihandler.Gold, x, 32, text.AlignStart, text.AlignCenter)
		x += guihandler.TextWidth(value, guihandler.MediumSize) + 36
	}
}

func (s *AdvenureManager) GetSceneData() *container.SceneData {
	return s.SceneData
}

func (s *AdvenureManager) Layout(outsideWidth, outsideHeight int) (int, int) {
	return container.GameWidth, container.GameHeight
}
