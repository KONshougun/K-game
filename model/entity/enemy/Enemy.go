package enemy

import (
	"math/rand"
	"slices"

	"github.com/KONshougun/K-game/model"
	"github.com/KONshougun/K-game/model/entity"
	entityeventmanager "github.com/KONshougun/K-game/model/entity/entityEventManager"
	"github.com/KONshougun/K-game/model/equipment/armor"
	"github.com/KONshougun/K-game/model/stat"
	"github.com/KONshougun/K-game/model/values"
)

var EnemyForcedTargets []int

type Enemy interface {
	GetEnemy() *EnemyData
}
type Opponents []Enemy

func (t Opponents) GetEntities() []*entity.EntityData {
	team := make([]*entity.EntityData, len(t))
	for i, e := range t {
		team[i] = e.GetEnemy().GetEntity()
	}
	return team
}

func (t Opponents) GetAliveEntities() []*entity.EntityData {
	team := make([]*entity.EntityData, 0, len(t))
	for _, e := range t {
		if e.GetEnemy().GetEntity().Stats[stat.Hp] > 0 {
			team = append(team, e.GetEnemy().GetEntity())
		}
	}
	return team
}

type EnemyController struct{}
type EnemyData struct {
	*entity.EntityData
	dropItems []model.Item
}

func NewEnemy(name EnemyName, dropItems []model.Item) *EnemyData {
	e := &EnemyData{
		EntityData: entity.NewEntity(name.String(), byte(name), EnemyController{}),
		dropItems:  dropItems,
	}
	e.EntityType = entity.Enemy
	e.Classes = append(e.Classes, entity.EnemyClass)
	e.Abilities = make([]entity.Ability, 1)
	e.SetBaseStats(EnemiesBaseStats[EnemyName(e.EntityName)])
	entityeventmanager.AddBaseEvent(e.GetEntity())

	return e
}

func (e *EnemyData) GetEntity() *entity.EntityData {
	return e.EntityData
}

func (EnemyController) Attack(e *entity.EntityData, opponents []*entity.EntityData) (map[int][]*values.Damage, int) {
	for i, v := range slices.Backward(e.Abilities) {
		if b, _ := v.IsUsable(e); b {
			e.Abilities[i].CastAbility(&e.Stats)
			return e.Abilities[i].Execute(opponents), i
		}
	}
	return map[int][]*values.Damage{}, -1
}
func (EnemyController) GetTarget(opponents []*entity.EntityData, targetCount uint8, differentTargets, randomTargets bool) []int {
	targets := make([]int, 0, targetCount)

	for len(targets) != int(targetCount) {
	newNum:
		var target int = rand.Intn(len(opponents))
		if len(EnemyForcedTargets) != 0 {
			target = EnemyForcedTargets[rand.Intn(len(EnemyForcedTargets))]
		}
		if differentTargets {
			for _, v := range targets {
				if v == target {
					goto newNum
				}
			}
			targets = append(targets, target)
			//Se i target devono esser differenti ma non ce ne sono abbastanza
			if len(targets) == len(opponents) {
				return targets
			}
		} else {
			targets = append(targets, target)
		}
	}
	return targets
}
func (e *EnemyData) SetAbilities(ad entity.AbilityData) {
	e.Abilities[0] = entity.NewAbility(ad, func(opponents []*entity.EntityData) map[int][]*values.Damage {
		targets := e.GetTarget(opponents, ad.TargetCount, ad.DifferentTargets, false)

		attacks := make(map[int][]*values.Damage, len(targets))
		for _, t := range targets {
			if !e.HasHit(opponents[t].Stats, float64(ad.Acc)) {
				attacks[t] = append(attacks[t], values.NewDamage(0, values.Miss, values.Normal, values.Ability))
				continue
			}

			dmg := e.Stats[stat.Atk] * ad.AtkMultiplier
			spDmg := e.Stats[stat.SpAtk] * ad.SpAtkMultiplier
			dmgType := e.HasCritted(ad.DmgType)

			attacks[t] = append(attacks[t], values.NewDamage(e.CalculateDmg(dmg, spDmg,
				opponents[t].Stats, dmgType), dmgType, ad.DmgTarget, values.Ability))
		}
		return attacks
	})
}

func (e *EnemyData) SetLevel(lvl uint8) {
	e.Level = lvl
	e.SetStatsOf(lvl, EnemiesBaseStats[EnemyName(e.EntityName)])
}
func (e *EnemyData) SetArmor(sets []armor.ArmorSet) {
	if e.Level > 10 {
		for i := range int(armor.TypeCount) {

			armorRate := rand.Intn(100)
			if armorRate < 25+int(e.Level)/2 {
				a := armor.NewArmorPiece(armor.ArmorPieceType(i), sets[rand.Intn(len(sets))])
				e.Armor.AddPiece(&a)
			}
		}
	}
}

// TODO in futuro da spostare in un CPU_Manager
func GetAbility(e *entity.EntityData, abilities []bool) int {
	for i, usable := range abilities {
		if usable {
			return i
		}
	}
	return -1
}
