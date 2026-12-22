package container

import (
	"image/color"

	"github.com/KONshougun/K-game/gui/component"
	guihandler "github.com/KONshougun/K-game/gui/guiHandler"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// Overlay è una scena che lascia visibile quella sottostante (che resta ferma)
type Overlay interface {
	Scene
	IsOverlay()
}

// Modal è la base delle finestre in sovrimpressione: titolo, riquadro e comparsa animata
type Modal struct {
	*SceneData
	Title  string
	Window guihandler.Area

	layer Layer
	dim   float64
}

func NewModal(title string, width, height float64) *Modal {
	screen := guihandler.Area{Width: GameWidth, Height: GameHeight}
	return &Modal{
		SceneData: &SceneData{Panel: NewPanel(screen, nil)},
		Title:     title,
		Window:    screen.Centered(width, height),
		layer:     Layer{Duration: 12, DY: 24, Scale: 0.96},
	}
}

func (m *Modal) IsOverlay() {}

func (m *Modal) Add(children ...component.Component) {
	for _, c := range children {
		m.AddChild(Child{C: c})
	}
}

func (m *Modal) Update() error {
	m.layer.Update()
	m.dim = guihandler.Approach(m.dim, 1, 0.2)
	return m.Panel.Update()
}

func (m *Modal) Draw(screen *ebiten.Image) {
	m.DrawWith(screen, nil)
}

// DrawWith disegna la finestra e poi il contenuto aggiuntivo, sopra i figli
func (m *Modal) DrawWith(screen *ebiten.Image, content func(screen *ebiten.Image)) {
	guihandler.FillArea(screen, m.Panel.GetComponent().Area, color.NRGBA{A: uint8(170 * m.dim)})
	m.layer.Draw(screen, func(screen *ebiten.Image) {
		guihandler.DrawFrame(screen, m.Window, color.NRGBA{38, 25, 16, 252})
		if m.Title != "" {
			guihandler.DrawText(screen, m.Title, guihandler.LargeSize, guihandler.Gold,
				m.Window.CenterX(), m.Window.Y+36, text.AlignCenter, text.AlignCenter)
			guihandler.FillArea(screen, guihandler.Area{X: m.Window.X + 40, Y: m.Window.Y + 62, Width: m.Window.Width - 80, Height: 1},
				guihandler.GoldDark)
		}
		m.Panel.Draw(screen)
		if content != nil {
			content(screen)
		}
	})
}

func (m *Modal) GetSceneData() *SceneData {
	return m.SceneData
}
func (m *Modal) Layout(outsideWidth, outsideHeight int) (int, int) {
	return GameWidth, GameHeight
}
