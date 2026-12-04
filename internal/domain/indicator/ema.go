package indicator

type EMA struct {
	SmoothingFactor float64 // α
	DecayRate       float64 // β
}
