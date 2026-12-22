package armor

type ArmorSet byte

const (
	Ferro ArmorSet = iota
	Lupo
	Ossa
	Scaglie
	Ketos
	Fenice

	SetCount
)

func (a ArmorSet) String() string {
	return [...]string{
		"Ferro",
		"Pelliccia di lupo",
		"Ossa",
		"Scaglie",
		"Armatura di Ketos",
		"Armatura della Fenice",
	}[a]
}
