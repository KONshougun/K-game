package droptable

import (
	"math/rand"

	"github.com/KONshougun/K-game/game/comm"
	"github.com/KONshougun/K-game/model"
	"github.com/KONshougun/K-game/model/entity"
	"github.com/KONshougun/K-game/model/entity/enemy"
	"github.com/KONshougun/K-game/model/equipment/armor"
	"github.com/KONshougun/K-game/model/equipment/weapon"
)

type DropList struct {
	xp         uint16
	drops      []Drop
	weaponDrop []EquipmentDrop
	armorDrop  EquipmentDrop
}

type Drop struct {
	item      model.Item
	chance    uint8
	minAmount uint16
	maxAmount uint16
}

type EquipmentDrop struct {
	canDrop bool
	chance  uint8
}

var dropTable [enemy.EnemyCount]DropList = [enemy.EnemyCount]DropList{
	enemy.Bandit: {
		xp: 50,
		drops: []Drop{
			{
				item:      model.Gold,
				chance:    100,
				minAmount: 10,
				maxAmount: 50,
			},
		},
		weaponDrop: []EquipmentDrop{
			{
				canDrop: true,
				chance:  70,
			},
		},
		armorDrop: EquipmentDrop{
			canDrop: true,
			chance:  80,
		},
	},
}

type Reward struct {
	Xp          uint16
	Items       []Item
	Weapons     []weapon.Weapon
	ArmorPieces []armor.ArmorPiece
}
type Item struct {
	item   model.Item
	amount uint16
}

func GetReward(enemies []*entity.EntityData) Reward {

	var r Reward
	for _, e := range enemies {
		if e.EntityType != entity.Enemy {
			panic("coglione")
		}

		r.Xp += 50 * uint16(e.Level) * (1 + uint16(comm.DropRate)) / 2

		table := dropTable[e.EntityName]
		for _, drop := range table.drops {
			if rand.Intn(100) < int(drop.chance) {
				r.Items = append(r.Items, Item{
					item: drop.item,
					amount: (drop.minAmount + uint16(rand.Intn(int(drop.maxAmount-drop.minAmount)))) *
						uint16(1+comm.DropRate) / 2,
				})
			}
		}
		for i, w := range e.Weapons {
			if table.weaponDrop[i].canDrop && rand.Intn(100) < int(table.weaponDrop[i].chance) {
				r.Weapons = append(r.Weapons, *w)
			}
		}

		if table.armorDrop.canDrop {
			e.Armor.ForEach(func(ap *armor.ArmorPiece) {
				if rand.Intn(100) < int(table.armorDrop.chance) {
					r.ArmorPieces = append(r.ArmorPieces, *ap)
				}
			})
		}
	}

	return r
}
