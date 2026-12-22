package inventoryscene

import (
	"fmt"
	"strings"

	"github.com/KONshougun/K-game/game/adventure"
	"github.com/KONshougun/K-game/gui"
	backendbridge "github.com/KONshougun/K-game/gui/backendBridge"
	"github.com/KONshougun/K-game/gui/component"
	"github.com/KONshougun/K-game/gui/component/container"
	guihandler "github.com/KONshougun/K-game/gui/guiHandler"
	"github.com/KONshougun/K-game/model"
	"github.com/KONshougun/K-game/model/entity/character"
	"github.com/KONshougun/K-game/model/equipment/armor"
	"github.com/KONshougun/K-game/model/equipment/weapon"
	"github.com/KONshougun/K-game/model/stat"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// Tab è una sezione dell'inventario
type Tab byte

const (
	CharactersTab Tab = iota
	WeaponsTab
	ArmorsTab
	ItemsTab

	tabCount
)

var tabNames = [tabCount]string{"Personaggi", "Armi", "Armature", "Oggetti"}

// InventoryScene consulta l'inventario. È in sola lettura: il backend non offre ancora scambi di equipaggiamento o uso di oggetti.
type InventoryScene struct {
	*container.Modal
	adv *adventure.Adventure

	tab      Tab
	tabs     []*component.Button
	content  *container.Panel //elementi della sezione aperta
	paint    func(screen *ebiten.Image)
	body     guihandler.Area
	selected int //personaggio mostrato
}

// Open apre l'inventario sopra la scena corrente
func Open(adv *adventure.Adventure) {
	gui.Game.AddScene(New(adv, CharactersTab))
}

func New(adv *adventure.Adventure, tab Tab) *InventoryScene {
	s := &InventoryScene{Modal: container.NewModal("Inventario", 1080, 640), adv: adv}
	w := s.Window
	s.body = guihandler.Area{X: w.X + 30, Y: w.Y + 134, Width: w.Width - 60, Height: w.Height - 164}
	s.content = container.NewPanel(s.Panel.GetComponent().Area, nil)

	for i := range tabCount {
		btn := component.NewTextButton(tabNames[i], guihandler.NormalSize,
			guihandler.Area{X: w.X + 30 + float64(i)*172, Y: w.Y + 78, Width: 160, Height: 40}, func() { s.setTab(i) })
		s.tabs = append(s.tabs, btn)
		s.Add(btn)
	}
	s.Add(component.NewTextButton("Chiudi", guihandler.NormalSize,
		guihandler.Area{X: w.X + w.Width - 150, Y: w.Y + 78, Width: 120, Height: 40}, closeInventory))
	s.setTab(tab)
	return s
}

func closeInventory() {
	gui.Game.RemoveScene(nil)
}

func (s *InventoryScene) setTab(tab Tab) {
	s.tab = tab
	for i, btn := range s.tabs {
		btn.Selected = Tab(i) == tab
	}
	s.content.Clear()
	s.paint = nil
	switch tab {
	case CharactersTab:
		s.showCharacters()
	case WeaponsTab:
		s.showWeapons()
	case ArmorsTab:
		s.showArmors()
	case ItemsTab:
		s.showItems()
	}
}

func (s *InventoryScene) Update() error {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) || inpututil.IsKeyJustPressed(ebiten.KeyI) {
		closeInventory()
		return nil
	}
	if err := s.Modal.Update(); err != nil {
		return err
	}
	return s.content.Update()
}

func (s *InventoryScene) Draw(screen *ebiten.Image) {
	s.DrawWith(screen, func(screen *ebiten.Image) {
		s.content.Draw(screen)
		if s.paint != nil {
			s.paint(screen)
		}
	})
}

func (s *InventoryScene) addCard(area guihandler.Area, tooltip string, paint func(screen *ebiten.Image, b *component.Button), f func()) *component.Button {
	btn := component.NewCardButton(area, paint, f)
	btn.Tooltip = tooltip
	s.content.AddChild(container.Child{C: btn})
	return btn
}

// PERSONAGGI

func (s *InventoryScene) showCharacters() {
	characters := backendbridge.GetCharacters(s.adv)
	if len(characters) == 0 {
		return
	}
	s.selected = min(s.selected, len(characters)-1)
	for i, c := range characters {
		area := guihandler.Area{X: s.body.X, Y: s.body.Y + float64(i)*58, Width: 200, Height: 52}
		icon := guihandler.GetIcon(c.Name, c.EntityType)
		btn := s.addCard(area, "", func(screen *ebiten.Image, b *component.Button) {
			guihandler.DrawImageCover(screen, icon, guihandler.Area{X: area.X + 6, Y: area.Y + 6, Width: 40, Height: 40}, guihandler.Tint(1, 1))
			guihandler.DrawText(screen, c.Name, guihandler.NormalSize, guihandler.Parchment, area.X+56, area.Y+17, text.AlignStart, text.AlignCenter)
			guihandler.DrawText(screen, fmt.Sprintf("Livello %d", c.Level), guihandler.SmallSize, guihandler.Muted, area.X+56, area.Y+36, text.AlignStart, text.AlignCenter)
		}, func() {
			s.selected = i
			s.setTab(CharactersTab)
		})
		btn.Selected = i == s.selected
	}

	c := characters[s.selected]
	s.showEquipment(c)
	s.paint = s.paintCharacter(c)
}

