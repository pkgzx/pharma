package domain

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// allStates lista todos los estados definidos. Si agregas uno nuevo y no lo
// pones aqui, TestTransitions_TodoEstadoTieneSuFila no lo va a detectar:
// mantenlo al dia junto a las constantes.
var allStates = []State{
	Received, Validated, Classified, InReview, Approved,
	Rejected, Sent, Confirmed, Scalated, Failed,
}

func TestStateCanTransitionTo(t *testing.T) {
	tests := []struct {
		name string
		from State
		to   State
		want bool
	}{
		// positivos: el camino feliz completo
		{"recibido pasa a validado", Received, Validated, true},
		{"validado pasa a clasificado", Validated, Classified, true},
		{"clasificado pasa a en revision", Classified, InReview, true},
		{"en revision pasa a aprobado", InReview, Approved, true},
		{"aprobado pasa a enviado", Approved, Sent, true},
		{"enviado pasa a confirmado", Sent, Confirmed, true},

		// positivos: otras ramas
		{"en revision puede rechazarse", InReview, Rejected, true},
		{"en revision puede escalarse por plazo vencido", InReview, Scalated, true},
		{"un escalado puede aprobarse", Scalated, Approved, true},
		{"un escalado puede rechazarse", Scalated, Rejected, true},
		{"un caso recibido puede fallar", Received, Failed, true},
		{"un envio puede fallar (rechazo del regulador)", Sent, Failed, true},

		// negativos: saltarse etapas
		{"no se puede enviar un caso recien recibido", Received, Sent, false},
		{"no se puede confirmar sin haber enviado", Approved, Confirmed, false},
		{"no se puede revisar sin clasificar", Validated, InReview, false},

		// negativos: ir hacia atras
		{"un enviado no vuelve a recibido", Sent, Received, false},
		{"un aprobado no vuelve a en revision", Approved, InReview, false},

		// frontera: quedarse igual no es una transicion
		{"recibido no pasa a recibido", Received, Received, false},
		{"en revision no pasa a en revision", InReview, InReview, false},

		// destructivos: estados finales y estados inventados
		{"un confirmado es final", Confirmed, Received, false},
		{"un rechazado es final", Rejected, Approved, false},
		{"un fallido es final", Failed, Received, false},
		{"un estado inventado no sale a ningun lado", State("volando"), Validated, false},
		{"no se puede ir a un estado inventado", Received, State("volando"), false},
		{"el estado vacio no sale a ningun lado", State(""), Validated, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, tc.from.CanTransitionTo(tc.to))
		})
	}
}

func TestTransitions_TodoEstadoTieneSuFila(t *testing.T) {
	for _, s := range allStates {
		_, ok := transitionsState[s]
		require.True(t, ok, "el estado %q no tiene fila en la tabla de transiciones", s)
	}
	require.Len(t, transitionsState, len(allStates), "la tabla tiene filas de estados no definidos")
}

func TestTransitions_TodoDestinoEsUnEstadoValido(t *testing.T) {
	for from, targets := range transitionsState {
		for _, to := range targets {
			require.True(t, to.Valid(), "%q apunta a un estado invalido: %q", from, to)
		}
	}
}

func TestTransitions_LosEstadosFinalesNoTienenSalida(t *testing.T) {
	for _, final := range []State{Rejected, Confirmed, Failed} {
		require.Empty(t, transitionsState[final], "el estado final %q tiene salidas", final)
	}
}
