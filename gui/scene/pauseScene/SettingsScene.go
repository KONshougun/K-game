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

// SettingsScene modifica guihandler.Prefs e la modalità video
type SettingsScene struct {
	*container.Modal
	rows []settingRow
}

// settingRow è una voce: il pulsante mostra il valore attuale e il clic passa al successivo
type settingRow struct {
	btn   *component.Button
	value func() string
}

var speeds = []struct {
	name  string
	value float64
}{{"Lenta", 0.6}, {"Normale", 1}, {"Veloce", 2}, {"Molto veloce", 5}}

func OpenSettings() {
	s := &SettingsScene{Modal: container.NewModal("Impostazioni", 620, 460)}
	prefs := &guihandler.Prefs

	s.addRow("Schermo intero", "Anche con il tasto F11",
		func() string { return onOff(ebiten.IsFullscreen()) },
		func() { ebiten.SetFullscreen(!ebiten.IsFullscreen()) })
	s.addRow("Velocità animazioni", "Regola anche il ritmo dei turni in combattimento", speedName, nextSpeed)
	s.addRow("Suggerimenti", "Riquadri informativi al passaggio del mouse",
		func() string { return onOff(prefs.Tooltips) },
		func() { prefs.Tooltips = !prefs.Tooltips })
	s.addRow("Bersaglio rapido", "Con un solo avversario salta la scelta del bersaglio",
		func() string { return onOff(prefs.QuickTarget) },
		func() { prefs.QuickTarget = !prefs.QuickTarget })
	s.addRow("Mostra FPS", "",
		func() string { return onOff(prefs.ShowFps) },
		func() { prefs.ShowFps = !prefs.ShowFps })

	w := s.Window
	s.Add(component.NewTextButton("Chiudi", guihandler.MediumSize,
		guihandler.Area{X: w.CenterX() - 90, Y: w.Y + w.Height - 64, Width: 180, Height: 46}, closeTop))
	gui.Game.AddScene(s)
}

func (s *SettingsScene) addRow(name, description string, value func() string, next func()) {
	y := s.Window.Y + 80 + float64(len(s.rows))*62
	x := s.Window.X + 40
	nameArea := guihandler.Area{X: x, Y: y, Width: 330, Height: 46}
	if description != "" {
		nameArea.Height = 24
		s.Add(component.NewLabel(description, guihandler.Muted, guihandler.SmallSize, guihandler.NoneSpace,
			text.AlignStart, text.AlignCenter, guihandler.Area{X: x, Y: y + 25, Width: 340, Height: 20}))
	}
	s.Add(component.NewLabel(name, guihandler.Parchment, guihandler.NormalSize, guihandler.NoneSpace,
		text.AlignStart, text.AlignCenter, nameArea))

	btn := component.NewTextButton(value(), guihandler.NormalSize,
		guihandler.Area{X: s.Window.X + s.Window.Width - 210, Y: y + 2, Width: 170, Height: 42}, next)
	s.Add(btn)
	s.rows = append(s.rows, settingRow{btn, value})
}

func (s *SettingsScene) Update() error {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		closeTop()
		return nil
	}
	err := s.Modal.Update()
	//Lo schermo intero può cambiare anche con F11: rileggo sempre i valori
	for _, row := range s.rows {
		row.btn.Content = row.value()
	}
	return err
}

func onOff(v bool) string {
	if v {
		return "Attivo"
	}
	return "Disattivato"
}

func speedIndex() int {
	for i, s := range speeds {
		if s.value == guihandler.Prefs.AnimationSpeed {
			return i
		}
	}
	return 0
}
func speedName() string { return speeds[speedIndex()].name }
func nextSpeed()        { guihandler.Prefs.AnimationSpeed = speeds[(speedIndex()+1)%len(speeds)].value }
