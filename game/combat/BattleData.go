package combat

import (
	"github.com/KONshougun/K-game/game/areas"
	"github.com/KONshougun/K-game/model/entity"
)

type BattleData struct {
	Team           []*entity.EntityData
	Opponents      []*entity.EntityData
	DeathOpponents []*entity.EntityData
	Area           areas.AreaId
	Turn           int
}

func (btlData *BattleData) GetTeamOf(eT entity.EntityType) []*entity.EntityData {
	switch eT {
	case entity.Character:
		return btlData.Team
	case entity.Enemy:
		return btlData.Opponents
	default:
		panic("seeee")
	}
}
func (btlData *BattleData) getTeamOf(eT entity.EntityType) *[]*entity.EntityData {
	switch eT {
	case entity.Character:
		return &btlData.Team
	case entity.Enemy:
		return &btlData.Opponents
	default:
		panic("seeee")
	}
}
func (btlData *BattleData) GetOpponentsOf(eT entity.EntityType) []*entity.EntityData {
	switch eT {
	case entity.Character:
		return btlData.Opponents
	case entity.Enemy:
		return btlData.Team
	default:
		panic("seeee")
	}
}

func (btlData *BattleData) KillTarget(target *entity.EntityData) {
	team := btlData.getTeamOf(target.EntityType)
	for i, e := range *team {
		if e == target {
			*team = append((*team)[:i], (*team)[i+1:]...)
			return
		}
	}
	panic("dajjeeeeeeee")
}
