package fight

import (
	"github.com/KONshougun/K-game/game/combat"
	"github.com/KONshougun/K-game/game/combat/effect"
	"github.com/KONshougun/K-game/game/combat/event"
	"github.com/KONshougun/K-game/game/combat/handler"

	"github.com/KONshougun/K-game/model/area"
	"github.com/KONshougun/K-game/model/entity"
	droptable "github.com/KONshougun/K-game/model/entity/enemy/dropTable"
	entityeventm "github.com/KONshougun/K-game/model/entity/entityEventManager"
	"github.com/KONshougun/K-game/model/stat"
	"github.com/KONshougun/K-game/model/values"
)

func StartFight(btlData *combat.BattleData) {
	for i := range btlData.Team {
		btlData.Team[i].TriggerEffects(event.SetEntityData, effect.None, &handler.SetEntityData{
			FlatStats:    stat.Stats{},
			PercentStats: stat.Stats{},
		})
	}
	for i := range btlData.Opponents {
		btlData.Opponents[i].TriggerEffects(event.SetEntityData, effect.None, &handler.SetEntityData{
			FlatStats:    stat.Stats{},
			PercentStats: stat.Stats{},
		})
	}

	triggerEvent(btlData, event.StartFight, effect.None, &handler.StartFight{
		BtlData: btlData,
	})
}

func StartTurn(btlData *combat.BattleData) (*entity.EntityData, []bool, []string) {
	e := getFasterEntity(btlData)
	evData := &handler.StartTurn{
		BtlData: btlData,
	}

	e.TriggerEffects(event.StartTurn, effect.None, evData)
	a, strs := e.AvailableAbilities()
	return e, a, strs
}
func StartAttack(btlData *combat.BattleData, actor *entity.EntityData, abilityIdx int) map[int][]*values.Damage {
	return actor.CastAbility(abilityIdx, btlData.GetOpponentsOf(actor.EntityType))
}
func Attack(btlData *combat.BattleData, actor *entity.EntityData, targets map[int][]*values.Damage) {
	for i := range targets {
		for _, dmg := range targets[i] {
			entityeventm.Attack{
				BtlData: btlData,
				Actor:   actor,
				Target:  btlData.GetOpponentsOf(actor.EntityType)[i],
				Dmg:     dmg,
			}.Exec()
		}
	}
}
func EndTurn(btlData *combat.BattleData, actor *entity.EntityData) bool {

	evt := actor.TriggerEffects(event.EndTurn, effect.None, &handler.EndTurn{
		BtlData:      btlData,
		QtrActivated: false,
	})
	ev, _ := evt.(*handler.EndTurn)
	if ev.QtrActivated && len(btlData.GetOpponentsOf(actor.EntityType)) > 0 {
		return true
	}
	return false
}
func QTRAttack(btlData *combat.BattleData, actor *entity.EntityData) ([]bool, []string) {
	actor.TriggerEffects(event.QtrTrigged, effect.None, &handler.QtrTrigged{
		BtlData: btlData,
	})
	return actor.AvailableAbilities()
}

func EndFight(btlData *combat.BattleData) (bool, droptable.Reward) {
	if len(btlData.Team) > 0 && len(btlData.Opponents) == 0 {
		triggerEvent(btlData, event.EndFight, effect.None, &handler.EndFight{
			Team: btlData.Team,
			Area: btlData.Area,
		})
		return true, droptable.GetReward(btlData.Opponents)
	} else {
		return false, droptable.Reward{}
	}
}
func triggerEvent(btlData *combat.BattleData, ev event.EventType, trg effect.TriggerTiming, evtData event.EventData) {
	for _, c := range btlData.Team {
		c.TriggerEffects(ev, trg, evtData)
	}
	for _, e := range btlData.Opponents {
		e.TriggerEffects(ev, trg, evtData)
	}
	area.Areas[btlData.Area].TriggerEffects(ev, trg, evtData)
}
func getFasterEntity(btlData *combat.BattleData) *entity.EntityData {
	faster := btlData.Team[0]
	for i := 1; i < len(btlData.Team); i++ {
		if btlData.Team[i].Stats[stat.Spd] > faster.Stats[stat.Spd] {
			faster = btlData.Team[i]
		}
	}
	for _, e := range btlData.Opponents {
		if e.Stats[stat.Spd] > faster.Stats[stat.Spd] {
			faster = e
		}
	}
	return faster
}