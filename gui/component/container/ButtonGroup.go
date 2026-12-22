package container

import (
	"fmt"

	"github.com/KONshougun/K-game/gui/component"
	guihandler "github.com/KONshougun/K-game/gui/guiHandler"

	"github.com/hajimehoshi/ebiten/v2"
)

// ButtonGroup è un insieme di pulsanti selezionabili, fino a MaxSelected insieme
type ButtonGroup struct {
	*ContainerData
	btns        []*component.Button
	order       []*component.Button //selezionati, dal meno al più recente
	MaxSelected int

	OnChange func()
}

func NewButtonGroup(area guihandler.Area, maxSelected int, btns ...*component.Button) *ButtonGroup {
	bGroup := &ButtonGroup{
		ContainerData: NewContainerData(area, nil),
		MaxSelected:   maxSelected,
	}
	for _, btn := range btns {
		bGroup.AddChild(Child{
			C: btn,
		})
	}

	return bGroup
}
func (btnGroup *ButtonGroup) AddChild(children ...Child) bool {
	success := true
	for _, child := range children {
		btn, ok := child.C.(*component.Button)

		if ok && btnGroup.Area.Contains(btn.GetComponent().Area) {
			if len(btnGroup.btns) > 0 {
				btn.GetComponent().Id = btnGroup.btns[len(btnGroup.btns)-1].GetComponent().Id + 1
			} else {
				btn.GetComponent().Id = 0
			}
			btnGroup.btns = append(btnGroup.btns, btn)
			btn.OnClick = func() {
				btnGroup.Toggle(btn)
			}
		} else {
			fmt.Println("Il pulsante non rientra nell'area del gruppo")
			success = false
		}
	}
	return success
}

// Toggle seleziona o deseleziona un pulsante. Raggiunto il limite, il più vecchio lascia il posto.
func (btnGroup *ButtonGroup) Toggle(btn *component.Button) {
	if btn.Selected {
		btnGroup.deselect(btn)
	} else {
		if btnGroup.MaxSelected > 0 && len(btnGroup.order) >= btnGroup.MaxSelected {
			btnGroup.deselect(btnGroup.order[0])
		}
		btn.Selected = true
		btnGroup.order = append(btnGroup.order, btn)
	}
	if btnGroup.OnChange != nil {
		btnGroup.OnChange()
	}
}
func (btnGroup *ButtonGroup) deselect(btn *component.Button) {
	btn.Selected = false
	for i := range btnGroup.order {
		if btnGroup.order[i] == btn {
			btnGroup.order = append(btnGroup.order[:i], btnGroup.order[i+1:]...)
			return
		}
	}
}

func (btnGroup *ButtonGroup) RemoveChild(ids ...uint8) bool {
	success := true
	for _, id := range ids {
		app := false
		for i := range btnGroup.btns {
			if btnGroup.btns[i].GetComponent().Id == id {
				btnGroup.deselect(btnGroup.btns[i])
				btnGroup.btns = append(btnGroup.btns[:i], btnGroup.btns[i+1:]...)
				app = true
				break
			}
		}
		if !app {
			success = false
		}
	}
	return success
}

// GetSelected restituisce gli indici dei pulsanti selezionati, in ordine di selezione
func (btnGroup *ButtonGroup) GetSelected() []int {
	s := make([]int, 0, len(btnGroup.order))
	for _, selected := range btnGroup.order {
		for i := range btnGroup.btns {
			if btnGroup.btns[i] == selected {
				s = append(s, i)
			}
		}
	}

	return s
}

func (g *ButtonGroup) Update() error {
	for _, c := range g.btns {
		if err := c.Update(); err != nil {
			return err
		}
	}
	return nil
}
func (g *ButtonGroup) Draw(screen *ebiten.Image) {
	for _, c := range g.btns {
		c.Draw(screen)
	}
}

func (g *ButtonGroup) GetComponent() *component.ComponentData {
	return g.ComponentData
}

func (g *ButtonGroup) GetChildren() []component.Component {
	children := make([]component.Component, len(g.btns))

	for i, btn := range g.btns {
		children[i] = btn
	}

	return children
}
