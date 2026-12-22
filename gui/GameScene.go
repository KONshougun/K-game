package gui

import (
	"fmt"
	"os"
	"slices"

	"github.com/KONshougun/K-game/gui/component"
	"github.com/KONshougun/K-game/gui/component/container"
	guihandler "github.com/KONshougun/K-game/gui/guiHandler"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

type GameStruct struct {
	scenes []container.Scene //la prima è quella attiva
	data   guihandler.Data

	transition transition
	quit       bool
}

var Game GameStruct

func NewGame(scene container.Scene) {
	Game.scenes = append(Game.scenes, scene)
	Game.transition.t = 1

	ebiten.SetWindowSize(1280, 720)
	ebiten.SetWindowTitle("Gioco")
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)

	ebiten.SetFullscreen(true)
	if err := ebiten.RunGame(&Game); err != nil {
		fmt.Fprintln(os.Stderr, "Errore durante l'esecuzione:", err)
		os.Exit(1)
	}
}

func (g *GameStruct) Update() error {
	if g.quit {
		return ebiten.Termination
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyF11) {
		ebiten.SetFullscreen(!ebiten.IsFullscreen())
	}
	if err := g.scenes[0].Update(); err != nil {
		return err
	}
	g.transition.update()
	component.UpdateOverlay()
	guihandler.ApplyCursor()
	return nil
}

func (g *GameStruct) Draw(screen *ebiten.Image) {
	g.transition.capture()
	drawScenes(screen, visibleScenes(g.scenes))
	g.transition.draw(screen)
	component.DrawOverlay(screen)

	if guihandler.Prefs.ShowFps {
		guihandler.DrawText(screen, fmt.Sprintf("%.0f FPS", ebiten.ActualFPS()), guihandler.SmallSize, guihandler.Success,
			container.GameWidth/2, 6, text.AlignCenter, text.AlignStart)
	}
}

// Le scene visibili sono quella attiva e, se è in sovrimpressione, quelle sotto fino alla prima a schermo intero
func visibleScenes(scenes []container.Scene) []container.Scene {
	for i, s := range scenes {
		if _, ok := s.(container.Overlay); !ok {
			return scenes[:i+1]
		}
	}
	return scenes
}

func drawScenes(screen *ebiten.Image, scenes []container.Scene) {
	for _, s := range slices.Backward(scenes) {
		s.Draw(screen)
	}
}

func (g *GameStruct) GetSceneData() *container.SceneData {
	return g.scenes[0].GetSceneData()
}

func (g *GameStruct) AddScene(scene container.Scene) {
	if scene != nil {
		g.transition.start(g.scenes)
		g.scenes = append([]container.Scene{scene}, g.scenes...)
	}
}

func (g *GameStruct) RemoveScene(sceneData guihandler.Data) {
	g.data = sceneData
	//L'ultima scena resta sempre, altrimenti non ci sarebbe nulla da mostrare
	if len(g.scenes) > 1 {
		g.transition.start(g.scenes)
		g.scenes = slices.Clone(g.scenes[1:])
	}
}

// ReturnToRoot chiude tutte le scene tranne la prima aperta (il menu principale)
func (g *GameStruct) ReturnToRoot() {
	g.data = nil
	if len(g.scenes) > 1 {
		g.transition.start(g.scenes)
		g.scenes = slices.Clone(g.scenes[len(g.scenes)-1:])
	}
}

// Quit chiude il gioco al prossimo tick
func (g *GameStruct) Quit() {
	g.quit = true
}
func (g *GameStruct) GetData() guihandler.Data {
	app := g.data
	g.data = nil
	return app
}
func (g *GameStruct) SetData(data guihandler.Data) {
	g.data = data
}
func (g *GameStruct) Layout(outsideWidth, outsideHeight int) (int, int) {
	return container.GameWidth, container.GameHeight
}
