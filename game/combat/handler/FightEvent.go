package handler

import (
	"github.com/KONshougun/K-game/game/areas"
	"github.com/KONshougun/K-game/game/combat"
	"github.com/KONshougun/K-game/game/combat/event"
	"github.com/KONshougun/K-game/model/entity"
)

// FIGHT
type StartFight struct {
	BtlData *combat.BattleData
}

func (StartFight) Type() event.EventType { return event.StartFight }

type EndFight struct {
	Team []*entity.EntityData
	Area areas.AreaId
}

func (EndFight) Type() event.EventType { return event.EndFight }

// TURNS
type StartTurn struct {
	BtlData *combat.BattleData
}

func (StartTurn) Type() event.EventType { return event.StartTurn }

type EndTurn struct {
	BtlData      *combat.BattleData
	QtrActivated bool
}

func (EndTurn) Type() event.EventType { return event.EndTurn }