func (s *InventoryScene) showEquipment(c *character.CharacterData) {
	x, y := s.body.X+440, s.body.Y+316
	const size = 64.0
	slot := func(i int, path, name, tooltip string, empty bool) {
		area := guihandler.Area{X: x + float64(i)*96, Y: y + 28, Width: size, Height: size}
		s.addCard(area, tooltip, func(screen *ebiten.Image, b *component.Button) {
			alpha := 1.0
			if empty {
				alpha = 0.45
			}
			guihandler.DrawIcon(screen, path, name, area, alpha)
			guihandler.DrawText(screen, name, guihandler.SmallSize, guihandler.WithAlpha(guihandler.Muted, 0.4+0.6*alpha),
				area.CenterX(), area.Y+size+13, text.AlignCenter, text.AlignCenter)
		}, nil)
	}
	for i, w := range c.Weapons {
		slot(i, guihandler.WeaponIconPath(w.Type, w.Set), guihandler.WeaponTypeName(w.Type), guihandler.DescribeWeapon(w), false)
	}
	for t := range armor.TypeCount {
		i := len(c.Weapons) + int(t)
		if piece := c.Armor.GetPiece(t); piece != nil {
			slot(i, "", t.String(), describeArmor(piece), false)
		} else {
			slot(i, "", t.String(), t.String()+": nessun pezzo equipaggiato", true)
		}
	}
}

func (s *InventoryScene) paintCharacter(c *character.CharacterData) func(screen *ebiten.Image) {
	avatar := guihandler.GetAvatar(c.Name, c.EntityType)
	stats := c.CalculateStats()
	classes := make([]string, 0, len(c.Classes))
	for _, class := range c.Classes {
		classes = append(classes, class.String())
	}

	return func(screen *ebiten.Image) {
		body := s.body
		portrait := guihandler.Area{X: body.X + 216, Y: body.Y, Width: 200, Height: 330}
		guihandler.DrawFrame(screen, portrait, guihandler.SlotColor)
		guihandler.DrawImageFit(screen, avatar, portrait.Inset(12), guihandler.Tint(1, 1))

		x := portrait.X
		y := portrait.Y + portrait.Height + 20
		guihandler.DrawText(screen, c.Name, guihandler.MediumSize, guihandler.Gold, x, y, text.AlignStart, text.AlignCenter)
		guihandler.DrawText(screen, fmt.Sprintf("Lv. %d", c.Level), guihandler.NormalSize, guihandler.Parchment,
			x+portrait.Width, y, text.AlignEnd, text.AlignCenter)
		guihandler.DrawText(screen, strings.Join(classes, ", "), guihandler.SmallSize, guihandler.Muted, x, y+22, text.AlignStart, text.AlignCenter)
		bar := guihandler.Area{X: x, Y: y + 38, Width: portrait.Width, Height: 14}
		DrawXpBar(screen, bar, c)
		hp, maxHp := backendbridge.GetHp(c.GetEntity())
		guihandler.DrawText(screen, "Vita "+guihandler.FormatNumber(hp)+"/"+guihandler.FormatNumber(maxHp),
			guihandler.SmallSize, guihandler.Parchment, x, bar.Y+30, text.AlignStart, text.AlignCenter)

		sx := body.X + 440
		guihandler.DrawText(screen, "Statistiche (equipaggiamento incluso)", guihandler.NormalSize, guihandler.Gold, sx, body.Y+10, text.AlignStart, text.AlignCenter)
		for i := range stat.StatCount {
			col, row := int(i)%2, int(i)/2
			cx, cy := sx+float64(col)*285, body.Y+40+float64(row)*26
			guihandler.FillArea(screen, guihandler.Area{X: cx, Y: cy + 12, Width: 260, Height: 1}, guihandler.WithAlpha(guihandler.GoldDark, 0.5))
			guihandler.DrawText(screen, i.String(), guihandler.SmallSize, guihandler.Muted, cx, cy, text.AlignStart, text.AlignCenter)
			guihandler.DrawText(screen, fmt.Sprintf("%.1f", stats[i]), guihandler.SmallSize, guihandler.Parchment, cx+260, cy, text.AlignEnd, text.AlignCenter)
		}
		guihandler.DrawText(screen, "Equipaggiamento", guihandler.NormalSize, guihandler.Gold, sx, body.Y+328, text.AlignStart, text.AlignCenter)
	}
}

