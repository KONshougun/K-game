package stat

import (
	"strconv"
	"strings"

	"github.com/KONshougun/K-game/game/comm"
)

type StatKind byte

const (
	Flat StatKind = iota
	Percent
)

type Stat struct {
	Name  StatName
	Kind  StatKind
	Value float64
}
type Stats [StatCount]float64

func NewStat(sName StatName, kind StatKind, value float64) Stat {
	return Stat{
		Name:  sName,
		Kind:  kind,
		Value: value,
	}
}

func (stats Stats) String() string {
	var str strings.Builder
	for i := range StatCount {
		str.WriteString(comm.Yellow.Write(StatName.String(i)))
		str.WriteString(" : ")
		str.WriteString(strconv.FormatFloat(stats[i], 'f', -1, 32))
		str.WriteString("\n")
	}
	return str.String()
}

/*
func (stats Stats) Len() uint8 {
	var count uint8 = 0
	for _, s := range stats {
		if s.Value != 0 {
			count++
		}
	}
	return count
}
*/
/*
func (stats Stats) ForEach(f func(StatName, float64)) {
	for i, s := range stats {
		if s.Value != 0 {
			f(StatName(i), s.Value)
		}
	}
}
*/
