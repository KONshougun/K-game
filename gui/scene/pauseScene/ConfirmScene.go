package pausescene

import (
	"github.com/KONshougun/K-game/gui"
	"github.com/KONshougun/K-game/gui/component"
	"github.com/KONshougun/K-game/gui/component/container"
	guihandler "github.com/KONshougun/K-game/gui/guiHandler"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// ConfirmScene chiede conferma prima di un'azione che non si può annullare
type ConfirmScene struct {
	*container.Modal
}

func OpenConfirm(title, message, confirm string, onConfirm func()) {
	s := &ConfirmScene{Modal: container.NewModal(title, 460, 250)}
	w := s.Window

	s.Add(component.NewLabel(guihandler.WrapText(message, guihandler.NormalSize, w.Width-80), guihandler.Parchment,
		guihandler.NormalSize, 23, text.AlignCenter, text.AlignCenter,
		guihandler.Area{X: w.X + 30, Y: w.Y + 76, Width: w.Width - 60, Height: 80}))
	s.Add(component.NewTextButton("Annulla", guihandler.MediumSize,
		guihandler.Area{X: w.X + 40, Y: w.Y + w.Height - 74, Width: 180, Height: 48}, closeTop))
	s.Add(component.NewTextButton(confirm, guihandler.MediumSize,
		guihandler.Area{X: w.X + w.Width - 220, Y: w.Y + w.Height - 74, Width: 180, Height: 48}, func() {
			closeTop()
			onConfirm()
		}))
	gui.Game.AddScene(s)
}

func (s *ConfirmScene) Update() error {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		closeTop()
		return nil
	}
	return s.Modal.Update()
}
