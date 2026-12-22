package component

import (
	"image/color"
	"strings"

	guihandler "github.com/KONshougun/K-game/gui/guiHandler"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

const logPadding = 14

type LogConsole struct {
	*ComponentData
	*Background
	text    guihandler.Text
	size    guihandler.TextSize
	content guihandler.Area
}

func NewLogConsole(background *ebiten.Image, c color.Color, size guihandler.TextSize, space guihandler.TextLineSpacing,
	horizontalAlign, verticalAlign text.Align, area guihandler.Area) *LogConsole {
	l := &LogConsole{
		ComponentData: NewComponentData(area),
		Background:    NewBackground(background, area),
		text:          guihandler.NewText("", c, size, space, horizontalAlign, verticalAlign),
		size:          size,
		content:       area.Inset(logPadding),
	}
	return l
}
func (l *LogConsole) GetComponent() *ComponentData {
	return l.ComponentData
}
func (l *LogConsole) Update() error {
	return l.Background.Update()
}
func (l *LogConsole) Draw(screen *ebiten.Image) {
	l.Background.Draw(screen)
	guihandler.StrokeArea(screen, l.ComponentData.Area, 2, guihandler.GoldDark)
	a := l.content
	l.text.Layout.GeoM.Reset()
	l.text.Layout.GeoM.Translate(a.X+a.Width/2*float64(l.text.Layout.PrimaryAlign), a.Y+a.Height/2*float64(l.text.Layout.SecondaryAlign))
	text.Draw(screen, l.text.Content, l.text.Face, l.text.Layout)
}

// AddText aggiunge una riga in fondo, mandandola a capo se serve, ed elimina quelle più vecchie
func (l *LogConsole) AddText(str string) {
	if l.text.Content != "" {
		l.text.Content += "\n"
	}
	l.text.Content += guihandler.WrapText(str, l.size, l.content.Width)
	for !l.text.Fit(l.content) && l.RemoveText() {
	}
}

// RemoveText elimina la riga più vecchia. Restituisce false se ne resta una sola.
func (l *LogConsole) RemoveText() bool {
	_, rest, found := strings.Cut(l.text.Content, "\n")
	if found {
		l.text.Content = rest
	}
	return found
}
