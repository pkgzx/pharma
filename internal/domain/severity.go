package domain

type Severity string

const (
	Serious    Severity = "serious"
	NonSerious Severity = "non_serious"
	Unknown    Severity = "unknown"
)

// Valid indica si la severidad es una de las definidas.
func (s Severity) Valid() bool {
	switch s {
	case Serious, NonSerious, Unknown:
		return true
	}
	return false
}
