# Asset

I percorsi sono quelli che il gioco cerca davvero. Basta mettere il file al suo posto: non serve modificare il codice.
Se un file manca, il gioco disegna un segnaposto e lo segnala una volta sola nel terminale.

- Formato: PNG, con trasparenza dove serve.
- Nei nomi gli spazi diventano `_` (per esempio `Lupo_Mannaro`). Maiuscole e minuscole contano su Linux e macOS.
- Le misure sono consigliate: le immagini vengono adattate al riquadro.

## Entità: `entity/<Character|Enemy>/<Nome>/`

| File | Misure consigliate | Uso |
| --- | --- | --- |
| `<Nome>_Avatar.png` | circa 220×450, sfondo trasparente | figura intera: scelta personaggi, inventario, battaglia se manca `Idle` |
| `<Nome>_Icon.png` | quadrata, da 128 px | pannelli e carte |
| `<Nome>_Ability_1.png` … `_4.png` | quadrate, da 128 px | abilità |
| `<Nome>_Idle.png` | griglia 4×2 | attesa, in ciclo |
| `<Nome>_Attack.png` | griglia 4×2 | attacco: il colpo arriva al **5° fotogramma** |
| `<Nome>_Defense.png` | griglia 4×2 | colpo subito o schivato |
| `<Nome>_Death.png` | griglia 4×2 | sconfitta; l'ultimo fotogramma resta visibile |

Spritesheet: 8 fotogrammi uguali, letti da sinistra a destra e dall'alto in basso, sfondo trasparente.
Quelli del Knight (2000×1116, fotogrammi 500×558, rivolti a destra) sono il riferimento.
I piedi vengono allineati da soli in ogni fotogramma.

Da sistemare:

- `Bandit_Avatar.png` e `Bandit_Icon.png` sono lo stesso file, con sfondo opaco: in battaglia il Bandit appare in una cornice.
- Le cartelle `avatar/` e `icon/` contengono ritratti numerati (`02_Hunter_Avatar.png`, …) che il gioco non legge.
  Per usarli vanno copiati nella cartella del personaggio, senza il numero.

## Sfondi: `background/`

- `area/`: `Castle`, `Plains`, `Woods`, `Graveyard`, `Beach`, `Ocean`, `Coast`, `Mirageia`, `Whispering_Desert`, `Volcano`, `Burning_Sands`. Misure 1536×1024 o 16:9; il terreno deve occupare la metà bassa.
- `ui/`: `Menu_Background`, `Action_Background`.

## Oggetti: `item/`

`Gold`, `PellicciaLupo`, `Scaglie`, `Ossa`, `PozioniCuraPiccole`, `PozioniCuraMedie`, `PozioniCuraGrandi`, `PozioniXp`.
Oggetti unici in `item/unique/`: `Lampada_del_djinn`, `Cuore_del_mare`. Quadrate, da 128 px.

## Equipaggiamento: `equipment/`

- Armi: `weapon/<Sword|Bow|Axe|Catalyst>/<Std|Scaglie|Ossa|Luna_insanguinata>.png`
- Armature: `armor/<Set>/<Elmo|Corpetto|Guanti|Gambali|Stivali>.png`

## Interfaccia: `ui/`

- `component/button/`: `button-normal`, `button-hover`, `button-pressed`, `button-locked`. Senza questi file i pulsanti sono disegnati dal codice.
  `button-up` e `button-down` non sono più usati.
- `icon/heal.png`: cura al castello.
- `font/NotoSerif.ttf`: obbligatorio, è l'unico file senza segnaposto.
