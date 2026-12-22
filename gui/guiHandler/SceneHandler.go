package guihandler

import (
	"github.com/KONshougun/K-game/game/adventure"
	"github.com/KONshougun/K-game/game/areas"
	"github.com/KONshougun/K-game/game/combat"
	"github.com/KONshougun/K-game/model/entity"
	droptable "github.com/KONshougun/K-game/model/entity/enemy/dropTable"
)

type SceneType byte

const (
	NewAdventure SceneType = iota
	AdventureAction
	Fight
	ChooseCharacter
)

type Data interface {
	//GetData() []any
	Type() SceneType
}

type NewAdventureData struct {
	AdvData *adventure.Adventure
}

//func (s *NewAdventureData) GetData() []any { return []any{s.AdvData} }
func (NewAdventureData) Type() SceneType   { return NewAdventure }

type AdventureActionData struct {
	AreaId areas.AreaId
}

//func (s *AdventureActionData) GetData() []any { return []any{s.AreaId} }
func (AdventureActionData) Type() SceneType   { return AdventureAction }

type FightData struct {
	BtlData combat.BattleData
	HasWon  bool

	Party    []*entity.EntityData //chi ha partecipato, anche se sconfitto
	Defeated []*entity.EntityData //avversari eliminati
	Reward   droptable.Reward
}

//func (s *FightData) GetData() []any { return []any{s.BtlData, s.HasWon} }
func (FightData) Type() SceneType   { return Fight }

type ChooseCharacterData struct {
	BtlData *combat.BattleData
}

//func (s *ChooseCharacterData) GetData() []any { return []any{s.BtlData} }
func (ChooseCharacterData) Type() SceneType   { return ChooseCharacter }
