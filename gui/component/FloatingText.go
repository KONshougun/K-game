package component

import (
	"image/color"

	guihandler "github.com/KONshougun/K-game/gui/guiHandler"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

const floatingDuration = 60

type floating struct {
	content string
	color   color.NRGBA
	size    guihandler.TextSize
	x, y    float64
	age     float64
}

// FloatingTexts gestisce le scritte che salgono e svaniscono (danni, schivate, ...)
type FloatingTexts struct {
	items []*floating
}

func (f *FloatingTexts) Add(str string, c color.NRGBA, size guihandler.TextSize, x, y float64) {
	//Impila le scritte nate insieme nello stesso punto
	for _, t := range f.items {
		if t.x == x && t.age < 10 {
			y -= float64(size)
		}
	}
	f.items = append(f.items, &floating{content: str, color: c, size: size, x: x, y: y})
}

func (f *FloatingTexts) Update(ticks float64) {
	alive := f.items[:0]
	for _, t := range f.items {
		t.age += ticks
		if t.age < floatingDuration {
			alive = append(alive, t)
		}
	}
	clear(f.items[len(alive):])
	f.items = alive
}

func (f *FloatingTexts) Draw(screen *ebiten.Image) {
	for _, t := range f.items {
		p := t.age / floatingDuration
		alpha := min(1, (1-p)*2.5)
		y := t.y - 56*guihandler.EaseOut(p)
		guihandler.DrawText(screen, t.content, t.size, color.NRGBA{0, 0, 0, uint8(200 * alpha)}, t.x+2, y+2, text.AlignCenter, text.AlignCenter)
		guihandler.DrawText(screen, t.content, t.size, guihandler.WithAlpha(t.color, alpha), t.x, y, text.AlignCenter, text.AlignCenter)
	}
}
