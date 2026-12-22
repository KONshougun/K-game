package backendbridge

import (
	"github.com/KONshougun/K-game/game/adventure"
	"github.com/KONshougun/K-game/model/entity"
	"github.com/KONshougun/K-game/model/entity/character"
	"github.com/KONshougun/K-game/model/stat"
)

// GetCharacters restituisce i personaggi posseduti, nell'ordine dell'inventario
func GetCharacters(adv *adventure.Adventure) []*character.CharacterData {
	characters := make([]*character.CharacterData, 0, len(adv.Inventory.Characters))
	for _, c := range adv.Inventory.Characters {
		if c != nil {
			characters = append(characters, c.GetCharacter())
		}
	}
	return characters
}

// FindCharacter risale dal combattente al personaggio (nil se non appartiene al giocatore)
func FindCharacter(adv *adventure.Adventure, e *entity.EntityData) *character.CharacterData {
	for _, c := range GetCharacters(adv) {
		if c.GetEntity() == e {
			return c
		}
	}
	return nil
}

// GetHp restituisce vita attuale e massima fuori dal combattimento.
// Prima del primo scontro il backend non ha ancora inizializzato le statistiche: vale il massimo calcolato.
func GetHp(e *entity.EntityData) (current, maximum float64) {
	if e.MaxHp == 0 {
		hp := e.CalculateStats()[stat.Hp]
		return hp, hp
	}
	return e.Stats[stat.Hp], e.MaxHp
}

// XpGrant è la scelta del giocatore su come distribuire l'esperienza
type XpGrant struct {
	Character *character.CharacterData
	Amount    float64
}

// XpResult riporta il cambiamento di livello deciso dal backend
type XpResult struct {
	Character          *character.CharacterData
	OldLevel, NewLevel uint8
	Unlocked           []string //abilità diventate disponibili
}

// GrantXp consegna l'esperienza ai personaggi; soglie e livelli li calcola CharacterData.LevelUp
func GrantXp(grants []XpGrant) []XpResult {
	results := make([]XpResult, 0, len(grants))
	for _, g := range grants {
		if g.Amount <= 0 {
			continue
		}
		c := g.Character
		r := XpResult{Character: c, OldLevel: c.Level}
		locked := make([]bool, len(c.Abilities))
		for i := range c.Abilities {
			locked[i] = !c.Abilities[i].Unlock
		}

		c.Xp += g.Amount
		c.LevelUp()

		r.NewLevel = c.Level
		for i := range c.Abilities {
			if locked[i] && c.Abilities[i].Unlock {
				r.Unlocked = append(r.Unlocked, c.Abilities[i].Name)
			}
		}
		results = append(results, r)
	}
	return results
}
