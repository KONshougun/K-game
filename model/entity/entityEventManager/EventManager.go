package entityeventmanager

import (
	"fmt"
	"math/rand"

	"github.com/KONshougun/K-game/game/combat"
	"github.com/KONshougun/K-game/game/combat/effect"
	"github.com/KONshougun/K-game/game/combat/event"
	"github.com/KONshougun/K-game/game/combat/handler"
	"github.com/KONshougun/K-game/game/comm"
	"github.com/KONshougun/K-game/model/entity"
	"github.com/KONshougun/K-game/model/stat"
	"github.com/KONshougun/K-game/model/values"
)

type Attack struct {
	BtlData *combat.BattleData
	Actor   *entity.EntityData
	Target  *entity.EntityData
	Dmg     *values.Damage
}

func (atk Attack) Exec() /*bool*/ {

	dmtDealt := atk.Actor.TriggerEffects(event.DamageDealt, effect.Before, &handler.DamageDealt{
		BtlData: atk.BtlData,
		Target:  atk.Target,
		Dmg:     atk.Dmg,
	})
	dmgTaken := atk.Target.TriggerEffects(event.DamageTaken, effect.Before, &handler.DamageTaken{
		BtlData: atk.BtlData,
		Actor:   atk.Actor,
		Dmg:     atk.Dmg,
	})

	died := atk.Target.Damaged(atk.Dmg)

	atk.Actor.TriggerEffects(event.DamageDealt, effect.After, dmtDealt)
	if !died {
		atk.Target.TriggerEffects(event.DamageTaken, effect.After, dmgTaken)
	} else {
		//per il front-end
		atk.Target.Stats[stat.Hp] = 0

		atk.death()
	}
}

func (atk Attack) death() {
	evt := atk.Target.TriggerEffects(event.Died, effect.Before, &handler.Died{
		BtlData: atk.BtlData,
		Dmg:     atk.Dmg,
		IsAlive: false,
	})
	temp := evt.(*handler.Died)
	if !temp.IsAlive {
		evt = atk.Target.TriggerEffects(event.Died, effect.After, temp)
		if !temp.IsAlive {
			fmt.Println(comm.BrightCyan.Write(atk.Target.Name) + " è stato eliminato")
			atk.BtlData.KillTarget(atk.Target)
			atk.Actor.TriggerEffects(event.Kill, effect.None, &handler.Kill{
				BtlData: atk.BtlData,
				Dmg:     atk.Dmg,
			})
		} else {
			fmt.Println(comm.BrightCyan.Write(atk.Target.Name) + " è rinato")
			atk.Target.TriggerEffects(event.Revived, effect.After, &handler.Revived{
				BtlData: atk.BtlData,
			})
		}
	} else {
		fmt.Println(comm.BrightCyan.Write(atk.Target.Name) + " è sopravvissuto")
		atk.Target.TriggerEffects(event.Resist, effect.After, &handler.Resist{
			BtlData: atk.BtlData,
		})
	}
}

func AddBaseEvent(e *entity.EntityData) {
	e.AddEffect(event.SetEntityData, effect.None, effect.Slow, func(evt event.EventData) event.EventData {
		e.AbilitiesCdReset()
		app := e.CalculateStats()
		copy(e.Stats[:], app[:])

		e.MaxHp = e.Stats[stat.Hp]
		e.Shield = 0
		e.MaxSt = e.Stats[stat.St]
		e.MaxMp = e.Stats[stat.Mp]
		return evt
	})
	e.AddEffect(event.StartTurn, effect.None, effect.Normal, func(evt event.EventData) event.EventData {
		e.RestoreEnergy()
		e.AbilityCdReduction()
		e.BuffCdReduction()
		return evt
	})
	e.AddEffect(event.QtrTrigged, effect.None, effect.Normal, func(evt event.EventData) event.EventData {
		e.RestoreEnergy()
		e.AbilityCdReduction()
		e.BuffCdReduction()
		return evt
	})
	e.AddEffect(event.EndTurn, effect.None, effect.Normal, func(evt event.EventData) event.EventData {
		ev := evt.(*handler.EndTurn)
		ev.QtrActivated = rand.Intn(100) < int(e.Stats[stat.Qtr])
		return ev
	})
	e.AddEffect(event.Died, effect.Before, effect.Normal, func(evt event.EventData) event.EventData {
		ev := evt.(*handler.Died)
		if ev.IsAlive {
			return ev
		}
		ev.IsAlive = float64(rand.Intn(100)) < e.Stats[stat.Res]
		return ev
	})
}
