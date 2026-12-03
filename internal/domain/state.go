package domain

import "slices"

type State string

const (
	Received   State = "received"
	Validated  State = "validated"
	Classified State = "classified"
	InReview   State = "in_review"
	Approved   State = "approved"
	Rejected   State = "rejected"
	Sent       State = "sent"
	Confirmed  State = "confirmed"
	Scalated   State = "scalated"
	Failed     State = "failed"
)

// Received   → Validated, Failed
// Validated  → Classified, Failed
// Classified → InReview, Failed
// InReview   → Approved, Rejected, Scalated
// Approved   → Sent
// Sent       → Confirmed, Failed
// Scalated   → Approved, Rejected     (¿puede volver a revisión?)
// Rejected, Confirmed, Failed → (finales)

var transitionsState = map[State][]State{
	Received:   {Validated, Failed},
	Validated:  {Classified, Failed},
	Classified: {InReview, Failed},
	InReview:   {Approved, Rejected, Scalated},
	Approved:   {Sent, Failed},
	Sent:       {Confirmed, Failed},
	Scalated:   {Approved, Rejected},
	Rejected:   {},
	Confirmed:  {},
	Failed:     {},
}

// Valid indica si el estado es uno de los definidos.
func (s State) Valid() bool {
	switch s {
	case Received, Validated, Classified, InReview, Approved,
		Rejected, Sent, Confirmed, Scalated, Failed:
		return true
	}
	return false
}

func (s State) CanTransitionTo(target State) bool {
	return slices.Contains(transitionsState[s], target)
}
