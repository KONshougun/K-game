# Verbale: modifiche al backend

Cosa serve al frontend, perché e come farlo. In ordine di importanza per il gioco.

Quasi tutto il collegamento tra interfaccia e backend sta in `gui/backendBridge/`: cambiando le API si aggiorna quel package, non le scene.

## Già corretto (tre piccoli bug)

| File | Problema | Correzione |
| --- | --- | --- |
| `model/entity/character/Character.go` | A fine scontro il rapporto era invertito (`MaxHp / Hp`): chi vinceva ferito ripartiva con 311/238 HP | `Hp / MaxHp`, e lo stesso per ST e MP |
| `model/entity/Entity.go`, `SetStatsOf` | Le statistiche senza moltiplicatore di classe (Acc, Eva, Res, Qtr) diventavano 0 dal livello 2 | Senza moltiplicatore il valore resta quello base |
| `model/entity/enemy/dropTable/DropTable.go` | Gli XP erano calcolati in `uint8`: dal livello 6 del nemico il numero ripartiva da zero | Calcolo in `uint16` |

**Effetto sul bilanciamento:** ora le ferite restano da uno scontro all'altro. Finché la cura al castello non esiste, un personaggio può solo consumarsi.

## 1. Cura al castello

**Perché:** senza cura l'avventura finisce per logoramento.

**Come:** `adventure.Action` è vuota. Serve una funzione che riporti `CurrHp`, `CurrSt`, `CurrMp` a 1 e, se previsto, scali le monete:

```go
func Heal(adv *Adventure, characters []*character.CharacterData) error
```

Vanno aggiornate anche `Stats[Hp]`, `Stats[St]` e `Stats[Mp]`: fuori dallo scontro l'interfaccia mostra `Stats[Hp]/MaxHp`.
I personaggi sconfitti li ricorda solo la GUI (`AdvenureManager.fallen`), perché il backend non ha uno stato "sconfitto". Se la cura deve rianimarli serve un campo nel backend.

**Lato GUI:** la schermata è pronta. Basta implementare `backendbridge.CastleService` e assegnarlo a `backendbridge.Castle`; i pulsanti si sbloccano da soli.

## 2. Bersagli come parametro

**Perché:** `CharacterController.GetTarget` legge dal terminale e blocca il gioco con più di un avversario.

**Come:**

```go
func StartAttack(btlData *combat.BattleData, actor *entity.EntityData, abilityIdx int, targets []int) map[int][]*values.Damage
```

`targets` va passato a `CastAbility` e alla funzione dell'abilità, che oggi chiama `k.GetTarget(...)`. Gli indici si riferiscono a `GetOpponentsOf`. Il backend deve controllare numero, duplicati (`DifferentTargets`) e `CharacterForcedTargets`.
Per i nemici e per i bersagli casuali la scelta resta al backend.

**Lato GUI:** la scelta avviene già nell'ActionPanel. Oggi `backendbridge.StartAttack` sostituisce per la durata della chiamata `actor.Controller` con uno che restituisce i bersagli scelti. Con la nuova firma si elimina `targetController` e si passa `targets`.

## 3. Esperienza e ricompense

**Perché:** `KillTarget` toglie i nemici da `Opponents` senza metterli in `DeathOpponents`, quindi `EndFight` calcola la ricompensa su una lista vuota.

**Come:**

1. In `KillTarget`, aggiungere il nemico a `DeathOpponents`.
2. In `EndFight`, usare `droptable.GetReward(btlData.DeathOpponents)`.
3. Aggiungere una funzione che riceva la divisione decisa dal giocatore:

```go
func GrantXp(total uint16, shares map[*character.CharacterData]float64) error // errore se la somma supera total
```

**Lato GUI:** la distribuzione c'è già. `backendbridge.EndFight` chiede la ricompensa per i nemici sconfitti solo se quella ricevuta è vuota: dopo la correzione non farà più nulla e si potrà togliere. `backendbridge.GrantXp` oggi scrive `Xp` e chiama `LevelUp()`.

