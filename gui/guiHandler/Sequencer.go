package guihandler

import "math"

// Sequencer esegue azioni una dopo l'altra, ciascuna dopo un ritardo espresso in tick.
// Serve a distribuire nel tempo operazioni che altrimenti avverrebbero nello stesso frame.
type Sequencer struct {
	steps []step
}
type step struct {
	delay float64
	f     func()
}

// Add accoda un'azione: il ritardo parte quando termina quella precedente
func (s *Sequencer) Add(delay float64, f func()) {
	s.steps = append(s.steps, step{delay, f})
}

func (s *Sequencer) Busy() bool {
	return len(s.steps) > 0
}

// Update fa avanzare il tempo; al massimo un'azione per chiamata
func (s *Sequencer) Update(ticks float64) {
	if len(s.steps) == 0 {
		return
	}
	s.steps[0].delay -= ticks
	if s.steps[0].delay <= 0 {
		f := s.steps[0].f
		//Rimuovo prima di eseguire, perché f può accodare altre azioni
		s.steps = s.steps[1:]
		f()
	}
}

// Approach avvicina v a target di una frazione, per movimenti morbidi
func Approach(v, target, rate float64) float64 {
	v += (target - v) * rate
	if math.Abs(target-v) < 0.002 {
		return target
	}
	return v
}

// EaseOut parte veloce e rallenta (t tra 0 e 1)
func EaseOut(t float64) float64 {
	t = min(max(t, 0), 1)
	return 1 - (1-t)*(1-t)*(1-t)
}
