package board

// PowerInput is what a board can be powered from as it is built: the battery
// holders on it and whether a solar panel can be wired to it directly.
//
// It is the frame a person fills in, not the filling. Board.Battery is one
// typical pack; this says what the board will take, so a SenseCAP Solar is
// offered four 18650 slots to fill and a Heltec V3 is not offered a panel its
// charger has no input for. Nil where nobody has checked the board's own
// documentation, which is said rather than guessed.
type PowerInput struct {
	// Slots is how many cells the board's holders take.
	Slots int
	// Holder is what goes in a slot, as the vendor names it.
	Holder string
	// Parallel is how the slots are wired: parallel cells add capacity at one
	// cell's voltage, series cells add voltage.
	Parallel bool
	// Solar is a panel input on the board itself, through its own charger.
	Solar bool
	// SolarMaxV is the most that input takes.
	SolarMaxV float64
}

// MPPTEfficiency is an added MPPT controller's charge efficiency, the figure
// energy.Panel's own documentation gives for one.
const MPPTEfficiency = 0.95
