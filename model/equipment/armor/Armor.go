package armor

import (
	"fmt"
)

type SetCounter struct {
	Set   ArmorSet
	Value uint8
}

type Armor struct {
	armorPieces [TypeCount]*ArmorPiece
	sets        []SetCounter
}

func NewArmor(aps ...*ArmorPiece) Armor {
	armor := Armor{
		sets: make([]SetCounter, 0, 5),
	}
	for _, ap := range aps {
		if !armor.AddPiece(ap) {
			panic(fmt.Sprintf("Il pezzo %v è ripetuto più volte", ap.pieceType))
		}
	}

	return armor
}

func (armor *Armor) AddPiece(ap *ArmorPiece) bool {
	if ap == nil {
		return false
	}

	if armor.armorPieces[ap.pieceType] == nil {
		armor.armorPieces[ap.pieceType] = ap
		armor.setArmorSet(ap.set, true)
		return true
	} else {
		return false
	}
}
func (armor *Armor) RemovePiece(t ArmorPieceType) bool {
	if armor.armorPieces[t] != nil {
		armor.setArmorSet(armor.armorPieces[t].set, false)
		armor.armorPieces[t] = nil
		return true
	} else {
		return false
	}
}
func (armor *Armor) SetPiece(ap *ArmorPiece) bool {
	if ap == nil {
		return false
	}
	armor.RemovePiece(ap.pieceType)
	armor.AddPiece(ap)
	return true
}
func (armor *Armor) setArmorSet(set ArmorSet, toAdd bool) {
	for i := 0; i < len(armor.sets); i++ {
		if armor.sets[i].Set == set {
			if toAdd {
				armor.sets[i].Value++
			} else {
				armor.sets[i].Value--
			}
			return
		}
	}
	if toAdd {
		armor.sets = append(armor.sets, SetCounter{
			Set:   set,
			Value: 1,
		})
	}
}
func (armor Armor) GetPiece(t ArmorPieceType) *ArmorPiece {
	return armor.armorPieces[t]
}
func (a Armor) Sets() []SetCounter {
	return a.sets
}

/*
	func (armor Armor) GetEffects() []effect.Effect {
		effs := make([]effect.Effect, 0, len(armor.sets))
		for i := 0; i < len(armor.sets); i++ {
			effs = append(effs, getEffects(armor.sets[i].Set, armor.sets[i].Value)...)
		}
		return effs
	}
*/
func (armor Armor) ForEach(f func(*ArmorPiece)) {
	for _, ap := range armor.armorPieces {
		if ap != nil {
			f(ap)
		}
	}
}