**Da decidere:** `LevelUp` usa `XpRequired < Xp`, quindi con 50/50 non si sale di livello. Se non è voluto serve `<=`. Inoltre `SetLevel` non aggiorna `XpRequired`, e il campo `xp` di `dropTable` non viene usato.

## 4. Bottino nell'inventario

**Perché:** le armi, le armature e le monete vinte si vedono ma non si possono ritirare.

**Come:** `func AddReward(adv *Adventure, r droptable.Reward) error`, gestendo l'inventario pieno (`WeaponInv` ha 10 posti, `ArmorInv` 20, con `nil` nei posti liberi).
`droptable.Item` ha campi privati: servono `Item()` e `Amount()` per mostrare "Oro ×30" invece di "Oggetti: 1".

## 5. Generazione dei nemici e giorni

**Perché:** nessuno incrementa `Inventory.Day`. Finché vale 0 ogni zona genera un Bandit di livello 1; con `Day > 0` la Pianura non genera nulla e le altre zone vanno in panic.

**Come:** completare `SpawnAdventureEnemy` per zona, restituendo un errore invece del panic, e avanzare il giorno dopo ogni esplorazione. Serve anche il passaggio a `Island = 2`.

**Lato GUI:** panic e lista vuota diventano un avviso, senza chiudere il gioco. Le zone dell'isola 2 si sbloccano da sole quando cambia `Island`.

## 6. Negozio e forgia

**Come:** prezzi, ricette e due funzioni `Buy` e `Craft`. La struttura `backendbridge.Order` elenca ciò che il giocatore può scegliere.

**Prima va corretto** `ArmorPiece.addSubStats`: ogni nuova armatura va in **panic**, perché `SubStats` è vuota e viene usata come se avesse una voce per statistica. Conviene cercare la sub con lo stesso nome e, se manca, fare `append(ap.SubStats, stat.NewStat(...))`. Bisogna decidere quali sub sono fisse e quali percentuali, quindi non l'ho corretto io.

## 7. Equipaggiamento e oggetti

**Perché:** l'inventario è di sola lettura.

**Come:** funzioni per cambiare arma e armatura e per usare una pozione. `ArmorPiece.pieceType` e `set` sono privati: servono `Type()` e `Set()` per mostrare nome e icona giusti.

## 8. Salvataggio

Non esiste. La GUI avvisa che uscendo si perde l'avventura. Servono `Save(adv)` e `Load()`; gli effetti sono funzioni e vanno ricreati, non salvati.

## Altri bug, non corretti

| Gravità | Dove | Problema |
| --- | --- | --- |
| Alta | `Fight.Attack` | Dopo un'uccisione gli indici scalano: un attacco multiplo può colpire il nemico sbagliato o uscire dalla lista. La GUI lo evita applicando i colpi dall'ultimo indice al primo; meglio risolvere gli indici in puntatori prima del ciclo |
| Media | `EntityData.AddEffect` | Tutti gli effetti ricevono id 1, quindi `RemoveEffect` può togliere quello sbagliato |
| Media | `game/armors.GetEffects` | Nessuno la chiama: i bonus dei set non si applicano (la GUI legge la tabella solo per descriverli) |
| Media | `areas.AreaId.String()` | Panic da `Ocean` in poi. La GUI usa `GetAreaInfo` |
| Media | `character.CharacterForcedTargets` | Variabile globale: va azzerata a ogni scontro. Meglio dentro `BattleData` |
| Bassa | `Knight`, berserk | +20% e poi −20% dà 96%, non 100% |
| Bassa | `GetTarget` | `differentTargets` non esclude i duplicati: il `continue` agisce sul ciclo interno |
| Bassa | `KillTarget` e altri | Scrivono sul terminale con codici colore |
