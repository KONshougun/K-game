package areas

type AreaId int16

const (
	/*
		ASSEGNO UN NUMERO A OGNI LUOGO
		SONO PRESENTI ANCHE Impostazioni E INVENTARIO PERCHE'
		FANNO PARTE DELLE AZIONI ESEGUIBILI
		(CONST > VARIABILI ASSEGNABILI A MANO)
		IMP = -1  INV = 0
		QUEST = 6
		ISOLA SUCCESSIVA = 7
	*/

	//	Quest
	//	NextIsland AreaId = 7

	//PRIMA ISOLA
	Castle AreaId = iota
	Plains
	Woods
	Graveyard
	Beach
	Ocean

	//SECONDA ISOLA
	COSTA
	MIRAGEIA
	DESERTO_SUSSURRI
	VULCANO
	CATENA_SBBIA_INCENDIARA

	AreasCount
)

func (i AreaId) String() string {
	return [...]string{
		"Castle",
		"Plains",
		"Woods",
		"Graveyard",
		"Beach",
	}[i]
}
