package component

import (
	"image/color"

	guihandler "github.com/KONshougun/K-game/gui/guiHandler"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

type Label struct {
	*ComponentData

	guihandler.Text

	//Testo già adattato all'area: viene ricalcolato solo se cambia Content
	fitted, fittedFrom string
	ready              bool
}

func NewLabel(str string, c color.Color, size guihandler.TextSize, space guihandler.TextLineSpacing,
	horizontalAlign, verticalAlign text.Align, area guihandler.Area) *Label {
	return &Label{
		ComponentData: NewComponentData(area),

		Text: guihandler.NewText(str, c, size, space, horizontalAlign, verticalAlign),
	}
}

func (l *Label) GetComponent() *ComponentData {
	return l.ComponentData
}
func (l *Label) SetColor(c color.Color) {
	l.Layout.ColorScale.Reset()
	l.Layout.ColorScale.ScaleWithColor(c)
}
func (l *Label) Update() error {
	return nil
}
func (l *Label) Draw(screen *ebiten.Image) {
	if !l.ready || l.fittedFrom != l.Content {
		l.fitted = l.fitText()
		l.fittedFrom = l.Content
		l.ready = true
	}
	l.Layout.GeoM.Reset()
	l.Layout.GeoM.Translate(l.X+l.Width/2*float64(l.Layout.PrimaryAlign), l.Y+l.Height/2*float64(l.Layout.SecondaryAlign))
	text.Draw(screen, l.fitted, l.Face, l.Layout)
}

// Accorcia il testo finché entra nell'area, senza modificare Content
func (l *Label) fitText() string {
	const suffix = "..."

	if l.Text.Fit(l.Area) {
		return l.Text.Content
	}

	str := []rune(l.Text.Content)
	for len(str) > 0 {
		str = str[:len(str)-1]
		// Evita che il testo finisca con un newline prima di "..."
		if len(str) > 0 && str[len(str)-1] == '\n' {
			continue
		}
		if fitted := string(str) + suffix; l.Text.FitString(fitted, l.Area) {
			return fitted
		}
	}
	return ""
}
