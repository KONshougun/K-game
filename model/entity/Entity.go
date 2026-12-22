package entity

import (
	"math"
	"math/rand"
	"sort"

	"github.com/KONshougun/K-game/game/combat/effect"
	"github.com/KONshougun/K-game/game/combat/event"
	"github.com/KONshougun/K-game/model/equipment/armor"
	"github.com/KONshougun/K-game/model/equipment/weapon"
	"github.com/KONshougun/K-game/model/stat"
	"github.com/KONshougun/K-game/model/values"
)

type EntityType byte

const (
	Character EntityType = iota
	Enemy
	//Support
)

func (s EntityType) String() string {
	return [...]string{
		"Character",
		"Enemy",
		"Support",
	}[s]
}

type Entity interface {
	GetEntity() *EntityData
}

// forse in futuro si potranno rimuovere
type Controller interface {
	Attack(e *EntityData, opponents []*EntityData) (map[int][]*values.Damage, int)
	GetTarget(targets []*EntityData, targetCount uint8, differentTargets, randomTargets bool) []int
}

type FightStats struct {
	Stats stat.Stats

	Shield, MaxHp, MaxSt, MaxMp float64
}
type EntityData struct {
	Controller
	EntityType

	Name       string
	EntityName byte
	Level      uint8
	MaxLvl     uint8
	Classes    []EntityClass

	Weapons []*weapon.Weapon
	Armor   armor.Armor

	Abilities []Ability
	Passives  []Passive

	BaseStats stat.Stats
	FightStats

	Effects [event.EventCount][]effect.Effect
	Buffs   []effect.Buff
}

func NewEntity(name string, eName byte, c Controller) *EntityData {
	e := &EntityData{
		Controller: c,
		Name:       name,
		EntityName: eName,
		Level:      1,
		MaxLvl:     100,
		Weapons:    make([]*weapon.Weapon, 0, 1),
		Armor:      armor.NewArmor(),
		FightStats: FightStats{},
	}
	return e
}

func (e *EntityData) SetBaseStats(s stat.Stats) {
	e.BaseStats = s
}

func (e *EntityData) SetStatsOf(lvl uint8, baseStat stat.Stats) {
	var multipliers stat.Stats

	// Somma dei moltiplicatori delle classi
	for _, class := range e.Classes {
		for sn, v := range EntiityClassesMultiplier[class] {
			multipliers[stat.StatName(sn)] += v
		}
	}

	// Media dei moltiplicatori
	classCount := float64(len(e.Classes))
	for sn, v := range multipliers {
		multipliers[sn] = v / classCount
	}
	// Progressione del livello
	exponent := float64(lvl-1) / float64(e.MaxLvl-1)

	// Calcolo statistiche
	for sn, f := range multipliers {
		//Le statistiche senza moltiplicatore non crescono: con 0 (o NaN senza classi) si azzererebbero
		if !(f > 0) {
			f = 1
		}
		e.BaseStats[sn] = baseStat[sn] * float64(math.Pow(float64(f), exponent))
	}
}

func (e *EntityData) CalculateStats( /*evt event.EventData*/ ) stat.Stats {
	var stats stat.Stats

	copy(stats[:], e.BaseStats[:])

	percStats, flatStats := e.GetEquipmentStats()
	for sn, v := range percStats {
		stats[sn] *= (100 + v) / 100
	}
	for sn, v := range flatStats {
		stats[sn] += v
	}
	return stats
}

func (e *EntityData) GetEquipmentStats() (stat.Stats, stat.Stats) {

	var percStats stat.Stats
	var flatStats stat.Stats

	for _, w := range e.Weapons {
		percStats, flatStats = w.GetStats(percStats, flatStats)

	}

	e.Armor.ForEach(func(ap *armor.ArmorPiece) {
		percStats, flatStats = ap.GetStats(percStats, flatStats)
	})

	return percStats, flatStats
}

func (e *EntityData) AvailableAbilities() ([]bool, []string) {
	abilities := make([]bool, len(e.Abilities))
	appSrt := make([]string, len(e.Abilities))
	for i := range e.Abilities {
		abilities[i], appSrt[i] = e.Abilities[i].IsUsable(e)
	}
	return abilities, appSrt
}
func (e *EntityData) CastAbility(abilityIdx int, opponents []*EntityData) map[int][]*values.Damage {
	if abilityIdx == -1 {
		e.Recovery()
		return map[int][]*values.Damage{}
	}
	e.Abilities[abilityIdx].CastAbility(&e.Stats)
	return e.Abilities[abilityIdx].Execute(opponents)
}
func (e *EntityData) Recovery() {
	e.Stats[stat.St] *= 1.30
	if e.Stats[stat.St] > e.MaxSt {
		e.Stats[stat.St] = e.MaxSt
	}
	e.Stats[stat.Mp] *= 1.30
	if e.Stats[stat.Mp] > e.MaxMp {
		e.Stats[stat.Mp] = e.MaxMp
	}
	e.Stats[stat.Spd] -= 500 + e.Stats[stat.AtkSpd]
}

func (e *EntityData) CalculateDmg(dmg, spDmg float64, enemyStat stat.Stats, dmgT values.DamageType) float64 {
	switch dmgT {
	case values.Flat, values.Crit, values.SuperCrit, values.UltraCrit:
		dmg, spDmg = e.GetCritDmg(enemyStat, dmg, spDmg, dmgT)
		def := enemyStat[stat.Def] - e.Stats[stat.Prf]
		if def > 0 {
			dmg -= def
			if dmg < 0 {
				dmg = 0
			}
		} else {
			dmg -= def * 1.25
		}
		spDef := enemyStat[stat.SpDef] - e.Stats[stat.SpPrf]
		if spDef > 0 {
			spDmg -= spDef
			if spDmg < 0 {
				spDmg = 0
			}
		} else {
			spDmg -= spDef * 1.25
		}
		return dmg + spDmg
	case values.Pure:
		return dmg + spDmg
	case values.Miss:
		return 0
	default:
		panic("wow")
	}
}

