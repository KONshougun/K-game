package battlescene

import (
	"fmt"
	"image/color"
	"slices"

	"github.com/KONshougun/K-game/game/adventure"
	"github.com/KONshougun/K-game/game/combat"
	fight "github.com/KONshougun/K-game/game/combat/Fight"
	"github.com/KONshougun/K-game/gui"
	backendbridge "github.com/KONshougun/K-game/gui/backendBridge"
	"github.com/KONshougun/K-game/gui/component"
	"github.com/KONshougun/K-game/gui/component/container"
	guihandler "github.com/KONshougun/K-game/gui/guiHandler"
	pausescene "github.com/KONshougun/K-game/gui/scene/pauseScene"
	"github.com/KONshougun/K-game/model/entity"
	"github.com/KONshougun/K-game/model/entity/enemy"
	"github.com/KONshougun/K-game/model/stat"
	"github.com/KONshougun/K-game/model/values"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// Pause in tick a velocità normale
const (
	introDelay = 60
	thinkDelay = 34 //prima dell'azione di un nemico
	turnDelay  = 26 //tra un turno e il successivo
	endDelay   = 90
)

type BattleScene struct {
	*container.SceneData

	ActionPanel *ActionPanel
	CombatLog   *component.LogConsole
	BtlData     *combat.BattleData

	characters, enemies *Team

	//Il backend toglie dalle liste chi viene sconfitto: tengo l'elenco iniziale per il risultato
	party, foes []*entity.EntityData

	sequence guihandler.Sequencer
	floating component.FloatingTexts

	actionBg   *component.Background
	status     string //scritta al posto del pannello quando non tocca al giocatore
	banner     string
	bannerTime float64
}

func NewBattleScene(btlData *combat.BattleData) *BattleScene {
	actionImg := guihandler.LoadImage("asset/background/ui/Action_Background.png")

	s := &BattleScene{
		SceneData: container.NewScene(guihandler.GetCombatBackground(btlData.Area)),
		CombatLog: component.NewLogConsole(actionImg,
			guihandler.Parchment, guihandler.SmallSize, guihandler.NormalSpace,
			text.AlignStart, text.AlignStart, guihandler.Area{
				X:      container.GameWidth * 0.70,
				Y:      container.GameHeight * 0.70,
				Width:  container.GameWidth * 0.30,
				Height: container.GameHeight * 0.30,
			}),
		BtlData: btlData,
		party:   slices.Clone(btlData.Team),
		foes:    slices.Clone(btlData.Opponents),
		actionBg: component.NewBackground(actionImg, guihandler.Area{
			X:      0,
			Y:      container.GameHeight * 0.70,
			Width:  container.GameWidth * 0.70,
			Height: container.GameHeight * 0.30,
		}),
	}
	fight.StartFight(btlData)

	s.characters = NewTeam(btlData.Team, guihandler.Area{
		X:      container.GameWidth * 0.04,
		Y:      container.GameHeight * 0.12,
		Width:  container.GameWidth * 0.42,
		Height: container.GameHeight * 0.55,
	})
	s.enemies = NewTeam(btlData.Opponents, guihandler.Area{
		X:      container.GameWidth * 0.54,
		Y:      container.GameHeight * 0.12,
		Width:  container.GameWidth * 0.42,
		Height: container.GameHeight * 0.55,
	})

	if !s.AddChild(container.Child{C: s.characters}, container.Child{C: s.enemies},
		container.Child{C: pausescene.NewMenuButton(guihandler.Area{X: container.GameWidth - 106, Y: 14, Width: 92, Height: 36},
			func() *adventure.Adventure { return nil })}) {
		panic("le squadre non rientrano nella scena")
	}

	s.showBanner(guihandler.GetAreaInfo(btlData.Area).Name)
	s.CombatLog.AddText("Il combattimento ha inizio!")
	s.sequence.Add(introDelay, s.nextTurn)
	return s
}

func (s *BattleScene) Update() error {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		//Esc annulla prima la scelta del bersaglio, poi apre la pausa
		if s.ActionPanel == nil || !s.ActionPanel.Back() {
			pausescene.Open(nil)
			return nil
		}
	}

	speed := guihandler.Prefs.AnimationSpeed
	if err := s.Panel.Update(); err != nil {
		return err
	}
	s.floating.Update(speed)
	s.bannerTime = max(0, s.bannerTime-speed)

	if s.ActionPanel != nil {
		if err := s.ActionPanel.Update(); err != nil {
			return err
		}
	}
	s.sequence.Update(speed)
	return s.CombatLog.Update()
}
func (s *BattleScene) Draw(screen *ebiten.Image) {
	s.Panel.Draw(screen)
	s.floating.Draw(screen)

	s.actionBg.Draw(screen)
	guihandler.StrokeArea(screen, s.actionBg.Area, 2, guihandler.GoldDark)
	if s.ActionPanel != nil {
		s.ActionPanel.Draw(screen)
	} else {
		guihandler.DrawText(screen, s.status, guihandler.MediumSize, guihandler.Muted, s.actionBg.CenterX(), s.actionBg.CenterY(),
			text.AlignCenter, text.AlignCenter)
	}
	s.CombatLog.Draw(screen)

	if s.bannerTime > 0 {
		alpha := min(1, s.bannerTime/20)
		guihandler.FillArea(screen, guihandler.Area{Y: 218, Width: container.GameWidth, Height: 84}, color.NRGBA{12, 8, 5, uint8(185 * alpha)})
		guihandler.DrawText(screen, s.banner, guihandler.VeryLargeSize, guihandler.WithAlpha(guihandler.Gold, alpha),
			container.GameWidth/2, 260, text.AlignCenter, text.AlignCenter)
	}
}

