package handler

import (
	"github.com/KONshougun/K-game/game/combat"
	"github.com/KONshougun/K-game/game/combat/event"
	"github.com/KONshougun/K-game/model/entity"
	"github.com/KONshougun/K-game/model/values"
)

type HealDealt struct {
	BtlData       *combat.BattleData
	Target        *entity.EntityData
	VitalRecovery *values.VitalRecovery
}

func (HealDealt) Type() event.EventType { return event.HealDealt }

type HealTaken struct {
	BtlData       *combat.BattleData
	Actor         *entity.EntityData
	VitalRecovery *values.VitalRecovery
}

func (HealTaken) Type() event.EventType { return event.HealTaken }
