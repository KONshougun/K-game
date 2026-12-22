package container

import (
	guihandler "github.com/KONshougun/K-game/gui/guiHandler"
	"github.com/hajimehoshi/ebiten/v2"
)

// Layer anima la comparsa di un gruppo di elementi: scorrimento, ingrandimento e dissolvenza.
// Le aree degli elementi non cambiano: si trasforma solo l'immagine finale.
type Layer struct {
	Duration float64 //in tick
	DX, DY   float64 //spostamento iniziale
	Scale    float64 //scala iniziale; 0 equivale a 1

	t float64
}

// Immagine di appoggio condivisa: un solo Layer alla volta la usa, durante il proprio Draw
var scratch *ebiten.Image

func (l *Layer) Restart() {
	l.t = 0
}
func (l *Layer) Done() bool {
	return l.t >= l.Duration
}
func (l *Layer) Update() {
	if !l.Done() {
		l.t += guihandler.Prefs.AnimationSpeed
	}
}

// Draw disegna il contenuto con l'animazione in corso. draw non può usare a sua volta un Layer.
func (l *Layer) Draw(screen *ebiten.Image, draw func(screen *ebiten.Image)) {
	if l.Done() {
		draw(screen)
		return
	}
	if scratch == nil {
		scratch = ebiten.NewImage(GameWidth, GameHeight)
	}
	scratch.Clear()
	draw(scratch)

	t := guihandler.EaseOut(l.t / l.Duration)
	scale := 1.0
	if l.Scale != 0 {
		scale = l.Scale + (1-l.Scale)*t
	}
	opts := ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	opts.GeoM.Translate(-GameWidth/2, -GameHeight/2)
	opts.GeoM.Scale(scale, scale)
	opts.GeoM.Translate(GameWidth/2+l.DX*(1-t), GameHeight/2+l.DY*(1-t))
	opts.ColorScale.ScaleAlpha(float32(t))
	screen.DrawImage(scratch, &opts)
}
