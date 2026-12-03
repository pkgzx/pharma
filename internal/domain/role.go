package domain

type NotifierRole string

const (
	RoleDoctor         NotifierRole = "doctor"
	RolePatient        NotifierRole = "patient"
	RolePharmaceutical NotifierRole = "pharmacautical"
)

// Valid indica si el rol es uno de los definidos (Go no impide NotifierRole("x")).
func (r NotifierRole) Valid() bool {
	switch r {
	case RoleDoctor, RolePatient, RolePharmaceutical:
		return true
	}
	return false
}
