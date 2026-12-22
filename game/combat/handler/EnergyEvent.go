package handler

import (
	"github.com/KONshougun/K-game/game/combat"
	"github.com/KONshougun/K-game/game/combat/event"
	"github.com/KONshougun/K-game/model/values"
)

type EnergyRecovered struct {
	BtlData *combat.BattleData
	Energy  *values.Energy
}

func (EnergyRecovered) Type() event.EventType { return event.EnergyRecovered }

type EnergySpent struct {
	BtlData *combat.BattleData
	Energy  *values.Energy
}

func (EnergySpent) Type() event.EventType { return event.EnergySpent }
