package values

type EnergyType byte

const (
	St EnergyType = iota
	Mp
)

type Energy struct {
	Amount float64
	Type   EnergyType
	Source SourceType
}

func NewEnergy(amount float64, t EnergyType, s SourceType) *Energy {
	return &Energy{
		Amount: amount,
		Type:   t,
		Source: s,
	}
}
