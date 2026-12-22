package component

import (
	"image/color"

	guihandler "github.com/KONshougun/K-game/gui/guiHandler"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

type ButtonState byte

const (
	Normal ButtonState = iota
	MouseOver
	Pressed
	Locked

	CountBtnState
)

type Button struct {
	*ComponentData
	*Label

	Locked   bool
	Selected bool

	State [CountBtnState]*ebiten.Image

	OnClick func()

	Tooltip      string       //mostrato al passaggio del mouse, anche se il pulsante è bloccato
	Shortcuts    []ebiten.Key //tasti equivalenti al clic
	Framed       bool         //disegna il riquadro del tema al posto delle immagini
	Silent       bool         //nessuna reazione al passaggio del mouse (aree cliccabili a tutto schermo)
	PaintContent func(screen *ebiten.Image, b *Button)

	hover, press float64 //animazioni, da 0 a 1
}

func NewButton(states [CountBtnState]*ebiten.Image, label *Label, area guihandler.Area, f func()) *Button {
	b := &Button{
		ComponentData: NewComponentData(area),
		Label:         label,
		State:         states,
		OnClick:       f,
	}

	return b
}

// Immagini opzionali che sostituiscono il riquadro disegnato dal tema
var themeStates = [CountBtnState]string{
	Normal:    "asset/ui/component/button/button-normal.png",
	MouseOver: "asset/ui/component/button/button-hover.png",
	Pressed:   "asset/ui/component/button/button-pressed.png",
	Locked:    "asset/ui/component/button/button-locked.png",
}

// NewTextButton crea un pulsante con lo stile dell'interfaccia
func NewTextButton(str string, size guihandler.TextSize, area guihandler.Area, f func()) *Button {
	label := NewLabel(str, guihandler.Parchment, size, guihandler.TextLineSpacing(float64(size)*1.3),
		text.AlignCenter, text.AlignCenter, area.Inset(4))
	b := NewButton([CountBtnState]*ebiten.Image{}, label, area, f)
	b.Framed = true
	for i, path := range themeStates {
		b.State[i], _ = guihandler.TryLoadImage(path)
	}
	return b
}

// NewCardButton crea un pulsante il cui contenuto è disegnato da paint
func NewCardButton(area guihandler.Area, paint func(screen *ebiten.Image, b *Button), f func()) *Button {
	b := NewButton([CountBtnState]*ebiten.Image{}, nil, area, f)
	b.Framed = true
	b.PaintContent = paint
	return b
}

func (b *Button) GetComponent() *ComponentData {
	return b.ComponentData
}

func (b *Button) IsHovered() bool {
	return guihandler.IsMouseOver(b.ComponentData.Area)
}

func (b *Button) Update() error {
	hovered := b.IsHovered()
	target := 0.0
	if hovered && !b.Locked && !b.Silent {
		target = 1
		guihandler.RequestPointer()
	}
	b.hover = guihandler.Approach(b.hover, target, 0.25)
	b.press = guihandler.Approach(b.press, 0, 0.2)
	if hovered && b.Tooltip != "" {
		ShowTooltip(b.Tooltip)
	}

	if b.Label != nil {
		if err := b.Label.Update(); err != nil {
			return err
		}
	}
	if b.Locked {
		return nil
	}

	clicked := hovered && inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)
	for _, key := range b.Shortcuts {
		clicked = clicked || inpututil.IsKeyJustPressed(key)
	}
	if clicked {
		b.press = 1
		if b.OnClick != nil {
			b.OnClick()
		}
	}
	return nil
}

func (b *Button) Draw(screen *ebiten.Image) {
	if img := b.stateImage(); img != nil {
		opts := ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
		opts.GeoM.Scale(b.ComponentData.Width/float64(img.Bounds().Dx()), b.ComponentData.Height/float64(img.Bounds().Dy()))
		opts.GeoM.Translate(b.ComponentData.X, b.ComponentData.Y)
		if b.Locked && b.State[Locked] == nil {
			opts.ColorScale = guihandler.Tint(0.4, 1)
		}
		screen.DrawImage(img, &opts)
	} else if b.Framed {
		b.drawFrame(screen)
	}

	if b.PaintContent != nil {
		b.PaintContent(screen, b)
	}
	if b.Label != nil {
		c := guihandler.Parchment
		if b.Locked {
			c = guihandler.WithAlpha(guihandler.Muted, 0.55)
		} else if b.Selected {
			c = guihandler.Gold
		}
		if b.Framed {
			b.Label.SetColor(c)
		}
		b.Label.Draw(screen)
	}
}

func (b *Button) drawFrame(screen *ebiten.Image) {
	area := b.ComponentData.Area.Inset(2 * b.press)
	light := uint8(26 * b.hover)
	fill := color.NRGBA{58 + light, 36 + light, 20 + light/2, 240}
	border := guihandler.WithAlpha(guihandler.Gold, 0.45+0.55*b.hover)
	switch {
	case b.Locked:
		fill = color.NRGBA{30, 24, 20, 225}
		border = guihandler.WithAlpha(guihandler.Muted, 0.3)
	case b.Selected:
		fill = color.NRGBA{98 + light/2, 62 + light/2, 26, 245}
		border = guihandler.Gold
	}
	guihandler.FillArea(screen, area, fill)
	if !b.Locked {
		//Riflesso sulla metà superiore
		guihandler.FillArea(screen, guihandler.Area{X: area.X, Y: area.Y, Width: area.Width, Height: area.Height * 0.45},
			color.NRGBA{255, 230, 180, uint8(10 + 14*b.hover)})
	}
	width := 1.5
	if b.Selected {
		width = 2.5
	}
	guihandler.StrokeArea(screen, area, width, border)
}

func (b *Button) stateImage() *ebiten.Image {
	if img := b.State[b.getState()]; img != nil {
		return img
	}
	return b.State[Normal]
}

func (b *Button) getState() ButtonState {
	switch {
	case b.Locked:
		return Locked
	case !b.IsHovered():
		return Normal
	case ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft):
		return Pressed
	}
	return MouseOver
}
