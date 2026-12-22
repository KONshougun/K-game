package armor

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/KONshougun/K-game/game/comm"
	"github.com/KONshougun/K-game/model/equipment"
	"github.com/KONshougun/K-game/model/stat"
)

type ArmorPiece struct {
	equipment.Equipment

	pieceType ArmorPieceType
	set       ArmorSet
}

func NewArmorPiece(apType ArmorPieceType, set ArmorSet) ArmorPiece {
	ap := ArmorPiece{
		pieceType: apType,
		set:       set,

		MainStats: make([]stat.Stat, 0, 1),
	}

	ap.init()
	ap.Level = 1
	ap.MaxLevel = ap.Rarity*5 + 5

	return ap
}

// Serve a dire con quante sub spawna l'oggetto
func (ap *ArmorPiece) init() {
	ap.initRarity()
	ap.initMainStat()
	ap.initSub()
}

func (ap *ArmorPiece) initMainStat() {
	rate := rand.Intn(100)
	switch ap.pieceType {
	case Helmet:
		switch {
		case rate < 20:
			ap.MainStats = append(ap.MainStats, stat.NewStat(stat.Atk, stat.Percent, 3))
		case rate < 40:
			ap.MainStats = append(ap.MainStats, stat.NewStat(stat.SpAtk, stat.Percent, 3))
		case rate < 60:
			ap.MainStats = append(ap.MainStats, stat.NewStat(stat.St, stat.Percent, 3))
		case rate < 80:
			ap.MainStats = append(ap.MainStats, stat.NewStat(stat.Mp, stat.Percent, 3))
		case rate < 90:
			ap.MainStats = append(ap.MainStats, stat.NewStat(stat.CritRate, stat.Flat, 8))
		default:
			ap.MainStats = append(ap.MainStats, stat.NewStat(stat.CritDmg, stat.Flat, 10))
		}
	case Chest:
		switch {
		case rate < 30:
			ap.MainStats = append(ap.MainStats, stat.NewStat(stat.Hp, stat.Percent, 4))
		case rate < 55:
			ap.MainStats = append(ap.MainStats, stat.NewStat(stat.Def, stat.Percent, 5))
		case rate < 80:
			ap.MainStats = append(ap.MainStats, stat.NewStat(stat.SpDef, stat.Percent, 5))
		case rate < 90:
			ap.MainStats = append(ap.MainStats, stat.NewStat(stat.CritRes, stat.Flat, 7.5))
		default:
			ap.MainStats = append(ap.MainStats, stat.NewStat(stat.Res, stat.Flat, 5))
		}
	case Gloves:
		switch {
		case rate < 30:
			ap.MainStats = append(ap.MainStats, stat.NewStat(stat.Atk, stat.Percent, 3))
		case rate < 60:
			ap.MainStats = append(ap.MainStats, stat.NewStat(stat.SpAtk, stat.Percent, 3))
		case rate < 80:
			ap.MainStats = append(ap.MainStats, stat.NewStat(stat.Spd, stat.Percent, 3))
		case rate < 90:
			ap.MainStats = append(ap.MainStats, stat.NewStat(stat.Prf, stat.Percent, 15))
		default:
			ap.MainStats = append(ap.MainStats, stat.NewStat(stat.SpPrf, stat.Percent, 15))
		}
	case Legs:
		switch {
		case rate < 30:
			ap.MainStats = append(ap.MainStats, stat.NewStat(stat.Hp, stat.Percent, 4))
		case rate < 55:
			ap.MainStats = append(ap.MainStats, stat.NewStat(stat.Def, stat.Percent, 5))
		case rate < 80:
			ap.MainStats = append(ap.MainStats, stat.NewStat(stat.SpDef, stat.Percent, 5))
		case rate < 90:
			ap.MainStats = append(ap.MainStats, stat.NewStat(stat.StRg, stat.Flat, 15))
		default:
			ap.MainStats = append(ap.MainStats, stat.NewStat(stat.MpRg, stat.Flat, 15))
		}
	case Boots:
		switch {
		case rate < 30:
			ap.MainStats = append(ap.MainStats, stat.NewStat(stat.Hp, stat.Percent, 4))
		case rate < 50:
			ap.MainStats = append(ap.MainStats, stat.NewStat(stat.Spd, stat.Percent, 3))
		case rate < 65:
			ap.MainStats = append(ap.MainStats, stat.NewStat(stat.St, stat.Percent, 3))
		case rate < 80:
			ap.MainStats = append(ap.MainStats, stat.NewStat(stat.Mp, stat.Percent, 3))
		case rate < 90:
			ap.MainStats = append(ap.MainStats, stat.NewStat(stat.AtkSpd, stat.Flat, 5))
		default:
			ap.MainStats = append(ap.MainStats, stat.NewStat(stat.Eva, stat.Flat, 5))
		}
	default:
		panic("dajejeee")
	}
}
func (ap *ArmorPiece) initRarity() {
	rate := rand.Intn(100) + int(comm.DropRate)*5
	if rate < 60 {
		ap.Rarity = 1
	} else if rate < 90 {
		ap.Rarity = 2
	} else {
		ap.Rarity = 3
	}
}
func (ap *ArmorPiece) initSub() {
	rate := rand.Intn(100) + int(comm.DropRate)*5
	if rate < 40 {
		ap.addSubStats(1)
	} else if rate < 90 {
		ap.addSubStats(2)
	} else {
		ap.addSubStats(3)
	}
}

