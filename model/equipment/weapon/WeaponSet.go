package weapon

import (
	effect "github.com/KONshougun/K-game/game/combat/effect"
	"github.com/KONshougun/K-game/game/combat/event"
	"github.com/KONshougun/K-game/model/stat"
)

type WeaponSet byte

const (
	Std WeaponSet = iota
	Scaglie
	Ossa

	LunaInsanguinata

	SetCount
)

func (w WeaponSet) String() string {
	return [...]string{
		"Std",
		"Scaglie",
		"Ossa",
		"Luna insanguinata",
	}[w]
}

type WeaponData struct {
	rarity    uint8
	mainStats []stat.Stat
	subStats  []stat.Stat
	Effect    []effect.Effect
	effectStr []string
}

var weaponStats = [SetCount]WeaponData{
	Std: {
		mainStats: []stat.Stat{
			{
				Name:  stat.Atk,
				Kind:  stat.Percent,
				Value: 5,
			},
		},
		subStats: []stat.Stat{
			{
				Name:  stat.Acc,
				Kind:  stat.Flat,
				Value: 30,
			},
			{
				Name:  stat.Spd,
				Kind:  stat.Flat,
				Value: 20,
			},
		},
	},
	Ossa: {
		mainStats: []stat.Stat{
			{
				Name:  stat.Atk,
				Kind:  stat.Percent,
				Value: 5,
			},
		},
		subStats: []stat.Stat{
			{
				Name:  stat.Acc,
				Kind:  stat.Flat,
				Value: 30,
			},
			{
				Name:  stat.Hp,
				Kind:  stat.Flat,
				Value: 30,
			},
		},
	},
	Scaglie: {
		mainStats: []stat.Stat{
			{
				Name:  stat.Atk,
				Kind:  stat.Percent,
				Value: 5,
			},
		},
		subStats: []stat.Stat{
			{
				Name:  stat.Acc,
				Kind:  stat.Flat,
				Value: 30,
			},
			{
				Name:  stat.Def,
				Kind:  stat.Flat,
				Value: 25,
			},
		},
	},
	LunaInsanguinata: {
		rarity:    4,
		effectStr: []string{"DA PENSARE.... (magari qualcosa col crit (niente di sbroccato grazie))"},
		Effect: []effect.Effect{effect.NewEffect(0, event.SetEntityData, effect.After, effect.Normal, func(evData event.EventData) event.EventData {

			if evData.Type() != event.SetEntityData {
				panic("")
			}

			//DA PENSARE.... (magari qualcosa col crit (niente di sbroccato grazie))
			return evData
		})},
		mainStats: []stat.Stat{
			{
				Name:  stat.Atk,
				Kind:  stat.Percent,
				Value: 7,
			},
			{
				Name:  stat.SpAtk,
				Kind:  stat.Percent,
				Value: 7,
			},
		},
		subStats: []stat.Stat{
			{
				Name:  stat.Acc,
				Kind:  stat.Flat,
				Value: 30,
			},
			{
				Name:  stat.CritRate,
				Kind:  stat.Flat,
				Value: 5,
			},
			{
				Name:  stat.CritDmg,
				Kind:  stat.Flat,
				Value: 10,
			},
		},
	},
}