func (s *BattleScene) showBanner(str string) {
	s.banner = str
	s.bannerTime = introDelay
}

func (s *BattleScene) GetSceneData() *container.SceneData {
	return s.SceneData
}

func (s *BattleScene) Layout(outsideWidth, outsideHeight int) (int, int) {
	return container.GameWidth, container.GameHeight
}

// find restituisce la vista di un'entità, nil se è già uscita di scena
func (s *BattleScene) find(e *entity.EntityData) *EntityView {
	if e.EntityType == entity.Character {
		return s.characters.Find(e)
	}
	return s.enemies.Find(e)
}

// setTargetable evidenzia gli avversari selezionabili; con nil toglie ogni evidenziazione
func (s *BattleScene) setTargetable(opponents []*entity.EntityData, allowed []int) {
	for _, team := range [2]*Team{s.characters, s.enemies} {
		for _, m := range team.Members {
			i := slices.Index(opponents, m.Data)
			m.Targetable = i >= 0 && slices.Contains(allowed, i)
			m.Aimed = false
		}
	}
}

// TURNI

func (s *BattleScene) nextTurn() {
	//Controllo se un team ha perso
	if len(s.BtlData.Team) == 0 || len(s.BtlData.Opponents) == 0 {
		s.endFight()
		return
	}

	actor, abilities, strs := fight.StartTurn(s.BtlData)
	for _, team := range [2]*Team{s.characters, s.enemies} {
		for _, m := range team.Members {
			m.Active = m.Data == actor
		}
	}
	s.chooseAbility(actor, abilities, strs)
}

func (s *BattleScene) endFight() {
	defeated := make([]*entity.EntityData, 0, len(s.foes))
	for _, e := range s.foes {
		if !slices.Contains(s.BtlData.Opponents, e) {
			defeated = append(defeated, e)
		}
	}
	hasWon, reward := backendbridge.EndFight(s.BtlData, defeated)

	s.status = ""
	if hasWon {
		s.showBanner("Vittoria!")
	} else {
		s.showBanner("Sconfitta")
	}
	s.sequence.Add(endDelay, func() {
		gui.Game.RemoveScene(&guihandler.FightData{
			BtlData:  *s.BtlData,
			HasWon:   hasWon,
			Party:    s.party,
			Defeated: defeated,
			Reward:   reward,
		})
	})
}

func (s *BattleScene) chooseAbility(actor *entity.EntityData, abilities []bool, strs []string) {
	s.status = "Turno di " + actor.Name
	switch actor.EntityType {
	case entity.Character:
		//Controllo se c'è almeno un'abilità da poter utilizzare
		if slices.Contains(abilities, true) {
			//Chiedo l'input all'utente
			s.ActionPanel = NewActionMenu(s, actor, abilities, strs, s.actionBg.Area)
		} else {
			s.sequence.Add(thinkDelay, func() { s.Attack(actor, noAbility, nil) })
		}
	case entity.Enemy:
		s.sequence.Add(thinkDelay, func() { s.Attack(actor, enemy.GetAbility(actor, abilities), nil) })
	}
}

