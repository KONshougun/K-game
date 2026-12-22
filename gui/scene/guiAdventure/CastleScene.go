package guiadventure

import (
	"fmt"
	"slices"
	"strings"

	"github.com/KONshougun/K-game/game/adventure"
	"github.com/KONshougun/K-game/gui"
	backendbridge "github.com/KONshougun/K-game/gui/backendBridge"
	"github.com/KONshougun/K-game/gui/component"
	"github.com/KONshougun/K-game/gui/component/container"

	guihandler "github.com/KONshougun/K-game/gui/guiHandler"
	inventoryscene "github.com/KONshougun/K-game/gui/scene/inventoryScene"
	pausescene "github.com/KONshougun/K-game/gui/scene/pauseScene"
	"github.com/KONshougun/K-game/model"
	"github.com/KONshougun/K-game/model/entity/character"
	"github.com/KONshougun/K-game/model/equipment/armor"
	"github.com/KONshougun/K-game/model/equipment/weapon"
	"github.com/KONshougun/K-game/model/stat"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

var (
	castleContent = guihandler.Area{X: 300, Y: 88, Width: 948, Height: 600}
	castlePreview = guihandler.Area{X: 868, Y: 108, Width: 360, Height: 560}
)

var castleActions = [...]struct {
	name, title, confirm, done string
}{
	backendbridge.Heal:  {"Riposo", "Cura i personaggi", "Cura", "Cura completata"},
	backendbridge.Buy:   {"Negozio", "Cosa vuoi comprare?", "Acquista", "Acquisto completato"},
	backendbridge.Craft: {"Forgia", "Cosa vuoi costruire?", "Costruisci", "Costruzione completata"},
}

// CastleScene raccoglie le scelte del giocatore e le passa a backendbridge.Castle.
// Finché un'operazione non esiste nel backend il pulsante di conferma resta bloccato, con il motivo.
type CastleScene struct {
	*container.SceneData
	AdvData *adventure.Adventure

	action     backendbridge.CastleAction
	actionBtns []*component.Button
	content    *container.Panel //ricostruito a ogni cambio di scelta
	layer      container.Layer
	confirm    *component.Button

	order    backendbridge.Order
	patients []*character.CharacterData

	//Testi dell'anteprima, preparati quando cambia la scelta
	previewIcon, previewName, previewText, costText string
}

func NewCastleScene(adventureData *adventure.Adventure) *CastleScene {
	s := &CastleScene{
		SceneData: container.NewScene(guihandler.LoadImage("asset/background/ui/Menu_Background.png")),
		AdvData:   adventureData,
		layer:     container.Layer{Duration: 12, DX: 30},
		order:     backendbridge.Order{Quantity: 1, Item: model.PozioniCuraPiccole},
	}
	if img, ok := guihandler.TryLoadImage("asset/background/area/Castle.png"); ok {
		s.Background.Image = img
	}
	s.content = container.NewPanel(s.Panel.GetComponent().Area, nil)

	for i, a := range castleActions {
		btn := component.NewTextButton(a.name, guihandler.MediumSize,
			guihandler.Area{X: 32, Y: 88 + float64(i)*66, Width: 240, Height: 56},
			func() { s.setAction(backendbridge.CastleAction(i)) })
		s.actionBtns = append(s.actionBtns, btn)
		s.AddChild(container.Child{C: btn})
	}
	inventory := component.NewTextButton("Inventario", guihandler.NormalSize,
		guihandler.Area{X: 32, Y: 572, Width: 240, Height: 50}, func() { inventoryscene.Open(s.AdvData) })
	inventory.Shortcuts = []ebiten.Key{ebiten.KeyI}
	leave := component.NewTextButton("Torna alla mappa", guihandler.NormalSize,
		guihandler.Area{X: 32, Y: 638, Width: 240, Height: 50}, func() { gui.Game.RemoveScene(nil) })
	s.AddChild(container.Child{C: inventory}, container.Child{C: leave},
		container.Child{C: pausescene.NewMenuButton(guihandler.Area{X: container.GameWidth - 112, Y: 14, Width: 92, Height: 36},
			func() *adventure.Adventure { return s.AdvData })})

	s.setAction(backendbridge.Heal)
	return s
}

func (s *CastleScene) setAction(a backendbridge.CastleAction) {
	s.action = a
	for i, btn := range s.actionBtns {
		btn.Selected = i == int(a)
	}
	//La forgia produce solo equipaggiamento
	if a == backendbridge.Craft && s.order.Kind == backendbridge.ItemOrder {
		s.order.Kind = backendbridge.WeaponOrder
	}
	s.layer.Restart()
	s.rebuild()
}

// rebuild ricrea il contenuto in base alle scelte correnti
func (s *CastleScene) rebuild() {
	s.content.Clear()
	s.confirm = component.NewTextButton(castleActions[s.action].confirm, guihandler.MediumSize,
		guihandler.Area{X: castlePreview.X + 20, Y: castlePreview.Y + castlePreview.Height - 70, Width: castlePreview.Width - 40, Height: 50}, s.submit)
	s.add(s.confirm)

	var cost []backendbridge.Cost
	var known bool
	if s.action == backendbridge.Heal {
		s.buildHeal()
		cost, known = backendbridge.Castle.HealCost(s.AdvData, s.patients)
	} else {
		s.buildOrder()
		cost, known = backendbridge.Castle.OrderCost(s.AdvData, s.action, s.order)
	}
	s.costText = describeCost(cost, known)

	available, reason := backendbridge.Castle.Available(s.action)
	s.confirm.Locked = !available
	s.confirm.Tooltip = reason
	if available && s.action == backendbridge.Heal && len(s.patients) == 0 {
		s.confirm.Locked = true
		s.confirm.Tooltip = "Scegli almeno un personaggio"
	}
}

func describeCost(cost []backendbridge.Cost, known bool) string {
	if !known {
		return "da definire"
	}
	parts := make([]string, 0, len(cost))
	for _, c := range cost {
		parts = append(parts, fmt.Sprintf("%d %s", c.Amount, c.Item))
	}
	if len(parts) == 0 {
		return "gratis"
	}
	return strings.Join(parts, ", ")
}

func (s *CastleScene) add(c component.Component) {
	s.content.AddChild(container.Child{C: c})
}

// submit passa l'ordine al backend e ne riporta l'esito
func (s *CastleScene) submit() {
	var err error
	switch s.action {
	case backendbridge.Heal:
		err = backendbridge.Castle.Heal(s.AdvData, s.patients)
	case backendbridge.Buy:
		err = backendbridge.Castle.Buy(s.AdvData, s.order)
	case backendbridge.Craft:
		err = backendbridge.Castle.Craft(s.AdvData, s.order)
	}
	if err != nil {
		component.Notify(err.Error(), component.WarningToast)
		return
	}
	component.Notify(castleActions[s.action].done, component.SuccessToast)
	s.rebuild()
}

// RIPOSO

func (s *CastleScene) buildHeal() {
	characters := backendbridge.GetCharacters(s.AdvData)
	for i, c := range characters {
		area := guihandler.Area{X: castleContent.X + 24, Y: castleContent.Y + 74 + float64(i)*88, Width: 520, Height: 80}
		icon := guihandler.GetIcon(c.Name, c.EntityType)
		current, maximum := backendbridge.GetHp(c.GetEntity())
		btn := component.NewCardButton(area, func(screen *ebiten.Image, b *component.Button) {
			guihandler.DrawImageCover(screen, icon, guihandler.Area{X: area.X + 8, Y: area.Y + 8, Width: 64, Height: 64}, guihandler.Tint(1, 1))
			guihandler.DrawText(screen, c.Name, guihandler.NormalSize, guihandler.Parchment, area.X+88, area.Y+24, text.AlignStart, text.AlignCenter)
			guihandler.DrawText(screen, "HP "+guihandler.FormatNumber(current)+"/"+guihandler.FormatNumber(maximum), guihandler.SmallSize,
				guihandler.Muted, area.X+area.Width-16, area.Y+25, text.AlignEnd, text.AlignCenter)
			bar := guihandler.Area{X: area.X + 88, Y: area.Y + 46, Width: area.Width - 104, Height: 14}
			guihandler.FillArea(screen, bar, guihandler.SlotColor)
			bar.Width *= min(max(current/maximum, 0), 1)
			guihandler.FillArea(screen, bar, guihandler.Success)
		}, func() {
			if j := slices.Index(s.patients, c); j >= 0 {
				s.patients = slices.Delete(s.patients, j, j+1)
			} else {
				s.patients = append(s.patients, c)
			}
			s.rebuild()
		})
		btn.Selected = slices.Contains(s.patients, c)
		s.add(btn)
	}

	names := make([]string, 0, len(s.patients))
	for _, c := range s.patients {
		names = append(names, c.Name)
	}
	s.previewIcon, s.previewName = "asset/ui/icon/heal.png", "Riposo Curativo"
	s.previewText = "Scegli chi curare dall'elenco."
	if len(names) > 0 {
		s.previewText = "Personaggi scelti:\n" + strings.Join(names, "\n")
	}
}

// NEGOZIO E FORGIA

func (s *CastleScene) buildOrder() {
	kinds := []string{"Armi", "Armature", "Oggetti"}
	if s.action == backendbridge.Craft {
		kinds = kinds[:2]
	}
	s.addChoices("", castleContent.Y+66, 3, kinds, int(s.order.Kind), func(i int) { s.order.Kind = backendbridge.OrderKind(i) })

	y := castleContent.Y + 126
	switch s.order.Kind {
	case backendbridge.WeaponOrder:
		y = s.addChoices("Tipo", y, 3, names(weapon.TypeCount, guihandler.WeaponTypeName), int(s.order.WeaponType),
			func(i int) { s.order.WeaponType = weapon.WeaponType(i) })
		s.addChoices("Materiale", y, 3, names(weapon.SetCount, guihandler.WeaponSetName), int(s.order.WeaponSet),
			func(i int) { s.order.WeaponSet = weapon.WeaponSet(i) })
		s.previewIcon = guihandler.WeaponIconPath(s.order.WeaponType, s.order.WeaponSet)
		s.previewName = guihandler.WeaponName(s.order.WeaponType, s.order.WeaponSet)
		main, sub := weaponStats(s.order.WeaponSet)
		s.previewText = "Statistiche:\n" + strings.Join(guihandler.StatLines(main, sub), "\n")

	case backendbridge.ArmorOrder:
		y = s.addChoices("Pezzo", y, 3, names(armor.TypeCount, armor.ArmorPieceType.String), int(s.order.ArmorPiece),
			func(i int) { s.order.ArmorPiece = armor.ArmorPieceType(i) })
		s.addChoices("Set", y, 3, names(armor.SetCount, armor.ArmorSet.String), int(s.order.ArmorSet),
			func(i int) { s.order.ArmorSet = armor.ArmorSet(i) })
		s.previewIcon = guihandler.ArmorIconPath(s.order.ArmorPiece, s.order.ArmorSet)
		s.previewName = s.order.ArmorPiece.String() + " · " + s.order.ArmorSet.String()
		s.previewText = "Bonus del set:\n" + strings.Join(guihandler.SetBonusLines(s.order.ArmorSet), "\n")

	case backendbridge.ItemOrder:
		//Le monete sono la valuta, non una merce
		y = s.addChoices("Oggetto", y, 3, names(model.ItemCount, model.Item.String)[1:], int(s.order.Item)-1,
			func(i int) { s.order.Item = model.Item(i + 1) })
		s.addQuantity(y)
		s.previewIcon = guihandler.ItemIconPath(s.order.Item)
		s.previewName = s.order.Item.String()
		s.previewText = fmt.Sprintf("Possedute: %d\nQuantità: %d", s.AdvData.Inventory.ItemInv[s.order.Item], s.order.Quantity)
	}
	s.previewText = guihandler.WrapText(s.previewText, guihandler.SmallSize, castlePreview.Width-48)
}

func names[T ~byte](count T, name func(T) string) []string {
	list := make([]string, 0, count)
	for i := range count {
		list = append(list, name(i))
	}
	return list
}

var weaponStatsCache = map[weapon.WeaponSet][2][]stat.Stat{}

// weaponStats legge le statistiche di un'arma creandone una di esempio (la rarità è casuale e qui non serve)
func weaponStats(set weapon.WeaponSet) (main, sub []stat.Stat) {
	stats, ok := weaponStatsCache[set]
	if !ok {
		w := weapon.NewWeapon(weapon.Sword, set)
		stats = [2][]stat.Stat{w.MainStats, w.SubStats}
		weaponStatsCache[set] = stats
	}
	return stats[0], stats[1]
}

// addChoices aggiunge una griglia di opzioni a scelta singola e restituisce la y successiva
func (s *CastleScene) addChoices(title string, y float64, columns int, options []string, selected int, choose func(i int)) float64 {
	x := castleContent.X + 24
	if title != "" {
		s.add(component.NewLabel(title, guihandler.Muted, guihandler.NormalSize, guihandler.NoneSpace, text.AlignStart, text.AlignCenter,
			guihandler.Area{X: x, Y: y, Width: 520, Height: 24}))
		y += 30
	}
	const gap, height = 8, 42
	width := (524 - gap*float64(columns-1)) / float64(columns)
	for i, option := range options {
		btn := component.NewTextButton(guihandler.WrapText(option, guihandler.SmallSize, width-12), guihandler.SmallSize, guihandler.Area{
			X: x + float64(i%columns)*(width+gap), Y: y + float64(i/columns)*(height+gap), Width: width, Height: height,
		}, func() {
			choose(i)
			s.rebuild()
		})
		btn.Selected = i == selected
		s.add(btn)
	}
	rows := (len(options) + columns - 1) / columns
	return y + float64(rows)*(height+gap) + 14
}

func (s *CastleScene) addQuantity(y float64) {
	x := castleContent.X + 24
	s.add(component.NewLabel("Quantità", guihandler.Muted, guihandler.NormalSize, guihandler.NoneSpace, text.AlignStart, text.AlignCenter,
		guihandler.Area{X: x, Y: y, Width: 520, Height: 24}))
	for i, delta := range [...]int{-10, -1, 1, 10} {
		btn := component.NewTextButton(fmt.Sprintf("%+d", delta), guihandler.NormalSize,
			guihandler.Area{X: x + float64(i)*78, Y: y + 32, Width: 70, Height: 42}, func() {
				s.order.Quantity = min(max(s.order.Quantity+delta, 1), 99)
				s.rebuild()
			})
		s.add(btn)
	}
}

func (s *CastleScene) Update() error {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		pausescene.Open(s.AdvData)
		return nil
	}
	s.layer.Update()
	if err := s.Panel.Update(); err != nil {
		return err
	}
	return s.content.Update()
}
func (s *CastleScene) Draw(screen *ebiten.Image) {
	s.Background.Draw(screen)
	drawTopBar(screen, s.AdvData)
	guihandler.DrawText(screen, guihandler.GetAreaInfo(s.AdvData.Inventory.Area).Name, guihandler.LargeSize, guihandler.Gold,
		container.GameWidth/2, 32, text.AlignCenter, text.AlignCenter)
	s.Panel.DrawChildren(screen)
	s.layer.Draw(screen, s.drawContent)
}

