package domain

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSeverityValid(t *testing.T) {
	tests := []struct {
		name  string
		value Severity
		want  bool
	}{
		{"serious es valida", Serious, true},
		{"non_serious es valida", NonSerious, true},
		{"unknown es valida", Unknown, true},
		{"vacia no es valida", Severity(""), false},
		{"un valor inventado no es valido", Severity("volando"), false},
		{"distingue mayusculas de minusculas", Severity("SERIOUS"), false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, tc.value.Valid())
		})
	}
}

func TestNotifierRoleValid(t *testing.T) {
	tests := []struct {
		name  string
		value NotifierRole
		want  bool
	}{
		{"doctor es valido", RoleDoctor, true},
		{"patient es valido", RolePatient, true},
		{"farmaceutico es valido", RolePharmaceutical, true},
		{"vacio no es valido", NotifierRole(""), false},
		{"un valor inventado no es valido", NotifierRole("volando"), false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, tc.value.Valid())
		})
	}
}

func TestStateValid(t *testing.T) {
	for _, s := range allStates {
		t.Run("el estado "+string(s)+" es valido", func(t *testing.T) {
			require.True(t, s.Valid())
		})
	}

	for _, s := range []State{"", "volando", "RECEIVED"} {
		t.Run("el estado "+string(s)+" no es valido", func(t *testing.T) {
			require.False(t, s.Valid())
		})
	}
}
