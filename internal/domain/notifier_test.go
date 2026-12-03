package domain

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNotifierValidate(t *testing.T) {
	tests := []struct {
		name     string
		notifier Notifier
		wantErrs []error // vacío = valido
	}{
		// positivos
		{"con nombre, contacto y rol es valido", Notifier{Name: "Dra. Ruiz", Contact: "r@x.com", Role: RoleDoctor}, nil},
		{"basta el nombre para poder identificarlo", Notifier{Name: "Dra. Ruiz", Role: RoleDoctor}, nil},
		{"basta el contacto para poder localizarlo", Notifier{Contact: "r@x.com", Role: RolePatient}, nil},
		{"un farmaceutico es un rol permitido", Notifier{Name: "Ana", Role: RolePharmaceutical}, nil},

		// negativos
		{"sin nombre ni contacto no se puede localizar", Notifier{Role: RoleDoctor},
			[]error{ErrNotifierNotIdentifiable}},
		{"un rol inventado es invalido", Notifier{Name: "Ana", Role: "volando"},
			[]error{ErrInvalidNotifierRole}},
		{"sin rol es invalido", Notifier{Name: "Ana"}, []error{ErrInvalidNotifierRole}},

		// destructivos
		{"nombre y contacto solo con espacios cuentan como vacios", Notifier{Name: "  ", Contact: "\t", Role: RoleDoctor},
			[]error{ErrNotifierNotIdentifiable}},
		{"todo vacio reporta ambos problemas", Notifier{},
			[]error{ErrNotifierNotIdentifiable, ErrInvalidNotifierRole}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.notifier.Validate()

			if len(tc.wantErrs) == 0 {
				require.NoError(t, err)
				return
			}
			for _, want := range tc.wantErrs {
				require.ErrorIs(t, err, want)
			}
		})
	}
}
