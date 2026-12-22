package component

import (
	"image/color"
	"math"

	guihandler "github.com/KONshougun/K-game/gui/guiHandler"
	"github.com/KONshougun/K-game/model/entity"
	"github.com/KONshougun/K-game/model/stat"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

type BarType byte

const (
	HealthBar BarType = iota
	StaminaBar
	ManaBar
)

type BorderOptions struct {
	BorderColor color.Color
	BorderWidth float64
}

// barValue è uno strato della barra: il valore del backend e i colori con cui mostrarlo
type barValue struct {
	value  *float64
	colors []color.NRGBA

	shown float64 //frazione disegnata, insegue quella reale
	trail float64 //frazione persa di recente, si svuota più lentamente
}

type ProgressBar struct {
	*ComponentData

	MaxValue *float64
	values   []*barValue //in ordine di disegno

	Border          BorderOptions
	BackgroundColor color.Color
	BarType

	ShowText bool //scrive "attuale/massimo" sulla barra
	unit     string
	ready    bool
}

func NewProgressBar(t BarType, entityData *entity.EntityData, border BorderOptions, area guihandler.Area) *ProgressBar {
	p := &ProgressBar{
		ComponentData:   NewComponentData(area),
		BackgroundColor: color.NRGBA{12, 8, 6, 230},
		BarType:         t,
		Border:          border,
	}

	switch t {
	case HealthBar:
		p.MaxValue = &entityData.MaxHp
		p.unit = "HP"
		p.values = []*barValue{
			{value: &entityData.Stats[stat.Hp], colors: []color.NRGBA{
				{70, 180, 70, 255},
				{225, 190, 50, 255},
				{205, 45, 40, 255},
			}},
			{value: &entityData.Shield, colors: []color.NRGBA{
				{R: 245, G: 245, B: 245, A: 192},
			}},
		}
	case StaminaBar:
		p.MaxValue = &entityData.MaxSt
		p.unit = "ST"
		p.values = []*barValue{{value: &entityData.Stats[stat.St], colors: []color.NRGBA{
			{225, 175, 50, 255},
			{225, 125, 30, 255},
			{190, 60, 30, 255},
		}}}
	case ManaBar:
		p.MaxValue = &entityData.MaxMp
		p.unit = "MP"
		p.values = []*barValue{{value: &entityData.Stats[stat.Mp], colors: []color.NRGBA{
			{60, 150, 225, 255},
			{60, 90, 210, 255},
			{120, 60, 200, 255},
		}}}
	default:
		panic("tipo di barra sconosciuto")
	}

	return p
}

func (b *ProgressBar) GetComponent() *ComponentData {
	return b.ComponentData
}

// Frazione tra 0 e 1, valida anche con massimo zero o valori non finiti
func (b *ProgressBar) rate(v *barValue) float64 {
	rate := *v.value / *b.MaxValue
	if math.IsNaN(rate) {
		return 0
	}
	return min(max(rate, 0), 1)
}

func (b *ProgressBar) Update() error {
	for _, v := range b.values {
		rate := b.rate(v)
		if !b.ready {
			v.shown, v.trail = rate, rate
			continue
		}
		v.shown = guihandler.Approach(v.shown, rate, 0.25)
		if v.trail > v.shown {
			v.trail = guihandler.Approach(v.trail, v.shown, 0.05)
		} else {
			v.trail = v.shown
		}
	}
	b.ready = true
	return nil
}
func (b *ProgressBar) Draw(screen *ebiten.Image) {
	guihandler.FillArea(screen, b.Area, b.BackgroundColor)
	for _, v := range b.values {
		part := b.Area
		part.Width = b.Width * v.trail
		if v.trail > v.shown {
			guihandler.FillArea(screen, part, color.NRGBA{250, 235, 215, 150})
		}
		part.Width = b.Width * v.shown
		if part.Width > 0 {
			guihandler.FillArea(screen, part, barColor(v))
		}
	}

	if b.Border.BorderWidth > 0 && b.Border.BorderColor != nil {
		guihandler.StrokeArea(screen, b.Area, b.Border.BorderWidth, b.Border.BorderColor)
	}
	if b.ShowText {
		str := guihandler.FormatNumber(*b.values[0].value) + "/" + guihandler.FormatNumber(*b.MaxValue) + " " + b.unit
		guihandler.DrawText(screen, str, guihandler.SmallSize, color.White, b.CenterX(), b.CenterY(), text.AlignCenter, text.AlignCenter)
	}
}

func barColor(v *barValue) color.NRGBA {
	if len(v.colors) == 1 {
		return v.colors[0]
	}
	return ThreeColorLerp(v.colors, v.shown)
}

// COLOR
func LerpColor(a, b color.NRGBA, t float64) color.NRGBA {
	lerp := func(x, y uint8) uint8 { return uint8(float64(x) + (float64(y)-float64(x))*t) }
	return color.NRGBA{lerp(a.R, b.R), lerp(a.G, b.G), lerp(a.B, b.B), lerp(a.A, b.A)}
}

// ThreeColorLerp passa dal primo al terzo colore man mano che la barra si svuota
func ThreeColorLerp(colors []color.NRGBA, rate float64) color.NRGBA {
	// Curva esponenziale
	missing := math.Pow(1-rate, 2)
	if missing <= 0.5 {
		return LerpColor(colors[0], colors[1], missing/0.5)
	}
	return LerpColor(colors[1], colors[2], (missing-0.5)/0.5)
}
