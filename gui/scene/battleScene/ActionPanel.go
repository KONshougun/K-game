package battlescene

import (
	"fmt"
	"image/color"

	backendbridge "github.com/KONshougun/K-game/gui/backendBridge"
	"github.com/KONshougun/K-game/gui/component"
	"github.com/KONshougun/K-game/gui/component/container"
	guihandler "github.com/KONshougun/K-game/gui/guiHandler"

	"github.com/KONshougun/K-game/model/entity"
	"github.com/KONshougun/K-game/model/stat"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

const noAbility = -1

// ActionPanel guida il turno del giocatore: prima l'abilità, poi (se serve) i bersagli.
type ActionPanel struct {
	*container.Panel //icona e barre, sempre visibili
	scene            *BattleScene
	actor            *entity.EntityData

	abilities *container.Panel
	reasons   []string //perché un'abilità non è utilizzabile

	//Scelta del bersaglio: attiva quando ability != noAbility
	ability int
	rule    backendbridge.TargetRule
	picked  []int
	targets *container.Panel

	layer container.Layer
	info  infoBox
}

// infoBox è il riquadro di testo a destra; viene riscritto solo quando cambia ciò che descrive
type infoBox struct {
	area        guihandler.Area
	title, body string
	color       color.NRGBA
	shown       int
}

const (
	infoPrompt = -1
	infoTarget = -2
	infoUnset  = -3
)

func NewActionMenu(s *BattleScene, data *entity.EntityData, abilitiesState []bool, strs []string, area guihandler.Area) *ActionPanel {
	p := &ActionPanel{
		Panel:   container.NewPanel(area, nil),
		scene:   s,
		actor:   data,
		reasons: strs,
		ability: noAbility,
		layer:   container.Layer{Duration: 12, DY: 36},
		info: infoBox{
			area:  guihandler.Area{X: area.X + 460, Y: area.Y + 14, Width: area.Width - 476, Height: 96},
			shown: infoUnset,
		},
	}

	bar := func(t component.BarType, y, height float64) container.Child {
		b := component.NewProgressBar(t, data, component.BorderOptions{BorderColor: guihandler.WithAlpha(guihandler.Gold, 0.4), BorderWidth: 1},
			guihandler.Area{X: area.X + 116, Y: area.Y + y, Width: 326, Height: height})
		b.ShowText = true
		return container.Child{C: b}
	}
	p.AddChild(bar(component.HealthBar, 42, 24), bar(component.StaminaBar, 70, 18), bar(component.ManaBar, 92, 18))

	p.abilities = container.NewPanel(area, nil)
	imgs := guihandler.GetAbilities(data.Name, data.EntityType, len(data.Abilities))
	for i := range data.Abilities {
		btn := component.NewCardButton(rowSlot(area, i, len(data.Abilities)), p.paintAbility(i, imgs[i]), func() { p.chooseAbility(i) })
		btn.Locked = !abilitiesState[i]
		btn.Shortcuts = digitKeys(i)
		p.abilities.AddChild(container.Child{C: btn})
	}

	return p
}

// rowSlot divide la fascia inferiore del pannello in n riquadri (almeno 4, per non allargarli troppo)
func rowSlot(area guihandler.Area, i, n int) guihandler.Area {
	const margin, gap = 16, 10
	w := (area.Width - 2*margin - gap*float64(max(n, 4)-1)) / float64(max(n, 4))
	return guihandler.Area{X: area.X + margin + float64(i)*(w+gap), Y: area.Y + 122, Width: w, Height: 80}
}

func digitKeys(i int) []ebiten.Key {
	if i > 8 {
		return nil
	}
	return []ebiten.Key{ebiten.KeyDigit1 + ebiten.Key(i), ebiten.KeyNumpad1 + ebiten.Key(i)}
}

// ABILITÀ

func (p *ActionPanel) paintAbility(i int, icon *ebiten.Image) func(screen *ebiten.Image, b *component.Button) {
	ability := &p.actor.Abilities[i]
	return func(screen *ebiten.Image, b *component.Button) {
		a := b.GetComponent().Area
		iconArea := guihandler.Area{X: a.X + 8, Y: a.Y + 8, Width: 64, Height: 64}
		brightness, alpha := 1.0, 1.0
		if b.Locked {
			brightness, alpha = 0.35, 0.55
		}
		guihandler.DrawImageFit(screen, icon, iconArea, guihandler.Tint(brightness, 1))

		x := iconArea.X + iconArea.Width + 9
		name := guihandler.WrapText(ability.Name, guihandler.SmallSize, a.X+a.Width-x-6)
		guihandler.DrawText(screen, name, guihandler.SmallSize, guihandler.WithAlpha(guihandler.Parchment, alpha), x, a.Y+24, text.AlignStart, text.AlignCenter)
		if b.Locked {
			guihandler.DrawText(screen, p.reasons[i], guihandler.SmallSize, guihandler.Danger, x, a.Y+62, text.AlignStart, text.AlignCenter)
			if ability.Unlock && ability.Cooldown >= 0 {
				//Il backend riabilita l'abilità quando Cooldown scende sotto zero
				shadowText(screen, fmt.Sprint(ability.Cooldown+1), guihandler.VeryLargeSize, guihandler.Parchment, iconArea.CenterX(), iconArea.CenterY())
			}
		} else {
			guihandler.DrawText(screen, costText(ability), guihandler.SmallSize, guihandler.Gold, x, a.Y+57, text.AlignStart, text.AlignCenter)
		}
		guihandler.DrawText(screen, fmt.Sprint(i+1), guihandler.SmallSize, guihandler.Muted, a.X+a.Width-7, a.Y+a.Height-10, text.AlignEnd, text.AlignCenter)
	}
}

func costText(a *entity.Ability) string {
	str := ""
	add := func(name string, flat float64, percent uint8) {
		if flat == 0 && percent == 0 {
			return
		}
		if str != "" {
			str += "\n"
		}
		str += name + " " + guihandler.FormatNumber(flat)
		if percent > 0 {
			str += fmt.Sprintf("+%d%%", percent)
		}
	}
	add("ST", a.StCost, a.StCostPercent)
	add("MP", a.MpCost, a.MpCostPercent)
	if str == "" {
		return "Gratuita"
	}
	return str
}

func (p *ActionPanel) chooseAbility(i int) {
	p.rule = backendbridge.GetTargetRule(p.scene.BtlData, p.actor, i)
	if p.rule.Count == 0 {
		//Abilità su sé stessi: nessun bersaglio da scegliere
		p.scene.Attack(p.actor, i, nil)
		return
	}
	if guihandler.Prefs.QuickTarget && len(p.rule.Allowed) == 1 {
		p.scene.Attack(p.actor, i, p.rule.Allowed)
		return
	}
	p.ability = i
	p.picked = p.picked[:0]
	p.buildTargets()
}

// BERSAGLI

func (p *ActionPanel) buildTargets() {
	area := p.Panel.GetComponent().Area
	opponents := p.scene.BtlData.GetOpponentsOf(p.actor.EntityType)
	p.targets = container.NewPanel(area, nil)
	for slot, idx := range p.rule.Allowed {
		btn := component.NewCardButton(rowSlot(area, slot, len(p.rule.Allowed)), p.paintTarget(slot, idx, opponents[idx]),
			func() { p.pick(idx) })
		btn.Shortcuts = digitKeys(slot)
		p.targets.AddChild(container.Child{C: btn})
	}
	back := component.NewTextButton("Indietro", guihandler.SmallSize,
		guihandler.Area{X: p.info.area.X + p.info.area.Width - 92, Y: p.info.area.Y + p.info.area.Height - 34, Width: 84, Height: 27},
		func() { p.Back() })
	back.Shortcuts = []ebiten.Key{ebiten.KeyBackspace}
	p.targets.AddChild(container.Child{C: back})
	p.scene.setTargetable(opponents, p.rule.Allowed)
}

func (p *ActionPanel) paintTarget(slot, idx int, e *entity.EntityData) func(screen *ebiten.Image, b *component.Button) {
	icon := guihandler.GetIcon(e.Name, e.EntityType)
	return func(screen *ebiten.Image, b *component.Button) {
		a := b.GetComponent().Area
		guihandler.DrawImageCover(screen, icon, guihandler.Area{X: a.X + 8, Y: a.Y + 8, Width: 64, Height: 64}, guihandler.Tint(1, 1))
		x := a.X + 81
		guihandler.DrawText(screen, fmt.Sprintf("%s  Lv.%d", e.Name, e.Level), guihandler.SmallSize, guihandler.Parchment, x, a.Y+22, text.AlignStart, text.AlignCenter)
		guihandler.DrawText(screen, "HP "+guihandler.FormatNumber(e.Stats[stat.Hp])+"/"+guihandler.FormatNumber(e.MaxHp),
			guihandler.SmallSize, guihandler.Gold, x, a.Y+42, text.AlignStart, text.AlignCenter)
		if n := p.timesPicked(idx); n > 0 {
			guihandler.DrawText(screen, fmt.Sprintf("Scelto ×%d", n), guihandler.SmallSize, guihandler.Danger, x, a.Y+62, text.AlignStart, text.AlignCenter)
		}
		guihandler.DrawText(screen, fmt.Sprint(slot+1), guihandler.SmallSize, guihandler.Muted, a.X+a.Width-7, a.Y+a.Height-10, text.AlignEnd, text.AlignCenter)
	}
}

func (p *ActionPanel) timesPicked(idx int) int {
	n := 0
	for _, t := range p.picked {
		if t == idx {
			n++
		}
	}
	return n
}

// pick aggiunge un bersaglio; raggiunto il numero richiesto l'abilità parte
func (p *ActionPanel) pick(idx int) {
	if p.rule.Different && p.timesPicked(idx) > 0 {
		for i := range p.picked {
			if p.picked[i] == idx {
				p.picked = append(p.picked[:i], p.picked[i+1:]...)
				break
			}
		}
		p.info.shown = infoUnset
		return
	}
	p.picked = append(p.picked, idx)
	p.info.shown = infoUnset
	if len(p.picked) == p.rule.Count {
		p.scene.Attack(p.actor, p.ability, p.picked)
	}
}

// Back torna alla scelta dell'abilità. Restituisce false se non c'è nulla da annullare.
func (p *ActionPanel) Back() bool {
	if p.ability == noAbility {
		return false
	}
	p.ability = noAbility
	p.picked = p.picked[:0]
	p.scene.setTargetable(nil, nil)
	return true
}

func (p *ActionPanel) Update() error {
	p.layer.Update()
	if err := p.Panel.Update(); err != nil {
		return err
	}
	if p.ability == noAbility {
		hovered := infoPrompt
		for i, c := range p.abilities.GetChildren() {
			if c.(*component.Button).IsHovered() {
				hovered = i
			}
		}
		p.describe(hovered)
		return p.abilities.Update()
	}

	p.describe(infoTarget)
	//I bersagli si possono scegliere anche cliccando direttamente sul campo di battaglia
	opponents := p.scene.BtlData.GetOpponentsOf(p.actor.EntityType)
	cards := p.targets.GetChildren()
	for slot, idx := range p.rule.Allowed {
		view := p.scene.find(opponents[idx])
		if view == nil {
			continue
		}
		onField := guihandler.IsMouseOver(view.area())
		view.Aimed = onField || cards[slot].(*component.Button).IsHovered() || p.timesPicked(idx) > 0
		if onField {
			guihandler.RequestPointer()
			if guihandler.IsClicked(view.area()) {
				p.pick(idx)
				return nil
			}
		}
	}
	return p.targets.Update()
}

// describe aggiorna il riquadro informativo
func (p *ActionPanel) describe(what int) {
	if p.info.shown == what {
		return
	}
	p.info.shown = what
	p.info.color = guihandler.Muted
	width := p.info.area.Width - 24
	switch what {
	case infoPrompt:
		p.info.title = "Scegli un'abilità"
		p.info.body = "Passa il mouse su un'abilità per i dettagli."
	case infoTarget:
		p.info.title = fmt.Sprintf("%s: scegli il bersaglio", p.actor.Abilities[p.ability].Name)
		p.info.body = "Clicca una carta o l'avversario sul campo."
		if p.rule.Count > 1 {
			p.info.body = fmt.Sprintf("Bersagli scelti: %d di %d", len(p.picked), p.rule.Count)
		}
		width -= 90 //spazio per il pulsante Indietro
	default:
		a := &p.actor.Abilities[what]
		p.info.title = a.Name
		p.info.body = a.Description
		if p.info.body == "" {
			p.info.body = fmt.Sprintf("Colpisce %d bersaglio.", a.TargetCount)
		}
		if a.CooldownCost > 0 {
			p.info.body += fmt.Sprintf("\nRicarica: %d", a.CooldownCost)
		}
		if p.reasons[what] != "" {
			p.info.body += "\n" + p.reasons[what]
			p.info.color = guihandler.Danger
		}
	}
	p.info.body = guihandler.WrapText(p.info.body, guihandler.SmallSize, width)
}

func (p *ActionPanel) Draw(screen *ebiten.Image) {
	p.layer.Draw(screen, p.drawContent)
}

func (p *ActionPanel) drawContent(screen *ebiten.Image) {
	area := p.Panel.GetComponent().Area
	icon := guihandler.Area{X: area.X + 16, Y: area.Y + 16, Width: 88, Height: 94}
	guihandler.DrawImageCover(screen, guihandler.GetIcon(p.actor.Name, p.actor.EntityType), icon, guihandler.Tint(1, 1))
	guihandler.StrokeArea(screen, icon, 2, guihandler.Gold)
	guihandler.DrawText(screen, p.actor.Name, guihandler.NormalSize, guihandler.Gold, area.X+116, area.Y+26, text.AlignStart, text.AlignCenter)
	guihandler.DrawText(screen, fmt.Sprintf("Livello %d", p.actor.Level), guihandler.SmallSize, guihandler.Muted, area.X+442, area.Y+27, text.AlignEnd, text.AlignCenter)
	p.Panel.Draw(screen)

	box := p.info.area
	guihandler.FillArea(screen, box, guihandler.SlotColor)
	guihandler.StrokeArea(screen, box, 1, guihandler.GoldDark)
	guihandler.DrawText(screen, p.info.title, guihandler.NormalSize, guihandler.Gold, box.X+12, box.Y+16, text.AlignStart, text.AlignCenter)
	guihandler.DrawText(screen, p.info.body, guihandler.SmallSize, p.info.color, box.X+12, box.Y+31, text.AlignStart, text.AlignStart)

	if p.ability == noAbility {
		p.abilities.Draw(screen)
	} else {
		p.targets.Draw(screen)
	}
}
