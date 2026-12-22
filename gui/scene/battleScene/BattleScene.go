package battlescene

import (
	"fmt"
	"image/color"

	"github.com/KONshougun/K-game/game/combat"
	fight "github.com/KONshougun/K-game/game/combat/Fight"
	"github.com/KONshougun/K-game/gui"
	"github.com/KONshougun/K-game/gui/component"
	"github.com/KONshougun/K-game/gui/component/container"

	guihandler "github.com/KONshougun/K-game/gui/guiHandler"
	"github.com/KONshougun/K-game/model/entity"
	"github.com/KONshougun/K-game/model/entity/enemy"
	"github.com/KONshougun/K-game/model/values"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

type BattleScene struct {
	*container.SceneData

	ActionPanel *ActionPanel
	CombatLog   *component.LogConsole
	BtlData     *combat.BattleData
}

func NewBattleScene(btlData *combat.BattleData) *BattleScene {

	s := &BattleScene{
		SceneData: container.NewScene(guihandler.GetCombatBackground(btlData.Area)),
		CombatLog: component.NewLogConsole(guihandler.LoadImage("asset/background/ui/Action_Background.png"),
			color.White, guihandler.SmallSize, guihandler.NormalSpace,
			text.AlignStart, text.AlignStart, guihandler.Area{
				X:      container.GameWidth * 0.70,
				Y:      container.GameHeight * 0.70,
				Width:  container.GameWidth * 0.30,
				Height: container.GameHeight * 0.30,
			}),
		BtlData: btlData,
	}
	charactersView := NewTeam(btlData.Team, guihandler.Area{
		X:      container.GameWidth * 0.05,
		Y:      container.GameHeight * 0.1,
		Width:  container.GameWidth * 0.4,
		Height: container.GameHeight * 0.5,
	})
	enemiesView := NewTeam(btlData.Opponents, guihandler.Area{
		X:      container.GameWidth * 0.55,
		Y:      container.GameHeight * 0.1,
		Width:  container.GameWidth * 0.4,
		Height: container.GameHeight * 0.5,
	})

	if !s.AddChild(container.Child{C: charactersView},
		container.Child{C: enemiesView}) {
		panic("dajeeeee")
	}
	fight.StartFight(btlData)
	return s
}

func (s *BattleScene) Update() error {
	s.Panel.Update()

	//Controllo se sto spettando un output
	if s.ActionPanel == nil {
		//Se non sto aspettando, cerco il prossimo attacco
		//Controllo se un team ha perso
		if len(s.BtlData.Team) == 0 || len(s.BtlData.Opponents) == 0 {
			gui.Game.RemoveScene(&guihandler.FightData{
				BtlData: *s.BtlData,
				HasWon:  fight.EndFight(s.BtlData),
			})
		}

		actor, abilities, strs := fight.StartTurn(s.BtlData)
		s.chooseAbility(actor, abilities, strs)
	} else {
		s.ActionPanel.Update()
	}
	return s.CombatLog.Update()
}
func (s *BattleScene) Draw(screen *ebiten.Image) {
	s.Panel.Draw(screen)
	if s.ActionPanel != nil {
		s.ActionPanel.Draw(screen)
	}
	s.CombatLog.Draw(screen)
}

func (s *BattleScene) GetSceneData() *container.SceneData {
	return s.SceneData
}

func (s *BattleScene) Layout(outsideWidth, outsideHeight int) (int, int) {
	return container.GameWidth, container.GameHeight
}

func (s *BattleScene) Attack(actor *entity.EntityData, abilityIdx int) {
	if actor.EntityType == entity.Character {
		s.ActionPanel = nil
	}

	//ATTACCO
	targets := fight.StartAttack(s.BtlData, actor, abilityIdx)
	s.showDmg(actor.EntityType, targets)
	fight.Attack(s.BtlData, actor, targets)

	//TODO QTR handler
	if fight.EndTurn(s.BtlData, actor) {
		s.qtrAttack(actor)
	}
}
func (s *BattleScene) qtrAttack(actor *entity.EntityData) {
	s.CombatLog.AddText(actor.Name + " ha attivato il QTR!!")
	a, strs := fight.QTRAttack(s.BtlData, actor)
	s.chooseAbility(actor, a, strs)
}
func (s *BattleScene) chooseAbility(actor *entity.EntityData, abilities []bool, strs []string) {
	switch actor.EntityType {
	case entity.Character:
		//Controllo se c'è almeno un'abilità da poter utilizzare
		var found bool
		for i := range abilities {
			if abilities[i] {
				found = true
			}
		}
		if found {
			//Chiedo l'input all'utente
			s.ActionPanel = NewActionMenu(s, actor, abilities, strs, guihandler.Area{
				X:      0,
				Y:      s.Height * 0.7,
				Width:  s.Width * 0.6,
				Height: s.Height * 0.3,
			})
		} else {
			s.Attack(actor, -1)
		}
	case entity.Enemy:
		s.Attack(actor, enemy.GetAbility(actor, abilities))
	}
}

// Mostra i danni subiti a schermo
func (s *BattleScene) showDmg(eType entity.EntityType, targets map[int][]*values.Damage) {
	targetsTeam := s.BtlData.GetOpponentsOf(eType)
	for i := range targets {
		//O CALCOLO LA SOMMA TOTALE E SCRIVO SOLO QUELLA, OPPURE LI SCRIVO SEPARATAMENTE
		var sum float64 = 0
		for _, dmg := range targets[i] {
			if dmg.Type == values.Miss {
				s.CombatLog.AddText(fmt.Sprintf("%s ha schivato l'attacco", targetsTeam[i].Name))
			} else if dmg.Amount < 0 {
				s.CombatLog.AddText(fmt.Sprintf("%s stava per subire %v danni", targetsTeam[i].Name, int(sum)))
			}
			sum += dmg.Amount
		}
		if sum > 0 {
			//TODO mostrarli graficamente
			//TODO mostrarli prima di applicarli effettivamente
			// come?? cazzo ne so, pensaci te
			s.CombatLog.AddText(fmt.Sprintf("%s ha subito %v danni", targetsTeam[i].Name, int(sum)))
		}
	}
}
