package values

type HealType byte

const (
	Heal HealType = iota
	Shield
)

type VitalRecovery struct {
	Amount float64
	Type   HealType
	Source SourceType
}

func NewHeal(amount float64, t HealType, s SourceType) *VitalRecovery {
	return &VitalRecovery{
		Amount: amount,
		Type:   t,
		Source: s,
	}
}