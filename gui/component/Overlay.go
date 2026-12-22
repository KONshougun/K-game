package component

import (
	"image/color"
	"strings"

	guihandler "github.com/KONshougun/K-game/gui/guiHandler"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// Tooltip e notifiche sono comuni a tutte le scene: gui.GameStruct li aggiorna e li disegna per ultimi.

const (
	tooltipDelay = 18 //tick con il mouse fermo sullo stesso elemento
	tooltipWidth = 300

	toastDuration = 210
	toastWidth    = 340
	maxToasts     = 4
)

var tooltip struct {
	requested string //testo richiesto in questo tick
	current   string
	wrapped   string
	ticks     int
}

// ShowTooltip va chiamata in Update a ogni tick in cui il suggerimento deve restare visibile
func ShowTooltip(str string) {
	tooltip.requested = str
}

type ToastKind byte

const (
	InfoToast ToastKind = iota
	SuccessToast
	WarningToast
)

type toast struct {
	content string
	kind    ToastKind
	ticks   int
	y       float64
}

var toasts []*toast

// Notify mostra una notifica temporanea in alto a destra
func Notify(str string, kind ToastKind) {
	content := guihandler.WrapText(str, guihandler.SmallSize, toastWidth-36)
	//Ripetere lo stesso messaggio lo rinnova, non ne aggiunge un altro
	for _, t := range toasts {
		if t.content == content {
			t.ticks = min(t.ticks, toastDuration/2)
			return
		}
	}
	toasts = append(toasts, &toast{content: content, kind: kind, y: -1})
	if len(toasts) > maxToasts {
		toasts = toasts[1:]
	}
}

// UpdateOverlay va chiamata una volta per tick, dopo l'Update della scena
func UpdateOverlay() {
	if tooltip.requested != tooltip.current {
		tooltip.current = tooltip.requested
		tooltip.wrapped = guihandler.WrapText(tooltip.current, guihandler.SmallSize, tooltipWidth-24)
		tooltip.ticks = 0
	}
	tooltip.ticks++
	tooltip.requested = ""

	alive := toasts[:0]
	y := 64.0
	for _, t := range toasts {
		t.ticks++
		if t.ticks >= toastDuration {
			continue
		}
		if t.y < 0 {
			t.y = y
		}
		t.y = guihandler.Approach(t.y, y, 0.2)
		y += t.height() + 8
		alive = append(alive, t)
	}
	clear(toasts[len(alive):])
	toasts = alive
}

func (t *toast) height() float64 {
	return float64(strings.Count(t.content, "\n")+1)*float64(guihandler.SmallSize)*1.4 + 22
}

func DrawOverlay(screen *ebiten.Image) {
	width := float64(screen.Bounds().Dx())
	for _, t := range toasts {
		c := [...]color.NRGBA{guihandler.Info, guihandler.Success, guihandler.Gold}[t.kind]
		in := guihandler.EaseOut(float64(t.ticks) / 14)
		alpha := min(1, float64(toastDuration-t.ticks)/25)
		area := guihandler.Area{X: width - (toastWidth+16)*in, Y: t.y, Width: toastWidth, Height: t.height()}
		guihandler.FillArea(screen, area, guihandler.WithAlpha(color.NRGBA{26, 18, 12, 245}, alpha))
		guihandler.StrokeArea(screen, area, 1, guihandler.WithAlpha(c, 0.6*alpha))
		guihandler.FillArea(screen, guihandler.Area{X: area.X, Y: area.Y, Width: 5, Height: area.Height}, guihandler.WithAlpha(c, alpha))
		guihandler.DrawText(screen, t.content, guihandler.SmallSize, guihandler.WithAlpha(guihandler.Parchment, alpha),
			area.X+18, area.CenterY(), text.AlignStart, text.AlignCenter)
	}

	if !guihandler.Prefs.Tooltips || tooltip.current == "" || tooltip.ticks < tooltipDelay {
		return
	}
	w := 0.0
	lines := strings.Split(tooltip.wrapped, "\n")
	for _, line := range lines {
		w = max(w, guihandler.TextWidth(line, guihandler.SmallSize))
	}
	x, y := ebiten.CursorPositionF()
	area := guihandler.Area{X: x + 16, Y: y + 18, Width: w + 24, Height: float64(len(lines))*float64(guihandler.SmallSize)*1.4 + 16}
	//Resta sempre dentro lo schermo
	area.X = max(4, min(area.X, width-area.Width-4))
	if area.Y+area.Height > float64(screen.Bounds().Dy())-4 {
		area.Y = y - area.Height - 10
	}
	guihandler.FillArea(screen, area, color.NRGBA{22, 15, 10, 248})
	guihandler.StrokeArea(screen, area, 1, guihandler.Gold)
	guihandler.DrawText(screen, tooltip.wrapped, guihandler.SmallSize, guihandler.Parchment, area.X+12, area.CenterY(),
		text.AlignStart, text.AlignCenter)
}
