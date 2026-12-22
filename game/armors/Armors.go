package armors

import (
	"github.com/KONshougun/K-game/game/combat/effect"
	"github.com/KONshougun/K-game/game/combat/event"
	"github.com/KONshougun/K-game/game/combat/handler"
	"github.com/KONshougun/K-game/model/equipment/armor"
	"github.com/KONshougun/K-game/model/stat"
)

type ArmorEffect struct {
	Effect         effect.Effect
	Description    string
	RequiredPieces uint8
}

type ArmorData struct {
	Effects []ArmorEffect
}

func GetEffects(a armor.Armor) []effect.Effect {
	var effs []effect.Effect
	for _, sc := range a.Sets() {
		for _, eff := range ArmorEffects[sc.Set].Effects {
			if sc.Value >= eff.RequiredPieces {
				effs = append(effs, eff.Effect)
			}
		}
	}
	return effs
}

/*

func getEffects(set armors.ArmorSet, count uint8) []effect.Effect {
	effs := make([]effect.Effect, 0, len(armors.ArmorEffects[set].Effects))
	for _, eff := range armors.ArmorEffects[set].Effects {
		if count >= eff.RequiredPieces {
			effs = append(effs, eff.Effect)
		}
	}
	return effs
}
*/

var ArmorEffects = [armor.SetCount]ArmorData{
	armor.Ferro: {
		[]ArmorEffect{
			{
				RequiredPieces: 2,
				Description:    "Aumenta l'attacco di 20",
				Effect: effect.NewEffect(0, event.SetEntityData, effect.None, effect.Normal, func(evData event.EventData) event.EventData {
					ev, _ := evData.(*handler.SetEntityData)
					ev.FlatStats[stat.Atk] += 20
					return evData
				}),
			},
			{
				RequiredPieces: 5,
				Description:    "Aumenta gli hp di 20 la difesa di 16",
				Effect: effect.NewEffect(0, event.SetEntityData, effect.None, effect.Normal, func(evData event.EventData) event.EventData {
					ev, _ := evData.(*handler.SetEntityData)
					ev.FlatStats[stat.Hp] += 20
					ev.FlatStats[stat.Def] += 16
					return evData
				}),
			},
		},
	},
	armor.Lupo: {
		[]ArmorEffect{
			{
				RequiredPieces: 2,
				Description:    "Aumenta la stamina di 25",
				Effect: effect.NewEffect(0, event.SetEntityData, effect.None, effect.Normal, func(evData event.EventData) event.EventData {
					ev, _ := evData.(*handler.SetEntityData)
					ev.FlatStats[stat.St] += 25
					return evData
				}),
			}, {
				RequiredPieces: 5,
				Description:    "Aumenta l'attacco di 15 e la velocità di 20",
				Effect: effect.NewEffect(0, event.SetEntityData, effect.None, effect.Normal, func(evData event.EventData) event.EventData {
					ev, _ := evData.(*handler.SetEntityData)
					ev.FlatStats[stat.Atk] += 15
					ev.FlatStats[stat.Spd] += 20
					return evData
				}),
			},
		},
	},
	armor.Ossa: {
		[]ArmorEffect{
			{
				RequiredPieces: 2,
				Description:    "Aumenta la difesa di 10",
				Effect: effect.NewEffect(0, event.SetEntityData, effect.None, effect.Normal, func(evData event.EventData) event.EventData {
					ev, _ := evData.(*handler.SetEntityData)
					ev.FlatStats[stat.Def] += 10
					return evData
				}),
			}, {
				RequiredPieces: 5,
				Description:    "Aumenta gli hp di 25 e l'attacco di 20",
				Effect: effect.NewEffect(0, event.SetEntityData, effect.None, effect.Normal, func(evData event.EventData) event.EventData {
					ev, _ := evData.(*handler.SetEntityData)
					ev.FlatStats[stat.Hp] += 25
					ev.FlatStats[stat.Atk] += 20
					return evData
				}),
			},
		},
	},
	armor.Scaglie: {
		[]ArmorEffect{
			{
				RequiredPieces: 2,
				Description:    "Aumenta il mana di 25",
				Effect: effect.NewEffect(0, event.SetEntityData, effect.None, effect.Normal, func(evData event.EventData) event.EventData {
					ev, _ := evData.(*handler.SetEntityData)
					ev.FlatStats[stat.Mp] += 25
					return evData
				}),
			}, {
				RequiredPieces: 5,
				Description:    "Aumenta l'attacco speciale di 20 e la difesa di 20",
				Effect: effect.NewEffect(0, event.SetEntityData, effect.None, effect.Normal, func(evData event.EventData) event.EventData {
					ev, _ := evData.(*handler.SetEntityData)
					ev.FlatStats[stat.SpAtk] += 20
					ev.FlatStats[stat.Def] += 20
					return evData
				}),
			},
		},
	},
	armor.Ketos: {
		[]ArmorEffect{
			{
				RequiredPieces: 2,
				Description:    "Aumenta gli hp di 50 e la velocità di 100",
				Effect: effect.NewEffect(0, event.SetEntityData, effect.None, effect.Normal, func(evData event.EventData) event.EventData {
					ev, _ := evData.(*handler.SetEntityData)
					ev.FlatStats[stat.Hp] += 50
					ev.FlatStats[stat.Spd] += 100
					return evData
				}),
			}, {
				RequiredPieces: 5,
				Description:    "Aumenta la difesa e la difesa speciale di 25",
				Effect: effect.NewEffect(0, event.SetEntityData, effect.None, effect.Normal, func(evData event.EventData) event.EventData {
					ev, _ := evData.(*handler.SetEntityData)
					ev.FlatStats[stat.Def] += 25
					ev.FlatStats[stat.SpDef] += 25
					return evData
				}),
			},
		},
	},
	armor.Fenice: {
		[]ArmorEffect{
			{
				RequiredPieces: 2,
				Description:    "Aumenta la difesa speciale di 20 e il mana di 30",
				Effect: effect.NewEffect(0, event.SetEntityData, effect.None, effect.Normal, func(evData event.EventData) event.EventData {
					ev, _ := evData.(*handler.SetEntityData)
					ev.FlatStats[stat.SpDef] += 20
					ev.FlatStats[stat.Mp] += 30
					return evData
				}),
			}, {
				RequiredPieces: 5,
				Description:    "Aumenta l'attacco speciale di 25 e la perforazione speciale  di 7",
				Effect: effect.NewEffect(0, event.SetEntityData, effect.None, effect.Normal, func(evData event.EventData) event.EventData {
					ev, _ := evData.(*handler.SetEntityData)
					ev.FlatStats[stat.SpPrf] += 7
					ev.FlatStats[stat.SpAtk] += 25
					return evData
				}),
			},
		},
	},
}
