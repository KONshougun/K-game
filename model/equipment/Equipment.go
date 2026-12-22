package equipment

import (
	"github.com/KONshougun/K-game/model/stat"
	s "github.com/KONshougun/K-game/model/stat"
)

type Equipment struct {
	MainStats []s.Stat
	SubStats  []s.Stat

	//rarity: COMURE=2, RARE=3, LEGGENDARIE=4
	Rarity        uint8
	Level         uint8
	MaxLevel      uint8
	MaxLvlReached bool
}

func (e *Equipment) GetStats(percStats, flatStats stat.Stats) (stat.Stats, stat.Stats) {

	for _, s := range e.MainStats {
		switch s.Kind {
		case stat.Flat:
			flatStats[s.Name] += s.Value
		case stat.Percent:
			percStats[s.Name] += s.Value
		default:
			panic("daje")
		}
	}
	for _, s := range e.SubStats {
		switch s.Kind {
		case stat.Flat:
			flatStats[s.Name] += s.Value
		case stat.Percent:
			percStats[s.Name] += s.Value
		default:
			panic("daje")
		}
	}

	return percStats, flatStats
}
