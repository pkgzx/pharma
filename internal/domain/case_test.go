package domain

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// loadCase lee un caso de ejemplo desde testdata/.
func loadCase(t *testing.T, name string) Case {
	t.Helper()

	data, err := os.ReadFile(filepath.Join("testdata", name))
	require.NoError(t, err)

	var c Case
	require.NoError(t, json.Unmarshal(data, &c))

	return c
}

func TestCaseValidate_ArchivosDeEjemplo(t *testing.T) {
	tests := []struct {
		name     string
		file     string
		wantErrs []error // vacío = el caso debe ser válido
	}{
		// positivos
		{"caso grave con los 4 datos minimos es valido", "grave.json", nil},
		{"caso no grave notificado por el propio paciente es valido", "no_grave.json", nil},
		{"un paciente con un solo dato (sexo) es identificable", "solo_sexo.json", nil},
		{"severidad desconocida es un valor permitido", "severidad_desconocida.json", nil},
		{"el duplicado, visto solo, es un caso valido", "duplicado.json", nil},

		// frontera
		{"edad 120 es el limite valido", "edad_limite_120.json", nil},
		{"recibido a fin de anio sigue siendo valido", "cruce_fin_de_anio.json", nil},

		// negativos
		{"sin notificante no es un caso valido", "sin_notificante.json",
			[]error{ErrNotifierNotIdentifiable, ErrInvalidNotifierRole}},
		{"sin datos del paciente no es un caso valido", "sin_paciente.json",
			[]error{ErrPatientNotIdentifiable}},
		{"edad 130 supera el maximo", "edad_invalida.json", []error{ErrInvalidAge}},
		{"edad negativa no es valida", "edad_negativa.json", []error{ErrInvalidAge}},
		{"incompleto reporta todo lo que falta a la vez", "incompleto.json",
			[]error{ErrMissingDrug, ErrMissingReaction, ErrNotifierNotIdentifiable}},

		// destructivos
		{"enums inventados se rechazan", "enums_invalidos.json",
			[]error{ErrInvalidSeverity, ErrInvalidState, ErrInvalidNotifierRole}},
		{"campos nulos equivalen a campos vacios", "campos_nulos.json",
			[]error{
				ErrNotifierNotIdentifiable, ErrPatientNotIdentifiable, ErrMissingDrug,
				ErrMissingReaction, ErrMissingSource, ErrMissingDateReceived,
				ErrInvalidSeverity, ErrInvalidState,
			}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := loadCase(t, tc.file).Validate()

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

func TestCaseValidate_CadaCampoObligatorioPorSeparado(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(c *Case)
		wantErr error
	}{
		{"sin medicamento no es valido", func(c *Case) { c.Drug = "" }, ErrMissingDrug},
		{"medicamento solo con espacios cuenta como vacio", func(c *Case) { c.Drug = "   " }, ErrMissingDrug},
		{"sin reaccion no es valido", func(c *Case) { c.Reaction = "" }, ErrMissingReaction},
		{"sin fuente no es valido", func(c *Case) { c.Source = "" }, ErrMissingSource},
		{"sin fecha de recepcion no es valido", func(c *Case) { c.DateReceived = time.Time{} }, ErrMissingDateReceived},
		{"severidad vacia no es valida", func(c *Case) { c.Severity = "" }, ErrInvalidSeverity},
		{"estado vacio no es valido", func(c *Case) { c.State = "" }, ErrInvalidState},
		{"notificante sin contacto ni nombre", func(c *Case) { c.Notifier.Name, c.Notifier.Contact = "", "" }, ErrNotifierNotIdentifiable},
		{"paciente con edad fuera de rango", func(c *Case) { c.Patient.Age = 121 }, ErrInvalidAge},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c := loadCase(t, "grave.json")
			tc.mutate(&c)

			require.ErrorIs(t, c.Validate(), tc.wantErr)
		})
	}
}

func TestCaseValidate_FechaDeRecepcionAhoraEsValida(t *testing.T) {
	c := loadCase(t, "grave.json")
	c.DateReceived = time.Now()

	require.NoError(t, c.Validate())
}

func TestCaseValidate_StringsGigantesNoRompenNada(t *testing.T) {
	c := loadCase(t, "grave.json")
	c.Drug = strings.Repeat("x", 1<<20) // 1 MiB
	c.Reaction = strings.Repeat("y", 1<<20)

	// El dominio todavia no limita longitudes: lo importante es que no entre en panico.
	require.NotPanics(t, func() { _ = c.Validate() })
	require.NoError(t, c.Validate())
}

func TestCase_JSONMalformado_NoSePuedeDecodificar(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("testdata", "json_malformado.json"))
	require.NoError(t, err)

	var c Case
	require.Error(t, json.Unmarshal(data, &c))
}

func TestCaseRegulatoryDeadline(t *testing.T) {
	tests := []struct {
		name     string
		severity Severity
		want     time.Duration
		wantErr  error
	}{
		{"un caso grave tiene 7 dias (valor de practica)", Serious, 7 * 24 * time.Hour, nil},
		{"un caso no grave tiene 15 dias (valor de practica)", NonSerious, 15 * 24 * time.Hour, nil},
		{"sin severidad determinada no hay plazo", Unknown, 0, ErrInvalidSeverity},
		{"una severidad inventada no tiene plazo", Severity("volando"), 0, ErrInvalidSeverity},
		{"una severidad vacia no tiene plazo", Severity(""), 0, ErrInvalidSeverity},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Case{Severity: tc.severity}.RegulatoryDeadline()

			if tc.wantErr != nil {
				require.ErrorIs(t, err, tc.wantErr)
			} else {
				require.NoError(t, err)
			}
			require.Equal(t, tc.want, got)
		})
	}
}

func TestCaseDueTime(t *testing.T) {
	utc := func(y int, m time.Month, d, h, min int) time.Time {
		return time.Date(y, m, d, h, min, 0, 0, time.UTC)
	}

	tests := []struct {
		name    string
		file    string
		want    time.Time
		wantErr error
	}{
		{"grave recibido el 1 dic vence el 8 dic", "grave.json", utc(2026, time.December, 8, 9, 0), nil},
		{"no grave recibido el 2 dic vence el 17 dic", "no_grave.json", utc(2026, time.December, 17, 14, 30), nil},
		{"el plazo cruza el fin de anio", "cruce_fin_de_anio.json", utc(2027, time.January, 4, 9, 0), nil},
		{"sin severidad determinada no hay fecha limite", "severidad_desconocida.json", time.Time{}, ErrInvalidSeverity},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := loadCase(t, tc.file).DueTime()

			if tc.wantErr != nil {
				require.ErrorIs(t, err, tc.wantErr)
			} else {
				require.NoError(t, err)
			}
			require.True(t, tc.want.Equal(got), "esperaba %v y obtuve %v", tc.want, got)
		})
	}
}

func TestCaseDueTime_SinFechaDeRecepcion_NoCalculaFecha(t *testing.T) {
	c := loadCase(t, "grave.json")
	c.DateReceived = time.Time{}

	got, err := c.DueTime()

	require.ErrorIs(t, err, ErrMissingDateReceived)
	require.True(t, got.IsZero())
}
