package handler

import (
	"github.com/KONshougun/K-game/game/combat"
	"github.com/KONshougun/K-game/game/combat/event"
	"github.com/KONshougun/K-game/model/entity"
)

type BuffApplied struct {
	BtlData *combat.BattleData
	Actor   *entity.EntityData
	IsBuff  bool
}

func (BuffApplied) Type() event.EventType { return event.BuffApplied }

type BuffExpired struct {
	BtlData *combat.BattleData
	Actor   *entity.EntityData
	IsBuff  bool
}

func (BuffExpired) Type() event.EventType { return event.BuffExpired }
