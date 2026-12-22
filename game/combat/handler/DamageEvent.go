package handler

import (
	"github.com/KONshougun/K-game/game/combat"
	"github.com/KONshougun/K-game/game/combat/event"
	"github.com/KONshougun/K-game/model/entity"
	"github.com/KONshougun/K-game/model/values"
)

type DamageDealt struct {
	BtlData *combat.BattleData
	Target  *entity.EntityData
	Dmg     *values.Damage
}

func (DamageDealt) Type() event.EventType { return event.DamageDealt }

type DamageTaken struct {
	BtlData *combat.BattleData
	Actor   *entity.EntityData
	Dmg     *values.Damage
}

func (DamageTaken) Type() event.EventType { return event.DamageTaken }
