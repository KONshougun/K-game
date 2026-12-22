package adventure

import (
	"math/rand"

	"github.com/KONshougun/K-game/game/areas"
	"github.com/KONshougun/K-game/game/enemies"
	"github.com/KONshougun/K-game/model/entity"
)

func SpawnAdventureEnemy(adv *Adventure) []*entity.EntityData {

	if adv.Inventory.Day == 0 {
		return []*entity.EntityData{enemies.NewBandit(1, nil, nil).GetEnemy().GetEntity()}
	}
	switch adv.Inventory.Area {
	case areas.Plains:
		r := rand.Intn(100)
		if r < 30 {

		}
	default:
		panic("Che cazzo gli hai passato??")
	}

	return nil
}
