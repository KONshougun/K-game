package area

import (
	"sort"

	"github.com/KONshougun/K-game/game/areas"
	"github.com/KONshougun/K-game/game/combat/effect"
	"github.com/KONshougun/K-game/game/combat/event"
	"github.com/KONshougun/K-game/game/combat/handler"
	"github.com/KONshougun/K-game/model/stat"
)

type Area struct {
	//Id      areas.AreaId
	Effects [event.EventCount][]effect.Effect

	HasFight bool
}

func (area Area) TriggerEffects(ev event.EventType, trg effect.TriggerTiming, evData event.EventData) event.EventData {
	for _, ef := range area.GetEffectsOrdered(ev) {
		if ef.Trigger == trg {
			evData = ef.Activate(evData)
		}
	}
	return evData
}
func (a *Area) GetEffectsOrdered(ev event.EventType) []effect.Effect {
	effect := append([]effect.Effect(nil), a.Effects[ev]...)

	sort.SliceStable(effect, func(i, j int) bool {
		return effect[i].Priority < effect[j].Priority
	})

	return effect
}

var Areas = [areas.AreasCount]Area{
	areas.Castle: {
		Effects:  [event.EventCount][]effect.Effect{},
		HasFight: false,
	},
	areas.Plains: {
		Effects:  [event.EventCount][]effect.Effect{},
		HasFight: true,
	},
	areas.Woods: {
		Effects:  [event.EventCount][]effect.Effect{},
		HasFight: true,
	},
	areas.Graveyard: {
		Effects:  [event.EventCount][]effect.Effect{},
		HasFight: true,
	},
	areas.Beach: {
		Effects:  [event.EventCount][]effect.Effect{},
		HasFight: true,
	},
	areas.Ocean: {
		Effects: [event.EventCount][]effect.Effect{
			event.StartFight: {
				effect.NewEffect(0, event.StartFight, effect.After, effect.Normal, func(evData event.EventData) event.EventData {
					ev, _ := evData.(*handler.StartFight)

					for _, c := range ev.BtlData.Team {
						c.Stats[stat.Atk] *= 0.95
						c.Stats[stat.SpAtk] *= 0.95
					}
					for _, e := range ev.BtlData.Opponents {
						e.Stats[stat.Atk] *= 0.95
						e.Stats[stat.SpAtk] *= 0.95
					}

					return evData
				}),
			},
		},
		HasFight: true,
	},
}