// Attack esegue l'azione scelta: prima l'animazione, poi i danni, infine la chiusura del turno.
// targets sono gli indici scelti dal giocatore; nil lascia la scelta al backend.
func (s *BattleScene) Attack(actor *entity.EntityData, abilityIdx int, targets []int) {
	s.ActionPanel = nil
	s.setTargetable(nil, nil)

	damages := backendbridge.StartAttack(s.BtlData, actor, abilityIdx, targets)
	view := s.find(actor)
	switch {
	case abilityIdx == noAbility:
		s.CombatLog.AddText(actor.Name + " non può agire e recupera energie")
		s.floatOver(view, "Recupero", guihandler.Info)
		s.sequence.Add(turnDelay, func() { s.endTurn(actor) })
		return
	case len(damages) == 0:
		//Nessun colpo: potenziamento su sé stessi
		s.CombatLog.AddText(fmt.Sprintf("%s usa %s", actor.Name, actor.Abilities[abilityIdx].Name))
		s.floatOver(view, actor.Abilities[abilityIdx].Name, guihandler.Success)
		s.sequence.Add(turnDelay*1.5, func() { s.endTurn(actor) })
		return
	}

	s.CombatLog.AddText(fmt.Sprintf("%s usa %s", actor.Name, actor.Abilities[abilityIdx].Name))
	if view != nil {
		view.PlayAttack()
	}
	s.sequence.Add(attackHit, func() {
		killed := false
		for _, hit := range backendbridge.ApplyAttack(s.BtlData, actor, damages) {
			s.showHit(hit)
			killed = killed || hit.Killed
		}
		delay := attackDuration - attackHit + turnDelay
		if killed {
			delay += deathDuration / 2
		}
		s.sequence.Add(delay, func() { s.endTurn(actor) })
	})
}

func (s *BattleScene) endTurn(actor *entity.EntityData) {
	if fight.EndTurn(s.BtlData, actor) {
		s.CombatLog.AddText(actor.Name + " ha attivato il QTR!!")
		s.floatOver(s.find(actor), "QTR!", guihandler.Gold)
		abilities, strs := fight.QTRAttack(s.BtlData, actor)
		s.chooseAbility(actor, abilities, strs)
		return
	}
	s.nextTurn()
}

// DANNI

func (s *BattleScene) floatOver(view *EntityView, str string, c color.NRGBA) {
	if view != nil {
		x, y := view.Center()
		s.floating.Add(str, c, guihandler.LargeSize, x, y)
	}
}

// showHit mostra a schermo e nel registro l'esito dei colpi su un bersaglio
func (s *BattleScene) showHit(hit backendbridge.Hit) {
	view := s.find(hit.Target)
	name := hit.Target.Name
	sum, missed := 0.0, true
	for _, dmg := range hit.Damage {
		if dmg.Type == values.Miss {
			s.CombatLog.AddText(name + " ha schivato l'attacco")
			s.floatOver(view, "Schivato", guihandler.Info)
			continue
		}
		missed = false
		sum += dmg.Amount
		label, c := damageStyle(dmg.Type)
		s.floatOver(view, guihandler.FormatNumber(dmg.Amount)+label, c)
	}

	if !missed {
		if sum > 0 {
			s.CombatLog.AddText(fmt.Sprintf("%s ha subito %s danni", name, guihandler.FormatNumber(sum)))
		} else {
			s.CombatLog.AddText(name + " non ha subito danni")
		}
	}
	switch {
	case hit.Killed:
		s.CombatLog.AddText(name + " è stato eliminato")
	case !missed && hit.Target.Stats[stat.Hp] <= 0:
		s.CombatLog.AddText(name + " resiste con le ultime forze")
	}

	if view != nil {
		if hit.Killed {
			view.PlayDeath()
		} else {
			view.PlayHurt(missed)
		}
	}
}

func damageStyle(t values.DamageType) (string, color.NRGBA) {
	switch t {
	case values.Crit:
		return " critico", color.NRGBA{255, 205, 80, 255}
	case values.SuperCrit:
		return " super critico!", color.NRGBA{255, 150, 50, 255}
	case values.UltraCrit:
		return " ULTRA CRITICO!!", color.NRGBA{255, 80, 60, 255}
	case values.Pure:
		return " puro", color.NRGBA{215, 140, 255, 255}
	}
	return "", color.NRGBA{255, 245, 230, 255}
}
