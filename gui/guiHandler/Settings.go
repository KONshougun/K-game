package guihandler

// Settings raccoglie le preferenze dell'interfaccia, valide per la sessione in corso
type Settings struct {
	AnimationSpeed float64 //1 = normale
	Tooltips       bool
	QuickTarget    bool //con un solo avversario salta la scelta del bersaglio
	ShowFps        bool
}

var Prefs = Settings{
	AnimationSpeed: 1,
	Tooltips:       true,
}