func (e *EntityData) Damaged(dmg *values.Damage) bool {
	switch dmg.Target {
	case values.ShieldDmg:
		e.Shield -= dmg.Amount
	case values.HealthDmg:
		e.Stats[stat.Hp] -= dmg.Amount
	case values.Normal:
		e.Shield -= dmg.Amount
		if e.Shield < 0 {
			e.Stats[stat.Hp] += e.Shield
			e.Shield = 0
		}
	}
	return e.Stats[stat.Hp] <= 0
}
func (e *EntityData) AddEffect(ev event.EventType, trg effect.TriggerTiming, priority effect.PriorityType, f func(evt event.EventData) event.EventData) uint16 {
	var id uint16
	if len(e.Effects) > 0 {
		id = 1
	} else {
		id = e.Effects[ev][len(e.Effects[ev])-1].Id + 1
	}
	e.Effects[ev] = append(e.Effects[ev], effect.NewEffect(id, ev, trg, priority, f))
	return id
}
func (e *EntityData) RemoveEffect(ev event.EventType, id uint16) {
	for i := range e.Effects[ev] {
		if e.Effects[ev][i].Id == id {
			e.Effects[ev] = append(e.Effects[ev][:i], e.Effects[ev][i+1:]...)
			return
		}
	}
}
func (e *EntityData) AddBuff(b effect.Buff) uint16 {
	var id uint16
	if len(e.Buffs) > 0 {
		id = e.Buffs[len(e.Buffs)-1].Id + 1
	} else {
		id = 1
	}
	b.Id = id
	e.Buffs = append(e.Buffs, b)
	e.Buffs[len(e.Buffs)-1].GetBuff()
	return id
}
func (e *EntityData) RemoveBuff(id uint16) {
	for i := range e.Buffs {
		if e.Buffs[i].Id == id {
			e.Buffs[i].RemoveBuff()
			e.Buffs = append(e.Buffs[:i], e.Buffs[i+1:]...)
		}
	}
}
func (e *EntityData) TriggerEffects(ev event.EventType, trg effect.TriggerTiming, evData event.EventData) event.EventData {
	for _, ef := range e.GetEffectsOrdered(ev) {
		if ef.Trigger == trg {
			evData = ef.Activate(evData)
		}
	}

	/*for _, w := range e.Weapons{
		w.tri
	}*/
	return evData
}
func (e *EntityData) GetEffectsOrdered(ev event.EventType) []effect.Effect {
	effect := append([]effect.Effect(nil), e.Effects[ev]...)

	sort.SliceStable(effect, func(i, j int) bool {
		return effect[i].Priority < effect[j].Priority
	})

	return effect
}

func (e *EntityData) AbilitiesCdReset() {
	for i := range e.Abilities {
		e.Abilities[i].Cooldown = 0
	}
}
func (e *EntityData) RestoreEnergy() {
	e.Stats[stat.St] += e.Stats[stat.StRg]
	if e.Stats[stat.St] > e.MaxSt {
		e.Stats[stat.St] = e.MaxSt
	}
	e.Stats[stat.Mp] += e.Stats[stat.MpRg]
	if e.Stats[stat.Mp] > e.MaxMp {
		e.Stats[stat.Mp] = e.MaxMp
	}
}
func (e *EntityData) AbilityCdReduction() {
	for i := range e.Abilities {
		//fmt.Printf("PRIMA: e.Abilities[i].Cooldown: %v\n", e.Abilities[i].Cooldown)
		e.Abilities[i].Cooldown--
		//fmt.Printf("DOPO: e.Abilities[i].Cooldown: %v\n", e.Abilities[i].Cooldown)
	}
}
func (e *EntityData) BuffCdReduction() {
	for i := len(e.Buffs) - 1; i >= 0; i-- {
		if !e.Buffs[i].DecreaseDuration() {
			e.Buffs = append(e.Buffs[:i], e.Buffs[i+1:]...)
		}
	}
}

// FIGHT FUNCS
func (e *EntityData) HasHit(defenderStat stat.Stats, abilityAcc float64) bool {
	return rand.Intn(100) < int(e.Stats[stat.Acc]+abilityAcc-defenderStat[stat.Eva])
}

func (e *EntityData) HasCritted(dmgT values.DamageType) values.DamageType {
	if dmgT != values.Flat {
		return dmgT
	}
	rate := float64(rand.Intn(100))
	if rate < e.Stats[stat.CritRate] {
		if rate*2 < e.Stats[stat.CritRate] {
			if rate*5 < e.Stats[stat.CritRate] {
				return values.UltraCrit
			} else {
				return values.SuperCrit
			}
		} else {
			return values.Crit
		}
	}
	return values.Flat
}

func (e *EntityData) GetCritDmg(defenderStat stat.Stats, dmg, spDmg float64, critType values.DamageType) (float64, float64) {
	if defenderStat[stat.CritRes] >= 100 {
		panic("COGLIONE")
	}
	app := ((1 + e.Stats[stat.CritDmg]/100) * (1 - defenderStat[stat.CritRes]/100))
	switch critType {
	case values.Flat:
		return dmg, spDmg
	case values.Crit:
		return dmg * app, spDmg * app
	case values.SuperCrit:
		return dmg * app * 1.5, spDmg * app * 1.5
	case values.UltraCrit:
		return dmg * app * 3.5, spDmg * app * 3.5
	default:
		panic("get out")
	}
}
