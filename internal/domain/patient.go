package domain

import (
	"errors"
	"fmt"
	"strings"
)

const (
	MaxAge = 120
)

var (
	ErrInvalidAge             = errors.New("Age out of range")
	ErrPatientNotIdentifiable = errors.New("Patient needs at least age, gender or initial")
)

type Patient struct {
	Initials string
	Age      int
	Gender   string
}

func (p Patient) Validate() error {
	if p.Age < 0 || p.Age > MaxAge {
		return fmt.Errorf("%w: %d", ErrInvalidAge, p.Age)
	}

	if strings.TrimSpace(p.Initials) == "" && strings.TrimSpace(p.Gender) == "" && p.Age == 0 {
		return ErrPatientNotIdentifiable
	}

	return nil
}
