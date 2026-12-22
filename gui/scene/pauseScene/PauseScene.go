package pausescene

import (
	"github.com/KONshougun/K-game/game/adventure"
	"github.com/KONshougun/K-game/gui"
	"github.com/KONshougun/K-game/gui/component"
	"github.com/KONshougun/K-game/gui/component/container"
	guihandler "github.com/KONshougun/K-game/gui/guiHandler"
	inventoryscene "github.com/KONshougun/K-game/gui/scene/inventoryScene"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// PauseScene è il menu di pausa, apribile da ogni scena di gioco
type PauseScene struct {
	*container.Modal
}

// Open apre il menu di pausa. adv può essere nil: in quel caso l'inventario non è disponibile.
func Open(adv *adventure.Adventure) {
	gui.Game.AddScene(newPauseScene(adv))
}

func newPauseScene(adv *adventure.Adventure) *PauseScene {
	s := &PauseScene{Modal: container.NewModal("Pausa", 380, 430)}

	y := s.Window.Y + 88
	add := func(str string, f func()) *component.Button {
		btn := component.NewTextButton(str, guihandler.MediumSize, guihandler.Area{
			X: s.Window.X + 50, Y: y, Width: s.Window.Width - 100, Height: 50,
		}, f)
		y += 64
		s.Add(btn)
		return btn
	}

	add("Riprendi", closeTop)
	inventory := add("Inventario", func() { inventoryscene.Open(adv) })
	if adv == nil {
		inventory.Locked = true
		inventory.Tooltip = "L'inventario si consulta dalla mappa o dal castello"
	}
	add("Impostazioni", OpenSettings)
	add("Menu principale", func() {
		OpenConfirm("Tornare al menu?", "L'avventura in corso andrà persa: il salvataggio non è ancora disponibile.",
			"Abbandona", gui.Game.ReturnToRoot)
	})
	add("Esci dal gioco", OpenQuit)
	return s
}

func (s *PauseScene) Update() error {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		closeTop()
		return nil
	}
	return s.Modal.Update()
}

func closeTop() {
	gui.Game.RemoveScene(nil)
}

// OpenQuit chiede conferma e chiude il gioco
func OpenQuit() {
	OpenConfirm("Uscire dal gioco?", "I progressi non salvati andranno persi.", "Esci", gui.Game.Quit)
}

// NewMenuButton crea il pulsante che apre la pausa, uguale in tutte le scene
func NewMenuButton(area guihandler.Area, getAdv func() *adventure.Adventure) *component.Button {
	btn := component.NewTextButton("Menu", guihandler.NormalSize, area, func() { Open(getAdv()) })
	btn.Tooltip = "Pausa e impostazioni (Esc)"
	return btn
}
