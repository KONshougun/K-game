package backendbridge

import (
	"errors"

	"github.com/KONshougun/K-game/game/adventure"
	"github.com/KONshougun/K-game/model"
	"github.com/KONshougun/K-game/model/entity/character"
	"github.com/KONshougun/K-game/model/equipment/armor"
	"github.com/KONshougun/K-game/model/equipment/weapon"
)

type CastleAction byte

const (
	Heal CastleAction = iota
	Buy
	Craft
)

type OrderKind byte

const (
	WeaponOrder OrderKind = iota
	ArmorOrder
	ItemOrder
)

// Order è ciò che il giocatore vuole comprare o costruire. Contano solo i campi relativi a Kind.
type Order struct {
	Kind OrderKind

	WeaponType weapon.WeaponType
	WeaponSet  weapon.WeaponSet

	ArmorPiece armor.ArmorPieceType
	ArmorSet   armor.ArmorSet

	Item     model.Item
	Quantity int
}

// Cost è una voce di prezzo: monete o materiali
type Cost struct {
	Item   model.Item
	Amount int
}

// CastleService elenca le operazioni che il castello si aspetta dal backend.
// Per attivare l'interfaccia basta implementarlo e assegnarlo a Castle.
type CastleService interface {
	// Available indica se l'azione esiste; reason spiega al giocatore perché è bloccata
	Available(action CastleAction) (ok bool, reason string)
	// HealCost e OrderCost restituiscono false se il prezzo non è definito
	HealCost(adv *adventure.Adventure, characters []*character.CharacterData) ([]Cost, bool)
	OrderCost(adv *adventure.Adventure, action CastleAction, order Order) ([]Cost, bool)

	Heal(adv *adventure.Adventure, characters []*character.CharacterData) error
	Buy(adv *adventure.Adventure, order Order) error
	Craft(adv *adventure.Adventure, order Order) error
}

// Castle è il servizio usato dalla scena del castello
var Castle CastleService = missingCastle{}

var errMissing = errors.New("operazione non ancora disponibile nel backend")

// missingCastle è valido finché adventure.Action è vuota: dichiara tutto non disponibile e non simula nulla
type missingCastle struct{}

func (missingCastle) Available(action CastleAction) (bool, string) {
	return false, [...]string{
		Heal:  "Cura non ancora disponibile: nel backend manca l'operazione che recupera gli HP.",
		Buy:   "Acquisto non ancora disponibile: nel backend mancano prezzi e operazione di acquisto.",
		Craft: "Forgia non ancora disponibile: nel backend mancano ricette e operazione di costruzione.",
	}[action]
}
func (missingCastle) HealCost(*adventure.Adventure, []*character.CharacterData) ([]Cost, bool) {
	return nil, false
}
func (missingCastle) OrderCost(*adventure.Adventure, CastleAction, Order) ([]Cost, bool) {
	return nil, false
}
func (missingCastle) Heal(*adventure.Adventure, []*character.CharacterData) error { return errMissing }
func (missingCastle) Buy(*adventure.Adventure, Order) error                       { return errMissing }
func (missingCastle) Craft(*adventure.Adventure, Order) error                     { return errMissing }