func (s *CastleScene) drawContent(screen *ebiten.Image) {
	guihandler.DrawFrame(screen, castleContent, guihandler.PanelColor)
	guihandler.DrawText(screen, castleActions[s.action].title, guihandler.LargeSize, guihandler.Gold,
		castleContent.X+24, castleContent.Y+36, text.AlignStart, text.AlignCenter)

	p := castlePreview
	guihandler.FillArea(screen, p, guihandler.SlotColor)
	guihandler.StrokeArea(screen, p, 1, guihandler.GoldDark)
	guihandler.DrawIcon(screen, s.previewIcon, s.previewName, guihandler.Area{X: p.CenterX() - 60, Y: p.Y + 24, Width: 120, Height: 120}, 1)
	guihandler.DrawText(screen, s.previewName, guihandler.NormalSize, guihandler.Gold, p.CenterX(), p.Y+170, text.AlignCenter, text.AlignCenter)
	guihandler.DrawText(screen, s.previewText, guihandler.SmallSize, guihandler.Parchment, p.X+24, p.Y+200, text.AlignStart, text.AlignStart)
	guihandler.DrawText(screen, "Costo: "+s.costText, guihandler.NormalSize, guihandler.Parchment, p.X+24, p.Y+p.Height-116, text.AlignStart, text.AlignCenter)
	if ok, _ := backendbridge.Castle.Available(s.action); !ok {
		guihandler.DrawText(screen, "Non ancora disponibile", guihandler.SmallSize, guihandler.Danger, p.X+24, p.Y+p.Height-90, text.AlignStart, text.AlignCenter)
	}
	if s.action == backendbridge.Craft {
		s.drawMaterials(screen)
	}
	s.content.Draw(screen)
}

