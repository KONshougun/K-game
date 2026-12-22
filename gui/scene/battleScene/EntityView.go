package battlescene

import (
	"fmt"
	"image"
	"image/color"
	"math"

	"github.com/KONshougun/K-game/gui/component"
	"github.com/KONshougun/K-game/gui/component/container"
	guihandler "github.com/KONshougun/K-game/gui/guiHandler"
	"github.com/KONshougun/K-game/model/entity"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// Durate in tick a velocità normale
const (
	attackDuration = 40.0
	attackHit      = 22.0 //istante in cui il colpo arriva a segno (5° fotogramma)
	hurtDuration   = 32.0
	deathDuration  = 60.0
	fadeDuration   = 24.0
	idleFrame      = 9.0

	spriteTop = 56.0 //spazio occupato da nome e barre
)

type viewState byte

const (
	idle viewState = iota
	attacking
	hurt
	dying
)

// EntityView mostra un'entità in combattimento. Legge i dati del backend, non li modifica.
type EntityView struct {
	*container.Panel
	Data *entity.EntityData

	Active     bool //è il suo turno
	Targetable bool //selezionabile come bersaglio
	Aimed      bool //evidenziata come bersaglio

	avatar     *ebiten.Image
	animations map[viewState]*guihandler.SpriteSheet

	state     viewState
	stateTime float64
	time      float64
	aim       float64 //comparsa del mirino, da 0 a 1
	defending bool
}

func NewEntityView(data *entity.EntityData, area guihandler.Area) *EntityView {

	e := &EntityView{
		Panel:  container.NewPanel(area, nil),
		Data:   data,
		avatar: guihandler.GetAvatar(data.Name, data.EntityType),
		animations: map[viewState]*guihandler.SpriteSheet{
			idle:      guihandler.GetAnimation(data.Name, data.EntityType, guihandler.IdleAnimation),
			attacking: guihandler.GetAnimation(data.Name, data.EntityType, guihandler.AttackAnimation),
			hurt:      guihandler.GetAnimation(data.Name, data.EntityType, guihandler.DefenseAnimation),
			dying:     guihandler.GetAnimation(data.Name, data.EntityType, guihandler.DeathAnimation),
		},
	}

	bar := func(t component.BarType, y, height float64) *component.ProgressBar {
		return component.NewProgressBar(t, data, component.BorderOptions{}, guihandler.Area{
			X: area.X + 6, Y: area.Y + y, Width: area.Width - 12, Height: height,
		})
	}
	healthBar := bar(component.HealthBar, 18, 16)
	healthBar.ShowText = true
	e.AddChild(container.Child{C: healthBar},
		container.Child{C: bar(component.StaminaBar, 35, 5)},
		container.Child{C: bar(component.ManaBar, 41, 5)})

	return e
}

func (e *EntityView) area() guihandler.Area {
	return e.Panel.GetComponent().Area
}

// ANIMAZIONI

func (e *EntityView) setState(s viewState) {
	e.state = s
	e.stateTime = 0
}

func (e *EntityView) PlayAttack() { e.setState(attacking) }

// PlayHurt anima un colpo subito; missed mostra solo la difesa
func (e *EntityView) PlayHurt(missed bool) {
	e.defending = missed
	e.setState(hurt)
}
func (e *EntityView) PlayDeath() {
	e.Active, e.Targetable, e.Aimed = false, false, false
	e.setState(dying)
}

// IsGone indica che l'animazione di morte è terminata
func (e *EntityView) IsGone() bool {
	return e.state == dying && e.stateTime >= deathDuration+fadeDuration
}

// Center è il punto da cui partono le scritte dei danni
func (e *EntityView) Center() (float64, float64) {
	a := e.area()
	return a.CenterX(), a.Y + spriteTop + (a.Height-spriteTop)*0.35
}

func (e *EntityView) Update() error {
	speed := guihandler.Prefs.AnimationSpeed
	e.time += speed
	e.stateTime += speed
	if (e.state == attacking && e.stateTime >= attackDuration) || (e.state == hurt && e.stateTime >= hurtDuration) {
		e.setState(idle)
	}
	target := 0.0
	if e.Aimed {
		target = 1
	}
	e.aim = guihandler.Approach(e.aim, target, 0.3)
	return e.Panel.Update()
}

// frame sceglie il fotogramma corrente; nil se l'entità non ha spritesheet
func (e *EntityView) frame() *ebiten.Image {
	sheet := e.animations[e.state]
	if sheet == nil {
		if sheet = e.animations[idle]; sheet == nil {
			return nil
		}
		return sheet.Frames[int(e.time/idleFrame)%len(sheet.Frames)]
	}
	n := float64(len(sheet.Frames))
	i := 0.0
	switch e.state {
	case idle:
		return sheet.Frames[int(e.time/idleFrame)%len(sheet.Frames)]
	case attacking:
		i = e.stateTime / attackDuration * n
	case hurt:
		i = e.stateTime / hurtDuration * n
	case dying:
		i = e.stateTime / deathDuration * n
	}
	return sheet.Frames[min(int(i), len(sheet.Frames)-1)]
}

func (e *EntityView) Draw(screen *ebiten.Image) {
	area := e.area()
	alpha, tint, dx := 1.0, 1.0, 0.0
	forward := 1.0
	if e.Data.EntityType == entity.Enemy {
		forward = -1
	}

	switch e.state {
	case attacking:
		//Affondo verso l'avversario e ritorno
		dx = forward * 46 * math.Sin(math.Pi*min(1, e.stateTime/attackDuration))
	case hurt:
		p := 1 - e.stateTime/hurtDuration
		if e.defending {
			dx = -forward * 26 * math.Sin(math.Pi*p)
		} else {
			dx = 9 * p * math.Sin(e.stateTime*1.4)
			tint = 1 - 0.65*p
		}
	case dying:
		tint = 0.7
		alpha = 1 - max(0, (e.stateTime-deathDuration)/fadeDuration)
		if e.animations[dying] == nil {
			alpha = 1 - min(1, e.stateTime/(deathDuration*0.6))
		}
	}

	sprite := guihandler.Area{X: area.X + dx, Y: area.Y + spriteTop, Width: area.Width, Height: area.Height - spriteTop}
	if e.Active || e.aim > 0 {
		c := guihandler.Gold
		strength := 0.55 + 0.2*math.Sin(e.time*0.12)
		if e.aim > 0 {
			c, strength = guihandler.Danger, e.aim
		}
		drawGlow(screen, sprite, guihandler.WithAlpha(c, strength))
	} else {
		drawGlow(screen, sprite, color.NRGBA{0, 0, 0, uint8(130 * alpha)})
	}

	var scale ebiten.ColorScale
	//Un colpo subito tinge di rosso, la morte scurisce
	if e.state == hurt {
		scale.Scale(1, float32(tint), float32(tint), 1)
	} else {
		scale = guihandler.Tint(tint, 1)
	}
	scale.ScaleAlpha(float32(alpha))
	e.drawSprite(screen, sprite, scale)

	if e.state == dying {
		return
	}
	if e.aim > 0 {
		drawReticle(screen, sprite.Inset(-4-8*(1-e.aim)), guihandler.WithAlpha(guihandler.Danger, e.aim))
	} else if e.Targetable {
		drawReticle(screen, sprite, guihandler.WithAlpha(guihandler.Parchment, 0.4+0.2*math.Sin(e.time*0.12)))
	}

	name := guihandler.Parchment
	if e.Active {
		name = guihandler.Gold
	}
	plate := guihandler.Area{X: area.X + 6, Y: area.Y, Width: area.Width - 12, Height: 18}
	guihandler.FillArea(screen, plate, color.NRGBA{16, 10, 6, 170})
	guihandler.DrawText(screen, fmt.Sprintf("%s  Lv.%d", e.Data.Name, e.Data.Level), guihandler.SmallSize, name, plate.CenterX(), plate.CenterY(), text.AlignCenter, text.AlignCenter)
	e.Panel.Draw(screen)
	e.drawBuffs(screen, area)
}

func (e *EntityView) drawSprite(screen *ebiten.Image, sprite guihandler.Area, scale ebiten.ColorScale) {
	if frame := e.frame(); frame != nil {
		//I fotogrammi sono più larghi del corpo: possono sporgere dallo spazio assegnato
		w := sprite.Height * float64(frame.Bounds().Dx()) / float64(frame.Bounds().Dy()) * 1.08
		wide := guihandler.Area{X: sprite.CenterX() - w*0.46, Y: sprite.Y - sprite.Height*0.08, Width: w, Height: sprite.Height * 1.08}
		guihandler.DrawImageFit(screen, frame, wide, scale)
		return
	}
	//Senza spritesheet un leggero movimento evita l'effetto "figurina"
	sprite = sprite.Move(0, 2*math.Sin(e.time*0.05+sprite.X))
	if guihandler.IsOpaque(e.avatar) {
		//Il ritratto ha lo sfondo: lo presento come una carta
		card := sprite.Inset(4)
		guihandler.DrawImageCover(screen, e.avatar, card, scale)
		border := guihandler.GoldDark
		border.A = uint8(255 * scale.A())
		guihandler.StrokeArea(screen, card, 3, border)
		return
	}
	guihandler.DrawImageFit(screen, e.avatar, sprite, scale)
}

func (e *EntityView) drawBuffs(screen *ebiten.Image, area guihandler.Area) {
	buffs, debuffs := 0, 0
	for i := range e.Data.Buffs {
		if e.Data.Buffs[i].IsBuff {
			buffs++
		} else {
			debuffs++
		}
	}
	x := area.X + 6
	badge := func(str string, c color.NRGBA) {
		w := guihandler.TextWidth(str, guihandler.SmallSize) + 10
		box := guihandler.Area{X: x, Y: area.Y + 48, Width: w, Height: 17}
		guihandler.FillArea(screen, box, color.NRGBA{16, 11, 8, 215})
		guihandler.StrokeArea(screen, box, 1, c)
		guihandler.DrawText(screen, str, guihandler.SmallSize, c, box.CenterX(), box.CenterY(), text.AlignCenter, text.AlignCenter)
		x += w + 3
	}
	if buffs > 0 {
		badge(fmt.Sprintf("Buff %d", buffs), guihandler.Success)
	}
	if debuffs > 0 {
		badge(fmt.Sprintf("Debuff %d", debuffs), guihandler.Danger)
	}
}

func (e *EntityView) GetComponent() *component.ComponentData {
	return e.Panel.GetComponent()
}

// DISEGNO

func shadowText(screen *ebiten.Image, str string, size guihandler.TextSize, c color.NRGBA, x, y float64) {
	guihandler.DrawText(screen, str, size, color.NRGBA{0, 0, 0, 220}, x+1, y+1, text.AlignCenter, text.AlignCenter)
	guihandler.DrawText(screen, str, size, c, x, y, text.AlignCenter, text.AlignCenter)
}

// drawReticle disegna i quattro angoli del mirino
func drawReticle(screen *ebiten.Image, a guihandler.Area, c color.NRGBA) {
	const length, width = 20, 3
	for _, right := range [2]bool{false, true} {
		for _, bottom := range [2]bool{false, true} {
			h := guihandler.Area{X: a.X, Y: a.Y, Width: length, Height: width}
			v := guihandler.Area{X: a.X, Y: a.Y, Width: width, Height: length}
			if right {
				h.X, v.X = a.X+a.Width-length, a.X+a.Width-width
			}
			if bottom {
				h.Y, v.Y = a.Y+a.Height-width, a.Y+a.Height-length
			}
			guihandler.FillArea(screen, h, c)
			guihandler.FillArea(screen, v, c)
		}
	}
}

var glow *ebiten.Image

// drawGlow disegna un'ellisse sfumata ai piedi dell'entità: ombra, turno attivo o bersaglio
func drawGlow(screen *ebiten.Image, sprite guihandler.Area, c color.NRGBA) {
	if glow == nil {
		const size = 64
		img := image.NewRGBA(image.Rect(0, 0, size, size))
		for y := range size {
			for x := range size {
				d := math.Hypot(float64(x)-size/2+0.5, float64(y)-size/2+0.5) / (size / 2)
				a := uint8(255 * max(0, 1-d*d))
				img.SetRGBA(x, y, color.RGBA{a, a, a, a})
			}
		}
		glow = ebiten.NewImageFromImage(img)
	}
	w, h := sprite.Width*1.25, 40.0
	opts := ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	opts.GeoM.Scale(w/64, h/64)
	opts.GeoM.Translate(sprite.CenterX()-w/2, sprite.Y+sprite.Height-h*0.62)
	opts.ColorScale.ScaleWithColor(c)
	screen.DrawImage(glow, &opts)
}
