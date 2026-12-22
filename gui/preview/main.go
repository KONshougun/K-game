// Comando preview apre direttamente una schermata con dati di prova, per lavorare sulla grafica
// e provare casi che il gioco non genera ancora (più avversari, più personaggi, livelli alti).
//
// Va eseguito dalla cartella principale, dove si trova asset/:
//
//	go run ./gui/preview -scene battle -enemies 3 -level 10
package main

import (
	"flag"
	"log"

	"github.com/KONshougun/K-game/game/adventure"
	"github.com/KONshougun/K-game/game/areas"
	"github.com/KONshougun/K-game/game/characters"
	"github.com/KONshougun/K-game/game/combat"
	"github.com/KONshougun/K-game/game/enemies"
	"github.com/KONshougun/K-game/gui"
	"github.com/KONshougun/K-game/gui/component/container"
	guihandler "github.com/KONshougun/K-game/gui/guiHandler"
	battlescene "github.com/KONshougun/K-game/gui/scene/battleScene"
	guiadventure "github.com/KONshougun/K-game/gui/scene/guiAdventure"
	inventoryscene "github.com/KONshougun/K-game/gui/scene/inventoryScene"
	setcharactersscene "github.com/KONshougun/K-game/gui/scene/setCharactersScene"
	"github.com/KONshougun/K-game/model/entity"
	"github.com/KONshougun/K-game/model/entity/character"
)

func main() {
	scene := flag.String("scene", "battle", "map, castle, characters, battle, inventory")
	enemiesCount := flag.Int("enemies", 3, "numero di avversari (1-4)")
	party := flag.Int("party", 1, "numero di personaggi (1-4)")
	level := flag.Int("level", 1, "livello dei personaggi")
	areaId := flag.Int("area", int(areas.Plains), "zona, secondo gli id di game/areas")
	speed := flag.Float64("speed", 1, "velocità delle animazioni")
	quick := flag.Bool("quick", false, "salta la scelta con un solo bersaglio")
	flag.Parse()
	guihandler.Prefs.AnimationSpeed = *speed
	guihandler.Prefs.QuickTarget = *quick

	adv := adventure.InitAdventure()
	for i := range min(max(*party, 1), 4) {
		adv.Inventory.Characters[i] = characters.NewKnight(uint8(*level), nil, nil)
	}
	btlData := &combat.BattleData{Area: areas.AreaId(*areaId)}
	for range min(max(*enemiesCount, 1), 4) {
		btlData.Opponents = append(btlData.Opponents, enemies.NewBandit(1, nil, nil).GetEntity())
	}

	//La mappa fa da base: riceve l'esito degli scontri come nel gioco vero
	gui.Game.SetData(&guihandler.NewAdventureData{AdvData: adv})
	var opened container.Scene
	switch *scene {
	case "map":
	case "castle":
		opened = guiadventure.NewCastleScene(adv)
	case "characters":
		opened = setcharactersscene.NewSetCharacterScene(adv.Inventory.Characters[:], btlData, func(*entity.EntityData) bool { return false })
	case "battle":
		btlData.Team = ownedTeam(adv).GetEntities()
		opened = battlescene.NewBattleScene(btlData)
	case "inventory":
		opened = inventoryscene.New(adv, inventoryscene.CharactersTab)
	default:
		log.Fatalf("schermata sconosciuta: %s", *scene)
	}
	gui.NewGame(&opener{Scene: guiadventure.NewAdvenureScene(), next: opened})
}

func ownedTeam(adv *adventure.Adventure) character.Team {
	team := character.Team{}
	for _, c := range adv.Inventory.Characters {
		if c != nil {
			team = append(team, c)
		}
	}
	return team
}

// opener inizializza la mappa e poi apre la schermata richiesta
type opener struct {
	container.Scene
	next container.Scene
	done bool
}

func (o *opener) Update() error {
	err := o.Scene.Update()
	if !o.done && o.next != nil {
		o.done = true
		gui.Game.AddScene(o.next)
	}
	return err
}
