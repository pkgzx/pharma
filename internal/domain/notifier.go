package domain

import (
	"errors"
	"strings"
)

var (
	ErrNotifierNotIdentifiable = errors.New("notifier needs at least a name or a contact")
	ErrInvalidNotifierRole     = errors.New("notifier role is not valid")
)

type Notifier struct {
	Name    string
	Contact string
	Role    NotifierRole
}

// Validate comprueba que el notificante sea contactable (nombre o contacto)
// y que su rol sea uno de los permitidos. Devuelve todos los problemas juntos.
func (n Notifier) Validate() error {
	var errs []error

	if strings.TrimSpace(n.Name) == "" && strings.TrimSpace(n.Contact) == "" {
		errs = append(errs, ErrNotifierNotIdentifiable)
	}

	if !n.Role.Valid() {
		errs = append(errs, ErrInvalidNotifierRole)
	}

	return errors.Join(errs...)
}
