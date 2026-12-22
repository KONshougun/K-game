package guiadventure

import (
	"fmt"
	"image/color"

	"github.com/KONshougun/K-game/game/adventure"
	"github.com/KONshougun/K-game/gui"
	"github.com/KONshougun/K-game/gui/component"
	"github.com/KONshougun/K-game/gui/component/container"

	guihandler "github.com/KONshougun/K-game/gui/guiHandler"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

type StartAdventure struct {
	*container.SceneData
	page int
	fade container.Layer
}

var lbls = []string{
	"Benvenuto avventuriero\nLe aspetta un'avventura piena di sorprese e incontri inaspettati",
	"La sua avventura inizierà nei panni di un guerriero di nome Knight",
	"Durante la tua avventura affronterai diverse avversità\ndiventa sempre più forte e scopri le leggi che governano questo mondo",
}

func StartAdventureScene() *StartAdventure {
	s := &StartAdventure{
		SceneData: container.NewScene(guihandler.LoadImage("asset/background/ui/Menu_Background.png")),
		fade:      container.Layer{Duration: 24, DY: 14},
	}
	initMsg := component.NewButton([4]*ebiten.Image{}, component.NewLabel(lbls[0], color.White,
		guihandler.VeryLargeSize, 44, text.AlignCenter, text.AlignCenter, s.Area,
	), s.Area, nil)
	initMsg.Silent = true
	initMsg.Shortcuts = []ebiten.Key{ebiten.KeyEnter, ebiten.KeySpace}
	initMsg.OnClick = func() {
		s.page++
		if s.page < len(lbls) {
			initMsg.Content = lbls[s.page]
			s.fade.Restart()
		} else {
			gui.Game.RemoveScene(&guihandler.NewAdventureData{AdvData: adventure.InitAdventure()})
			gui.Game.AddScene(NewAdvenureScene())
		}
	}

	if !s.Panel.AddChild(container.Child{C: initMsg}) {
		panic("il messaggio non rientra nella scena")
	}
	return s
}

func (s *StartAdventure) Update() error {
	s.fade.Update()
	return s.Panel.Update()
}
func (s *StartAdventure) Draw(screen *ebiten.Image) {
	s.Background.Draw(screen)
	s.fade.Draw(screen, s.Panel.DrawChildren)
	guihandler.DrawText(screen, fmt.Sprintf("%d/%d · Clic per continuare", s.page+1, len(lbls)), guihandler.NormalSize, guihandler.Muted,
		container.GameWidth/2, 660, text.AlignCenter, text.AlignCenter)
}

func (s *StartAdventure) GetSceneData() *container.SceneData {
	return s.SceneData
}

func (s *StartAdventure) Layout(outsideWidth, outsideHeight int) (int, int) {
	return container.GameWidth, container.GameHeight
}