func (ap *ArmorPiece) addSubStats(count int) {
	if count+len(ap.SubStats) > 3 {
		panic("Count ambiguo: " + strconv.FormatUint(uint64(count), 10))
	}
	// Ripeto l'azione finche' non trovo una sub disponibile
	for count > 0 {
		// Vedo casualmente la sub che viene scelta
		subRate := rand.Intn(100)

		switch {
		case subRate < 20:
			if ap.SubStats[stat.Hp].Value != 0 {
				continue
			}
			ap.SubStats[stat.Hp].Value = 12
		case subRate < 35:
			if ap.SubStats[stat.Atk].Value != 0 {
				continue
			}
			ap.SubStats[stat.Atk].Value = 4
		case subRate < 50:
			if ap.SubStats[stat.SpAtk].Value != 0 {
				continue
			}
			ap.SubStats[stat.SpAtk].Value = 4
		case subRate < 60:
			if ap.SubStats[stat.Def].Value != 0 {
				continue
			}
			ap.SubStats[stat.Def].Value = 1.5
		case subRate < 70:
			if ap.SubStats[stat.SpDef].Value != 0 {
				continue
			}
			ap.SubStats[stat.SpDef].Value = 1.5
		case subRate < 80:
			if ap.SubStats[stat.Spd].Value != 0 {
				continue
			}
			ap.SubStats[stat.Spd].Value = 15
		case subRate < 90:
			if ap.SubStats[stat.St].Value != 0 {
				continue
			}
			ap.SubStats[stat.St].Value = 3
		default:
			if ap.SubStats[stat.Mp].Value != 0 {
				continue
			}
			ap.SubStats[stat.Mp].Value = 3
		}
		count--
	}
}

/*func (ap ArmorPiece) Reward() bool {
	return rand.Intn(100)-int(comm.DropRate)*5 < 80-int(ap.Level*2+ap.Rarity*10)
}*/

func (ap *ArmorPiece) Upgrade() (ArmorPiece, error) {
	if ap.MaxLvlReached {
		return ArmorPiece{}, fmt.Errorf("Level massimo già raggiunto")
	}
	ap.Level++
	for i := range ap.MainStats {
		ap.MainStats[i].Value *= 1.1
	}
	if ap.Level%3 == 0 {
		if len(ap.SubStats) < 3 {
			ap.addSubStats(1)
		} else {
			ap.SubStats[rand.Intn(len(ap.SubStats))].Value *= 1.5
		}
	}
	if ap.Level == ap.MaxLevel {
		ap.MaxLvlReached = true
	}
	return *ap, nil
}
