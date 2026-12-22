// Package backendbridge è l'unico punto in cui l'interfaccia passa al backend i dati scelti dal giocatore.
//
// Non contiene regole di gioco: chiama le funzioni esistenti del backend e, dove mancano, lo dichiara.
// Quando le API cambieranno (bersagli, xp, castello) basterà aggiornare questo package, non le scene.
package backendbridge

import (
	"fmt"
	"slices"

	"github.com/KONshougun/K-game/game/adventure"
	"github.com/KONshougun/K-game/game/combat"
	fight "github.com/KONshougun/K-game/game/combat/Fight"
	"github.com/KONshougun/K-game/model/entity"
	"github.com/KONshougun/K-game/model/entity/character"
	droptable "github.com/KONshougun/K-game/model/entity/enemy/dropTable"
	"github.com/KONshougun/K-game/model/values"
)

// SpawnEnemies chiede al backend gli avversari della zona corrente.
// SpawnAdventureEnemy va in panic nelle zone che non gestisce ancora: qui diventa un errore da mostrare.
func SpawnEnemies(adv *adventure.Adventure) (enemies []*entity.EntityData, err error) {
	defer func() {
		if r := recover(); r != nil {
			enemies, err = nil, fmt.Errorf("zona non ancora gestita dal backend: %v", r)
		}
	}()
	enemies = adventure.SpawnAdventureEnemy(adv)
	if len(enemies) == 0 {
		return nil, fmt.Errorf("il backend non ha generato avversari")
	}
	return enemies, nil
}

// TargetRule descrive quali bersagli chiedere al giocatore per un'abilità
type TargetRule struct {
	Count     int   //0: l'abilità non richiede un bersaglio
	Different bool  //ogni avversario si può scegliere una volta sola
	Allowed   []int //indici degli avversari selezionabili
}

// GetTargetRule legge le regole dal backend: Ability.TargetCount/DifferentTargets e CharacterForcedTargets
func GetTargetRule(btlData *combat.BattleData, actor *entity.EntityData, abilityIdx int) TargetRule {
	ability := actor.Abilities[abilityIdx]
	rule := TargetRule{Different: ability.DifferentTargets}
	for i := range btlData.GetOpponentsOf(actor.EntityType) {
		if len(character.CharacterForcedTargets) == 0 || slices.Contains(character.CharacterForcedTargets, i) {
			rule.Allowed = append(rule.Allowed, i)
		}
	}
	rule.Count = min(int(ability.TargetCount), len(rule.Allowed))
	return rule
}

// targetController risponde a GetTarget con i bersagli scelti nell'interfaccia.
// entity.Controller è un'interfaccia pubblica del backend, quindi non serve modificarlo.
type targetController struct {
	entity.Controller
	targets []int
}

func (c targetController) GetTarget(opponents []*entity.EntityData, targetCount uint8, differentTargets, randomTargets bool) []int {
	if randomTargets {
		//I bersagli casuali restano una decisione del backend
		return c.Controller.GetTarget(opponents, targetCount, differentTargets, true)
	}
	return c.targets
}

// StartAttack lancia l'abilità sui bersagli scelti e restituisce i danni calcolati ma non ancora applicati.
// Con targets nil i bersagli li sceglie il backend (nemici, recupero).
//
// Quando StartAttack del backend riceverà i bersagli come parametro, targetController si potrà eliminare.
func StartAttack(btlData *combat.BattleData, actor *entity.EntityData, abilityIdx int, targets []int) map[int][]*values.Damage {
	if len(targets) > 0 {
		original := actor.Controller
		actor.Controller = targetController{original, targets}
		defer func() { actor.Controller = original }()
	}
	return fight.StartAttack(btlData, actor, abilityIdx)
}

// Hit è l'esito dei colpi su un singolo bersaglio
type Hit struct {
	Target *entity.EntityData
	Damage []*values.Damage
	Killed bool
}

// ApplyAttack applica i danni e riporta l'esito per ogni bersaglio.
//
// fight.Attack usa gli indici della lista degli avversari, che si accorcia a ogni uccisione.
// Procedere dall'ultimo indice al primo, un colpo per volta, mantiene validi quelli ancora da usare.
func ApplyAttack(btlData *combat.BattleData, actor *entity.EntityData, damages map[int][]*values.Damage) []Hit {
	indexes := make([]int, 0, len(damages))
	for i := range damages {
		indexes = append(indexes, i)
	}
	slices.Sort(indexes)

	hits := make([]Hit, 0, len(indexes))
	for _, i := range slices.Backward(indexes) {
		hit := Hit{Target: btlData.GetOpponentsOf(actor.EntityType)[i]}
		for _, dmg := range damages[i] {
			fight.Attack(btlData, actor, map[int][]*values.Damage{i: {dmg}})
			hit.Damage = append(hit.Damage, dmg)
			if !slices.Contains(btlData.GetOpponentsOf(actor.EntityType), hit.Target) {
				hit.Killed = true
				break
			}
		}
		hits = append(hits, hit)
	}
	return hits
}

// EndFight chiude lo scontro. defeated sono gli avversari eliminati, che il backend non conserva:
// la sua ricompensa risulta quindi vuota e va richiesta passandogli l'elenco corretto.
func EndFight(btlData *combat.BattleData, defeated []*entity.EntityData) (bool, droptable.Reward) {
	won, reward := fight.EndFight(btlData)
	if won && reward.Xp == 0 && len(defeated) > 0 {
		reward = droptable.GetReward(defeated)
	}
	return won, reward
}
