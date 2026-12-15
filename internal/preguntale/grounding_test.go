package preguntale

import (
	"slices"
	"testing"
)

func TestUnverifiedAcceptsWhatTheToolsSaidAndHowPeopleRoundIt(t *testing.T) {
	e := &Evidence{}
	e.AddJSON(map[string]any{"total_pesos": 45231.5, "cobros": 312, "cambio_porcentaje": 12.34})
	e.AddText("2026-12-15")
	for _, ok := range []string{
		"Vendiste $45,231.50 en 312 cobros.",
		"Unos 45 mil pesos, 12.3% más.",
		"Subió 12% hasta el 15 de diciembre de 2026.",
		"Vendiste $45,232.",
	} {
		if got := e.Unverified(ok); len(got) != 0 {
			t.Errorf("%q: flagged %v", ok, got)
		}
	}
	for answer, want := range map[string][]string{
		"Vendiste $51,000 en 300 cobros.": {"51,000", "300"},
		"Unos 60 mil pesos.":              {"60 mil"},
	} {
		if got := e.Unverified(answer); !slices.Equal(got, want) {
			t.Errorf("%q: flagged %v, want %v", answer, got, want)
		}
	}
}

func TestLeaks(t *testing.T) {
	if got := Leaks(`{"a":"pref_1"}`, []string{"pref_1", "pref_2", ""}); !slices.Equal(got, []string{"pref_1"}) {
		t.Errorf("leaks = %v", got)
	}
}

func TestArithmeticNeedsNumbersFromTheTools(t *testing.T) {
	e := &Evidence{}
	e.AddJSON(map[string]any{"total_pesos": 250})
	if _, err := runTool(t.Context(), Business{}, "calcular", []byte(`{"expresion":"1500 * 3"}`), e); err == nil {
		t.Fatal("arithmetic on an invented 1500 was accepted")
	}
	out, err := runTool(t.Context(), Business{}, "calcular", []byte(`{"expresion":"250 * 3 / 100"}`), e)
	if err != nil || out.(map[string]any)["resultado"] != 7.5 {
		t.Fatalf("got %v, %v", out, err)
	}
}
