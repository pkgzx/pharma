package domain

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPatientValidate(t *testing.T) {
	tests := []struct {
		name    string
		patient Patient
		wantErr error
	}{
		// positivos
		{"con iniciales, edad y sexo es valido", Patient{Initials: "AB", Age: 54, Gender: "F"}, nil},
		{"basta el sexo para ser identificable", Patient{Gender: "F"}, nil},
		{"basta la edad para ser identificable", Patient{Age: 54}, nil},
		{"basta con las iniciales para ser identificable", Patient{Initials: "AB"}, nil},

		// frontera
		{"edad 1 es valida", Patient{Age: 1}, nil},
		{"edad 0 con otro dato es valida (recien nacido)", Patient{Initials: "AB", Age: 0}, nil},
		{"edad 120 es la maxima valida", Patient{Age: 120}, nil},
		{"edad 121 supera el maximo", Patient{Age: 121}, ErrInvalidAge},

		// negativos
		{"sin ningun dato no es identificable", Patient{}, ErrPatientNotIdentifiable},
		{"edad negativa es invalida", Patient{Initials: "AB", Age: -1}, ErrInvalidAge},

		// destructivos
		{"iniciales y sexo solo con espacios cuentan como vacios", Patient{Initials: "  ", Gender: " "}, ErrPatientNotIdentifiable},
		{"edad enorme es invalida", Patient{Initials: "AB", Age: 1 << 30}, ErrInvalidAge},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.patient.Validate()

			if tc.wantErr == nil {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, tc.wantErr)
		})
	}
}