// drawMaterials mostra i materiali posseduti sotto le scelte della forgia
func (s *CastleScene) drawMaterials(screen *ebiten.Image) {
	x, y := castleContent.X+24, castleContent.Y+castleContent.Height-92
	guihandler.DrawText(screen, "Materiali posseduti", guihandler.NormalSize, guihandler.Muted, x, y, text.AlignStart, text.AlignCenter)
	for i, item := range [...]model.Item{model.PellicciaLupo, model.Scaglie, model.Ossa} {
		icon := guihandler.Area{X: x + float64(i)*176, Y: y + 20, Width: 44, Height: 44}
		guihandler.DrawIcon(screen, guihandler.ItemIconPath(item), item.String(), icon, 1)
		guihandler.DrawText(screen, item.String(), guihandler.SmallSize, guihandler.Muted, icon.X+52, icon.Y+13, text.AlignStart, text.AlignCenter)
		guihandler.DrawText(screen, fmt.Sprint(s.AdvData.Inventory.ItemInv[item]), guihandler.NormalSize, guihandler.Parchment, icon.X+52, icon.Y+33, text.AlignStart, text.AlignCenter)
	}
}

func (s *CastleScene) GetSceneData() *container.SceneData {
	return s.SceneData
}

func (s *CastleScene) Layout(outsideWidth, outsideHeight int) (int, int) {
	return container.GameWidth, container.GameHeight
}
