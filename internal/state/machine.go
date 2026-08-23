package state

type Machine struct{ Closed, Open, HalfOpen string }

func Default() Machine {
	return Machine{Closed: "closed", Open: "open", HalfOpen: "half_open"}
}

func (m Machine) CanTransition(from, to string) bool {
	switch from {
	case m.Closed:
		return to == m.Open
	case m.Open:
		return to == m.HalfOpen
	case m.HalfOpen:
		return to == m.Closed || to == m.Open
	default:
		return false
	}
}
