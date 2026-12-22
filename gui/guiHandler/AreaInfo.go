package guihandler

import (
	"image/color"

	"github.com/KONshougun/K-game/game/areas"
)

// AreaInfo contiene solo dati di presentazione: le regole della zona restano in model/area
type AreaInfo struct {
	Asset       string //nome del file in asset/background/area
	Name        string
	Description string
	Island      int
	Sky, Ground color.NRGBA //colori del segnaposto finché manca lo sfondo
}

var areasInfo = [areas.AreasCount]AreaInfo{
	areas.Castle: {"Castle", "Castello", "Un rifugio sicuro tra le mura: qui si riposa, si commercia e si forgia.", 1,
		color.NRGBA{84, 74, 96, 255}, color.NRGBA{92, 80, 70, 255}},
	areas.Plains: {"Plains", "Pianura", "Campi aperti a perdita d'occhio. I viaggiatori sono spesso presi di mira.", 1,
		color.NRGBA{110, 160, 210, 255}, color.NRGBA{120, 135, 70, 255}},
	areas.Woods: {"Woods", "Bosco", "Alberi fitti e poca luce: si sente più di quanto si veda.", 1,
		color.NRGBA{60, 95, 90, 255}, color.NRGBA{45, 75, 45, 255}},
	areas.Graveyard: {"Graveyard", "Cimitero", "Lapidi consumate e nebbia bassa. Non tutti qui riposano.", 1,
		color.NRGBA{60, 62, 90, 255}, color.NRGBA{66, 70, 74, 255}},
	areas.Beach: {"Beach", "Spiaggia", "Sabbia, relitti e scogli alla fine dell'isola.", 1,
		color.NRGBA{120, 180, 205, 255}, color.NRGBA{190, 165, 110, 255}},
	areas.Ocean: {"Ocean", "Oceano", "Acque profonde, dove ogni movimento costa più fatica.", 1,
		color.NRGBA{70, 120, 165, 255}, color.NRGBA{25, 70, 110, 255}},

	areas.COSTA: {"Coast", "Costa", "Il primo approdo della seconda isola.", 2,
		color.NRGBA{140, 180, 200, 255}, color.NRGBA{180, 160, 120, 255}},
	areas.MIRAGEIA: {"Mirageia", "Mirageia", "Una città che da lontano sembra sempre un po' più vicina.", 2,
		color.NRGBA{200, 160, 130, 255}, color.NRGBA{170, 130, 90, 255}},
	areas.DESERTO_SUSSURRI: {"Whispering_Desert", "Deserto dei Sussurri", "Il vento tra le dune ha una voce.", 2,
		color.NRGBA{215, 175, 120, 255}, color.NRGBA{190, 140, 80, 255}},
	areas.VULCANO: {"Volcano", "Vulcano", "Roccia nera e calore insopportabile.", 2,
		color.NRGBA{80, 35, 35, 255}, color.NRGBA{110, 45, 30, 255}},
	areas.CATENA_SBBIA_INCENDIARA: {"Burning_Sands", "Catena della Sabbia Incendiaria", "Montagne di sabbia rovente, al confine dell'isola.", 2,
		color.NRGBA{190, 90, 50, 255}, color.NRGBA{150, 75, 40, 255}},
}

// GetAreaInfo sostituisce AreaId.String(), che copre solo le prime cinque zone
func GetAreaInfo(id areas.AreaId) AreaInfo {
	if id < 0 || id >= areas.AreasCount {
		return AreaInfo{Asset: "Unknown", Name: "Zona sconosciuta"}
	}
	return areasInfo[id]
}

// AreasOf restituisce le zone di un'isola nell'ordine del backend
func AreasOf(island int) []areas.AreaId {
	ids := make([]areas.AreaId, 0, areas.AreasCount)
	for id := range areas.AreasCount {
		if areasInfo[id].Island == island {
			ids = append(ids, id)
		}
	}
	return ids
}

func IslandsCount() int {
	count := 0
	for _, info := range areasInfo {
		count = max(count, info.Island)
	}
	return count
}
