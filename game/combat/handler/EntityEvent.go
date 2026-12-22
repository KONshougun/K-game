package handler

import (
	"github.com/KONshougun/K-game/game/combat"
	"github.com/KONshougun/K-game/game/combat/event"
	"github.com/KONshougun/K-game/model/stat"
	"github.com/KONshougun/K-game/model/values"
)

type SetEntityData struct {
	FlatStats    stat.Stats
	PercentStats stat.Stats
}

func (SetEntityData) Type() event.EventType { return event.SetEntityData }

type QtrTrigged struct {
	BtlData *combat.BattleData
}

func (QtrTrigged) Type() event.EventType { return event.QtrTrigged }

type Revived struct {
	BtlData *combat.BattleData
}

func (Revived) Type() event.EventType { return event.Revived }

type Resist struct {
	BtlData *combat.BattleData
}

func (Resist) Type() event.EventType { return event.Resist }

type Died struct {
	BtlData *combat.BattleData
	Dmg     *values.Damage
	IsAlive bool
}

func (Died) Type() event.EventType { return event.Died }

type Kill struct {
	BtlData *combat.BattleData
	Dmg     *values.Damage
}

func (Kill) Type() event.EventType { return event.Kill }