// DrawXpBar mostra l'esperienza verso il livello successivo
func DrawXpBar(screen *ebiten.Image, area guihandler.Area, c *character.CharacterData) {
	guihandler.FillArea(screen, area, guihandler.SlotColor)
	str := "Livello massimo"
	rate := 1.0
	if !c.MaxLvl {
		rate = min(max(c.Xp/c.XpRequired, 0), 1)
		str = fmt.Sprintf("XP %.0f/%.0f", c.Xp, c.XpRequired)
	}
	fill := area
	fill.Width *= rate
	guihandler.FillArea(screen, fill, guihandler.GoldDark)
	guihandler.StrokeArea(screen, area, 1, guihandler.WithAlpha(guihandler.Gold, 0.5))
	guihandler.DrawText(screen, str, guihandler.SmallSize, guihandler.Parchment, area.CenterX(), area.CenterY(), text.AlignCenter, text.AlignCenter)
}

// GRIGLIE

const (
	cellWidth  = 246.0
	cellHeight = 84.0
	columns    = 4
	maxCells   = columns * 5
)

func (s *InventoryScene) cell(i int) guihandler.Area {
	return guihandler.Area{
		X: s.body.X + float64(i%columns)*(cellWidth+12), Y: s.body.Y + float64(i/columns)*(cellHeight+10),
		Width: cellWidth, Height: cellHeight,
	}
}

func (s *InventoryScene) addCell(i int, icon, name, detail, tooltip string, owned bool) {
	area := s.cell(i)
	s.addCard(area, tooltip, func(screen *ebiten.Image, b *component.Button) {
		alpha := 1.0
		if !owned {
			alpha = 0.4
		}
		guihandler.DrawIcon(screen, icon, name, guihandler.Area{X: area.X + 10, Y: area.Y + 12, Width: 60, Height: 60}, alpha)
		title := guihandler.WrapText(name, guihandler.SmallSize, cellWidth-90)
		guihandler.DrawText(screen, title, guihandler.SmallSize, guihandler.WithAlpha(guihandler.Parchment, alpha), area.X+82, area.Y+28, text.AlignStart, text.AlignCenter)
		guihandler.DrawText(screen, detail, guihandler.SmallSize, guihandler.WithAlpha(guihandler.Gold, alpha), area.X+82, area.Y+62, text.AlignStart, text.AlignCenter)
	}, nil)
}

func (s *InventoryScene) emptyMessage(str string) {
	s.paint = func(screen *ebiten.Image) {
		guihandler.DrawText(screen, str, guihandler.NormalSize, guihandler.Muted, s.body.CenterX(), s.body.CenterY(), text.AlignCenter, text.AlignCenter)
	}
}

func (s *InventoryScene) showWeapons() {
	i := 0
	for _, w := range s.adv.Inventory.WeaponInv {
		if w == nil || i == maxCells {
			continue
		}
		detail := fmt.Sprintf("Rarità %d · Lv. %d", w.Rarity, w.Level)
		tooltip := guihandler.DescribeWeapon(w)
		if owner := s.ownerOf(w); owner != "" {
			detail = "In uso: " + owner
			tooltip += "\nEquipaggiata da " + owner
		}
		s.addCell(i, guihandler.WeaponIconPath(w.Type, w.Set), guihandler.WeaponName(w.Type, w.Set), detail, tooltip, true)
		i++
	}
	if i == 0 {
		s.emptyMessage("Nessuna arma nell'inventario")
	}
}

func (s *InventoryScene) ownerOf(w *weapon.Weapon) string {
	for _, c := range backendbridge.GetCharacters(s.adv) {
		for _, equipped := range c.Weapons {
			if equipped == w {
				return c.Name
			}
		}
	}
	return ""
}

func (s *InventoryScene) showArmors() {
	i := 0
	for _, a := range s.adv.Inventory.ArmorInv {
		if a == nil || i == maxCells {
			continue
		}
		//Tipo e set del pezzo non sono leggibili dall'esterno del package armor
		s.addCell(i, "", "Pezzo d'armatura", fmt.Sprintf("Rarità %d · Lv. %d", a.Rarity, a.Level), describeArmor(a), true)
		i++
	}
	if i == 0 {
		s.emptyMessage("Nessuna armatura nell'inventario")
	}
}

func describeArmor(a *armor.ArmorPiece) string {
	return fmt.Sprintf("Rarità %d · Livello %d/%d\n%s", a.Rarity, a.Level, a.MaxLevel,
		strings.Join(guihandler.StatLines(a.MainStats, a.SubStats), "\n"))
}

func (s *InventoryScene) showItems() {
	i := 0
	for item := range model.ItemCount {
		n := s.adv.Inventory.ItemInv[item]
		s.addCell(i, guihandler.ItemIconPath(item), item.String(), fmt.Sprintf("Quantità: %d", n), "", n > 0)
		i++
	}
	for item := range model.UniqueItemCount {
		owned := s.adv.Inventory.UniqueItemInv[item]
		detail := "Non trovato"
		if owned {
			detail = "Ottenuto"
		}
		s.addCell(i, guihandler.UniqueItemIconPath(item), item.String(), detail, "Oggetto unico", owned)
		i++
	}
}
