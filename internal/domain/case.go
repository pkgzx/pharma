package domain

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

var (
	ErrMissingSource       = errors.New("case needs a source")
	ErrMissingDrug         = errors.New("case needs a suspect drug")
	ErrMissingReaction     = errors.New("case needs an adverse reaction")
	ErrMissingDateReceived = errors.New("case needs the date it was received")
	ErrInvalidSeverity     = errors.New("severity is not valid")
	ErrInvalidState        = errors.New("state is not valid")
)

const (
	day                      = time.Hour * 24
	SeriousReportDeadline    = day * 7
	NonSeriousReportDeadline = day * 15
)

type Case struct {
	ID           string
	Patient      Patient
	Notifier     Notifier
	Source       string
	Drug         string
	Reaction     string
	DateReceived time.Time
	Severity     Severity
	State        State
}

// Validate comprueba los 4 datos mínimos de un caso válido (notificante,
// paciente, medicamento y reacción) y el resto de campos obligatorios.
// Devuelve todos los problemas juntos; errors.Is encuentra cada uno.
func (c Case) Validate() error {
	var errs []error

	if err := c.Notifier.Validate(); err != nil {
		errs = append(errs, fmt.Errorf("notifier: %w", err))
	}

	if err := c.Patient.Validate(); err != nil {
		errs = append(errs, fmt.Errorf("patient: %w", err))
	}

	if strings.TrimSpace(c.Drug) == "" {
		errs = append(errs, ErrMissingDrug)
	}

	if strings.TrimSpace(c.Reaction) == "" {
		errs = append(errs, ErrMissingReaction)
	}

	if strings.TrimSpace(c.Source) == "" {
		errs = append(errs, ErrMissingSource)
	}

	if c.DateReceived.IsZero() {
		errs = append(errs, ErrMissingDateReceived)
	}

	if !c.Severity.Valid() {
		errs = append(errs, ErrInvalidSeverity)
	}

	if !c.State.Valid() {
		errs = append(errs, ErrInvalidState)
	}

	return errors.Join(errs...)
}

func (c Case) RegulatoryDeadline() (time.Duration, error) {
	switch c.Severity {
	case Serious:
		return SeriousReportDeadline, nil
	case NonSerious:
		return NonSeriousReportDeadline, nil
	default:
		return 0, ErrInvalidSeverity
	}
}

// DueTime devuelve el último momento para reportar el caso: el día cero
// (DateReceived) más el plazo según la severidad.
func (c Case) DueTime() (time.Time, error) {
	if c.DateReceived.IsZero() {
		return time.Time{}, ErrMissingDateReceived
	}

	window, err := c.RegulatoryDeadline()
	if err != nil {
		return time.Time{}, err
	}

	return c.DateReceived.Add(window), nil
}
