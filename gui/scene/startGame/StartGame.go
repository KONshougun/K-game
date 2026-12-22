package startgame

import (
	"image/color"

	"github.com/KONshougun/K-game/gui"
	"github.com/KONshougun/K-game/gui/component"
	"github.com/KONshougun/K-game/gui/component/container"

	guihandler "github.com/KONshougun/K-game/gui/guiHandler"
	guiadventure "github.com/KONshougun/K-game/gui/scene/guiAdventure"
	pausescene "github.com/KONshougun/K-game/gui/scene/pauseScene"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

type StartGame struct {
	*container.SceneData
	chooseMode bool
	menu       container.Layer
}

func NewStartGameScene() *StartGame {
	s := &StartGame{
		SceneData: container.NewScene(guihandler.LoadImage("asset/background/ui/Menu_Background.png")),
		menu:      container.Layer{Duration: 20, DY: 30},
	}

	initBtn := component.NewButton([4]*ebiten.Image{}, component.NewLabel(
		"Buongiorno questa è una beta,\nse vi volete lamentare per la grafica andate da Paolo Schiantabasti,\nio mi occupo solo del backend",
		color.White, guihandler.VeryLargeSize, 44, text.AlignCenter, text.AlignCenter, s.Area,
	), s.Area, nil)
	initBtn.Silent = true
	initBtn.Shortcuts = []ebiten.Key{ebiten.KeyEnter, ebiten.KeySpace}
	initBtn.OnClick = func() {
		s.RemoveChild(initBtn.GetComponent().Id)
		s.showMenu()
	}
	s.AddChild(container.Child{C: initBtn})
	return s
}

// showMenu crea i pulsanti del menu principale
func (s *StartGame) showMenu() {
	s.chooseMode = true
	for i, entry := range []struct {
		name string
		f    func()
	}{
		{"Adventure", func() { gui.Game.AddScene(guiadventure.StartAdventureScene()) }},
		{"Impostazioni", pausescene.OpenSettings},
		{"Esci", pausescene.OpenQuit},
	} {
		s.AddChild(container.Child{C: component.NewTextButton(entry.name, guihandler.LargeSize,
			guihandler.Area{X: s.Area.Width/2 - 160, Y: 310 + float64(i)*88, Width: 320, Height: 70}, entry.f)})
	}
}

func (s *StartGame) Update() error {
	if s.chooseMode {
		s.menu.Update()
		if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
			pausescene.OpenQuit()
			return nil
		}
	}
	return s.Panel.Update()
}
func (s *StartGame) Draw(screen *ebiten.Image) {
	if !s.chooseMode {
		s.Panel.Draw(screen)
		return
	}
	s.Background.Draw(screen)
	s.menu.Draw(screen, func(screen *ebiten.Image) {
		guihandler.DrawText(screen, "K-game", 72, guihandler.Gold, s.Area.Width/2, 190, text.AlignCenter, text.AlignCenter)
		s.Panel.DrawChildren(screen)
	})
}
func (s *StartGame) GetSceneData() *container.SceneData {
	return s.SceneData
}

func (s *StartGame) Layout(outsideWidth, outsideHeight int) (int, int) {
	return container.GameWidth, container.GameHeight
}
