package guihandler

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// Colori comuni dell'interfaccia
var (
	Gold      = color.NRGBA{226, 184, 96, 255}
	GoldDark  = color.NRGBA{128, 92, 44, 255}
	Parchment = color.NRGBA{240, 226, 200, 255}
	Muted     = color.NRGBA{178, 158, 130, 255}
	Danger    = color.NRGBA{232, 96, 80, 255}
	Success   = color.NRGBA{128, 208, 112, 255}
	Info      = color.NRGBA{120, 184, 236, 255}

	PanelColor = color.NRGBA{34, 22, 14, 232}
	SlotColor  = color.NRGBA{20, 13, 9, 220}
)

// WithAlpha moltiplica l'opacità di un colore
func WithAlpha(c color.NRGBA, a float64) color.NRGBA {
	c.A = uint8(float64(c.A) * min(max(a, 0), 1))
	return c
}

func FillArea(screen *ebiten.Image, a Area, c color.Color) {
	vector.FillRect(screen, float32(a.X), float32(a.Y), float32(a.Width), float32(a.Height), c, false)
}

// StrokeArea disegna il bordo all'interno dell'area
func StrokeArea(screen *ebiten.Image, a Area, width float64, c color.Color) {
	a = a.Inset(width / 2)
	vector.StrokeRect(screen, float32(a.X), float32(a.Y), float32(a.Width), float32(a.Height), float32(width), c, false)
}

// DrawFrame disegna il riquadro standard dei pannelli: fondo, doppio bordo e angoli
func DrawFrame(screen *ebiten.Image, a Area, fill color.Color) {
	FillArea(screen, a, fill)
	StrokeArea(screen, a, 2, GoldDark)
	StrokeArea(screen, a.Inset(4), 1, WithAlpha(Gold, 0.35))
	const s = 6
	for _, x := range [2]float64{a.X, a.X + a.Width - s} {
		for _, y := range [2]float64{a.Y, a.Y + a.Height - s} {
			FillArea(screen, Area{x, y, s, s}, Gold)
		}
	}
}

var drawOpts ebiten.DrawImageOptions

// DrawImageFit disegna l'immagine intera e centrata nell'area, mantenendo le proporzioni
func DrawImageFit(screen, img *ebiten.Image, a Area, tint ebiten.ColorScale) {
	w, h := float64(img.Bounds().Dx()), float64(img.Bounds().Dy())
	scale := min(a.Width/w, a.Height/h)
	drawOpts = ebiten.DrawImageOptions{Filter: ebiten.FilterLinear, ColorScale: tint}
	drawOpts.GeoM.Scale(scale, scale)
	drawOpts.GeoM.Translate(a.X+(a.Width-w*scale)/2, a.Y+(a.Height-h*scale)/2)
	screen.DrawImage(img, &drawOpts)
}

// DrawImageCover riempie tutta l'area, ritagliando ciò che sporge
func DrawImageCover(screen, img *ebiten.Image, a Area, tint ebiten.ColorScale) {
	w, h := float64(img.Bounds().Dx()), float64(img.Bounds().Dy())
	scale := max(a.Width/w, a.Height/h)
	drawOpts = ebiten.DrawImageOptions{Filter: ebiten.FilterLinear, ColorScale: tint}
	drawOpts.GeoM.Scale(scale, scale)
	drawOpts.GeoM.Translate(a.X+(a.Width-w*scale)/2, a.Y+(a.Height-h*scale)/2)
	clipped := screen.SubImage(a.Rect()).(*ebiten.Image)
	clipped.DrawImage(img, &drawOpts)
}

// Tint scurisce (brightness < 1) e regola l'opacità di un'immagine
func Tint(brightness, alpha float64) ebiten.ColorScale {
	var c ebiten.ColorScale
	b := float32(brightness)
	c.Scale(b, b, b, 1)
	c.ScaleAlpha(float32(alpha))
	return c
}
