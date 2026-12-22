package battlescene

import (
	"fmt"

	"github.com/KONshougun/K-game/gui/component"
	"github.com/KONshougun/K-game/gui/component/container"

	guihandler "github.com/KONshougun/K-game/gui/guiHandler"
	"github.com/KONshougun/K-game/model/entity"
	"github.com/hajimehoshi/ebiten/v2"
)

const maxMembers = 4

type Team struct {
	*container.ContainerData
	Members []*EntityView
}

func NewTeam(team []*entity.EntityData, area guihandler.Area) *Team {
	if area.Height < area.Width/2 {
		panic("area non corretta")
	}
	t := &Team{
		ContainerData: container.NewContainerData(area, nil),
		Members:       make([]*EntityView, 0, maxMembers),
	}
	t.AddMember(team...)

	return t
}
func (t *Team) AddMember(members ...*entity.EntityData) bool {
	for i := range members {
		if len(t.Members) == maxMembers {
			return false
		}
		area := guihandler.Area{
			X:      t.Area.X,
			Y:      t.Area.Y + t.Area.Height*0.25,
			Width:  t.Area.Width * 0.25,
			Height: t.Area.Height * 0.75,
		}
		//I personaggi si dispongono a partire dal centro dello schermo verso sinistra
		offSet := t.Area.Width * 0.25
		if members[i].EntityType == entity.Character {
			area.X += t.Area.Width * 0.75
			offSet = -offSet
		}
		//Cerco lo spazio dove inserirlo
		for j := range maxMembers {
			slot := area.Move(offSet*float64(j), 0)
			if t.isFree(slot) {
				if !t.AddChild(container.Child{C: NewEntityView(members[i], slot)}) {
					fmt.Println("Impossibile mostrare", members[i].Name)
				}
				break
			}
		}
	}
	return true
}

func (t *Team) isFree(slot guihandler.Area) bool {
	for _, m := range t.Members {
		if m.Panel.GetComponent().X == slot.X {
			return false
		}
	}
	return true
}

func (t *Team) AddChild(children ...container.Child) bool {
	success := true
	for i := range children {
		e, ok := children[i].C.(*EntityView)
		if ok && len(t.Members) < maxMembers && t.GetComponent().Area.Inset(-0.01).Contains(children[i].C.GetComponent().Area) {

			//Setto l'id
			var app uint8 = 0
			if len(t.Members) > 0 {
				app = t.Members[len(t.Members)-1].GetComponent().Id + 1
			}
			e.GetComponent().Id = app

			t.Members = append(t.Members, e)
		} else {
			success = false
		}
	}
	return success
}

func (t *Team) RemoveChild(ids ...uint8) bool {
	success := true
	for _, id := range ids {
		app := false
		for i := range t.Members {
			if t.Members[i].GetComponent().Id == id {
				t.Members = append(t.Members[:i], t.Members[i+1:]...)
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

// Find restituisce la vista di un'entità, nil se non è più a schermo
func (t *Team) Find(e *entity.EntityData) *EntityView {
	for _, m := range t.Members {
		if m.Data == e {
			return m
		}
	}
	return nil
}

func (t *Team) Update() error {
	for i := len(t.Members) - 1; i >= 0; i-- {
		if err := t.Members[i].Update(); err != nil {
			return err
		}
		//Chi ha finito l'animazione di morte lascia il campo
		if t.Members[i].IsGone() {
			t.RemoveChild(t.Members[i].GetComponent().Id)
		}
	}
	return nil
}
func (t *Team) Draw(screen *ebiten.Image) {
	for _, a := range t.Members {
		a.Draw(screen)
	}
}
func (t *Team) GetComponent() *component.ComponentData {
	return t.ComponentData
}
func (t *Team) GetChildren() []*entity.EntityData {
	team := make([]*entity.EntityData, len(t.Members))
	for i, e := range t.Members {
		team[i] = e.Data
	}
	return team
}
