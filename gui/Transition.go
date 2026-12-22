package gui

import (
	"slices"

	"github.com/KONshougun/K-game/gui/component/container"
	guihandler "github.com/KONshougun/K-game/gui/guiHandler"
	"github.com/hajimehoshi/ebiten/v2"
)

const transitionDuration = 20

// transition sfuma l'ultima immagine della scena precedente sopra quella nuova
type transition struct {
	from     []container.Scene //scene da fotografare al prossimo Draw
	snapshot *ebiten.Image
	t        float64 //da 0 a 1; 1 = nessuna transizione
}

func (tr *transition) start(scenes []container.Scene) {
	//Due cambi ravvicinati (es. ritorno alla mappa e subito combattimento) sono un'unica transizione
	if tr.t >= 0.3 {
		tr.from = slices.Clone(visibleScenes(scenes))
	}
	tr.t = 0
}

func (tr *transition) update() {
	if tr.t < 1 {
		tr.t = min(1, tr.t+guihandler.Prefs.AnimationSpeed/transitionDuration)
	}
}

func (tr *transition) capture() {
	if tr.from == nil {
		return
	}
	if tr.snapshot == nil {
		tr.snapshot = ebiten.NewImage(container.GameWidth, container.GameHeight)
	}
	tr.snapshot.Clear()
	drawScenes(tr.snapshot, tr.from)
	tr.from = nil
}

func (tr *transition) draw(screen *ebiten.Image) {
	if tr.t >= 1 || tr.snapshot == nil {
		return
	}
	opts := ebiten.DrawImageOptions{}
	opts.ColorScale.ScaleAlpha(float32(1 - guihandler.EaseOut(tr.t)))
	screen.DrawImage(tr.snapshot, &opts)
}
