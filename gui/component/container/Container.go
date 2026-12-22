package container

import (
	"image/color"

	"github.com/KONshougun/K-game/gui/component"

	guihandler "github.com/KONshougun/K-game/gui/guiHandler"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type QoS int8

const (
	Fast   QoS = -1
	Normal QoS = 0
	Slow   QoS = 1

	QoSCount QoS = 3
)

// Posizione nell'array dei figli: QoS parte da -1. I Fast vengono aggiornati e disegnati per primi.
func (q QoS) index() int {
	return int(q - Fast)
}

type Child struct {
	C   component.Component
	QoS QoS
}

type Container interface {
	GetChildren() []component.Component
	AddChild(c ...Child) bool
	RemoveChild(ids ...uint8) bool
}

type ContainerData struct {
	*component.ComponentData
	*component.Background
	*Fade
}

func NewContainerData(area guihandler.Area, img *ebiten.Image) *ContainerData {
	return &ContainerData{
		ComponentData: component.NewComponentData(area),
		Background:    component.NewBackground(img, area),
		Fade: &Fade{
			Alpha:  0,
			Speed:  0,
			Active: false,
		},
	}
}

type Fade struct {
	Alpha  float32
	Speed  float32
	Active bool
}

func (f *Fade) FadeIn(speed float32) {
	f.Speed = -speed
	f.Active = true
}
func (f *Fade) FadeOut(speed float32) {
	f.Speed = speed
	f.Active = true
}

func (f *Fade) Update() {
	if !f.Active {
		return
	}

	f.Alpha += f.Speed

	if f.Alpha >= 1 {
		f.Alpha = 1
		f.Active = false
	}

	if f.Alpha <= 0 {
		f.Alpha = 0
		f.Active = false
	}
}
func (f *Fade) Draw(screen *ebiten.Image) {
	if f.Alpha <= 0 {
		return
	}
	b := screen.Bounds()
	vector.FillRect(screen, float32(b.Min.X), float32(b.Min.Y), float32(b.Dx()), float32(b.Dy()),
		color.NRGBA{A: uint8(f.Alpha * 255)}, false)
}
