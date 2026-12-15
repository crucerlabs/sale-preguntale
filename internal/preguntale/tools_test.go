package preguntale_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"modulo/internal/preguntale"
	"modulo/kit/saletest"
	"modulo/migrations"
)

var (
	caja  = uuid.MustParse("00000000-0000-0000-0000-00000000ca1a")
	mesa  = uuid.MustParse("00000000-0000-0000-0000-0000000000e5")
	today = time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
)

type seed struct {
	db      *pgxpool.Pool
	install uuid.UUID
}

func newSeed(t *testing.T) seed {
	return seed{db: saletest.DB(t, migrations.FS), install: uuid.New()}
}

// pay stores a payment at a UTC instant.
func (s seed) pay(t *testing.T, at string, cents int64, point uuid.UUID, pointName, payer string) {
	t.Helper()
	when, err := time.Parse(time.RFC3339, at)
	if err != nil {
		t.Fatal(err)
	}
	var pid any
	if point != uuid.Nil {
		pid = point
	}
	if _, err := s.db.Exec(t.Context(), `
		INSERT INTO payments (payment_id, install_id, amount_cents, point_id, point_name, payer_ref, paid_at)
		VALUES (gen_random_uuid(), $1, $2, $3, $4, $5, $6)`, s.install, cents, pid, pointName, payer, when); err != nil {
		t.Fatal(err)
	}
}

func (s seed) run(t *testing.T, tool string, input any) map[string]any {
	t.Helper()
	raw, _ := json.Marshal(input)
	out, err := preguntale.NewBusiness(s.db, s.install, today).Run(t.Context(), tool, raw)
	if err != nil {
		t.Fatalf("%s: %v", tool, err)
	}
	b, _ := json.Marshal(out)
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func rows(m map[string]any) map[string]map[string]any {
	out := map[string]map[string]any{}
	for _, r := range m["filas"].([]any) {
		row := r.(map[string]any)
		out[row["grupo"].(string)] = row
	}
	return out
}

func TestSalesGroupByMexicoCityTime(t *testing.T) {
	s := newSeed(t)
	// Tuesday 1 Dec 2026, 14:30 and 21:00 in Mexico City (UTC-6).
	s.pay(t, "2026-12-01T20:30:00Z", 10000, caja, "Caja", "")
	s.pay(t, "2026-12-02T03:00:00Z", 10000, caja, "Caja", "")
	// Sunday 6 Dec.
	s.pay(t, "2026-12-06T19:00:00Z", 50000, mesa, "Mesa 1", "")

	days := rows(s.run(t, "ventas", map[string]string{"desde": "2026-12-01", "hasta": "2026-12-07", "agrupar": "dia_semana"}))
	if got := days["martes"]; got["total_pesos"] != 200.0 || got["cobros"] != 2.0 || got["dias_con_ventas"] != 1.0 {
		t.Errorf("martes = %v", got)
	}
	if got := days["domingo"]["promedio_por_dia_pesos"]; got != 500.0 {
		t.Errorf("domingo promedio = %v", got)
	}
	hours := rows(s.run(t, "ventas", map[string]string{"desde": "2026-12-01", "hasta": "2026-12-01", "agrupar": "hora"}))
	if len(hours) != 2 || hours["14:00"] == nil || hours["21:00"] == nil {
		t.Errorf("hours of 1 Dec = %v", hours)
	}
}

func TestSalesByPointUseTheCurrentNameAndFilter(t *testing.T) {
	s := newSeed(t)
	s.pay(t, "2026-12-01T18:00:00Z", 10000, mesa, "Mesa uno", "")
	s.pay(t, "2026-12-02T18:00:00Z", 20000, mesa, "Mesa 1", "")
	s.pay(t, "2026-12-02T18:00:00Z", 5000, caja, "Caja", "")
	s.pay(t, "2026-12-02T18:00:00Z", 700, uuid.Nil, "", "")

	points := rows(s.run(t, "ventas", map[string]string{"desde": "2026-12-01", "hasta": "2026-12-02", "agrupar": "caja"}))
	if points["Mesa 1"]["total_pesos"] != 300.0 || points["Caja"]["total_pesos"] != 50.0 || points["sin QR registrado"]["total_pesos"] != 7.0 {
		t.Errorf("by point = %v", points)
	}
	only := rows(s.run(t, "ventas", map[string]string{"desde": "2026-12-01", "hasta": "2026-12-02", "agrupar": "total", "caja": "mesa 1"}))
	if only["total"]["total_pesos"] != 300.0 {
		t.Errorf("only Mesa 1 = %v", only)
	}
	_, err := preguntale.NewBusiness(s.db, s.install, today).Run(t.Context(), "ventas",
		json.RawMessage(`{"desde":"2026-12-01","hasta":"2026-12-02","agrupar":"total","caja":"Barra"}`))
	var toolErr *preguntale.ToolError
	if !errors.As(err, &toolErr) {
		t.Errorf("an unknown QR should be a tool error the model can fix, got %v", err)
	}
}

func TestOtherMerchantsNeverCount(t *testing.T) {
	s := newSeed(t)
	s.pay(t, "2026-12-01T18:00:00Z", 10000, caja, "Caja", "")
	other := seed{db: s.db, install: uuid.New()}
	other.pay(t, "2026-12-01T18:00:00Z", 99900, caja, "Caja", "")

	if got := s.run(t, "resumen", map[string]string{}); got["total_pesos"] != 100.0 || got["cobros"] != 1.0 {
		t.Errorf("summary = %v", got)
	}
	cmp := s.run(t, "comparar", map[string]string{"a_desde": "2026-11-01", "a_hasta": "2026-11-30", "b_desde": "2026-12-01", "b_hasta": "2026-12-31"})
	if cmp["b"].(map[string]any)["total_pesos"] != 100.0 {
		t.Errorf("compare = %v", cmp)
	}
}

func TestCompareGivesDifferenceAndPercent(t *testing.T) {
	s := newSeed(t)
	s.pay(t, "2026-11-10T18:00:00Z", 40000, caja, "Caja", "")
	s.pay(t, "2026-12-10T18:00:00Z", 50000, caja, "Caja", "")
	got := s.run(t, "comparar", map[string]string{"a_desde": "2026-11-01", "a_hasta": "2026-11-30", "b_desde": "2026-12-01", "b_hasta": "2026-12-31"})
	if got["diferencia_pesos"] != 100.0 || got["cambio_porcentaje"] != 25.0 {
		t.Errorf("compare = %v", got)
	}
}

func TestReturningPayersNeedAtLeastTenPeopleAndNeverSayWho(t *testing.T) {
	s := newSeed(t)
	for i := range 9 {
		s.pay(t, "2026-12-01T18:00:00Z", 100, caja, "Caja", fmt.Sprintf("pref_%02d", i))
	}
	s.pay(t, "2026-12-02T18:00:00Z", 100, caja, "Caja", "pref_00")
	if got := s.run(t, "clientes_que_regresan", map[string]string{"desde": "2026-12-01", "hasta": "2026-12-31"}); got["regresaron"] != nil {
		t.Fatalf("answered with 9 people: %v", got)
	}

	s.pay(t, "2026-12-03T18:00:00Z", 100, caja, "Caja", "pref_09")
	s.pay(t, "2026-12-03T18:00:00Z", 100, caja, "Caja", "")
	got := s.run(t, "clientes_que_regresan", map[string]string{"desde": "2026-12-01", "hasta": "2026-12-31"})
	if got["personas_reconocidas"] != 10.0 || got["regresaron"] != 1.0 || got["porcentaje_de_cobros_reconocidos"] != 91.67 {
		t.Errorf("returning = %v", got)
	}
}

func TestNoToolEverReturnsAPayerRef(t *testing.T) {
	s := newSeed(t)
	for i := range 12 {
		s.pay(t, fmt.Sprintf("2026-12-%02dT18:00:00Z", i+1), 100, caja, "Caja", fmt.Sprintf("pref_secret_%02d", i%11))
	}
	b := preguntale.NewBusiness(s.db, s.install, today)
	refs, err := b.PayerRefs(t.Context())
	if err != nil || len(refs) != 11 {
		t.Fatalf("payer refs: %v %v", refs, err)
	}
	calls := map[string]string{
		"resumen":               `{}`,
		"comparar":              `{"a_desde":"2026-11-01","a_hasta":"2026-11-30","b_desde":"2026-12-01","b_hasta":"2026-12-31"}`,
		"clientes_que_regresan": `{"desde":"2026-12-01","hasta":"2026-12-31"}`,
	}
	for _, by := range []string{"total", "dia", "dia_semana", "hora", "caja", "semana", "mes"} {
		calls["ventas "+by] = `{"desde":"2026-12-01","hasta":"2026-12-31","agrupar":"` + by + `"}`
	}
	for call, input := range calls {
		out, err := b.Run(t.Context(), strings.Fields(call)[0], json.RawMessage(input))
		if err != nil {
			t.Fatalf("%s: %v", call, err)
		}
		payload, _ := json.Marshal(out)
		if strings.Contains(string(payload), "pref_") {
			t.Errorf("%s leaks a payer ref: %s", call, payload)
		}
	}
}

func TestPeriodsAreChecked(t *testing.T) {
	b := preguntale.NewBusiness(newSeed(t).db, uuid.New(), today)
	for _, input := range []string{
		`{"desde":"2026-12-10","hasta":"2026-12-01","agrupar":"total"}`,
		`{"desde":"2025-01-01","hasta":"2026-12-01","agrupar":"total"}`,
		`{"desde":"ayer","hasta":"hoy","agrupar":"total"}`,
		`{"desde":"2026-12-01","hasta":"2026-12-02","agrupar":"producto"}`,
	} {
		_, err := b.Run(t.Context(), "ventas", json.RawMessage(input))
		var toolErr *preguntale.ToolError
		if !errors.As(err, &toolErr) {
			t.Errorf("%s: want a tool error, got %v", input, err)
		}
	}
}

func TestCalculator(t *testing.T) {
	for in, want := range map[string]float64{"1,000 + 2 * (3 - 1)": 1004, "10/4": 2.5, "-(2+3)*2": -10, " 7 ": 7} {
		if got, err := preguntale.Evaluate(in); err != nil || got != want {
			t.Errorf("%q = %v, %v; want %v", in, got, err, want)
		}
	}
	for _, bad := range []string{"1/0", "2 +", "(1", "x"} {
		if _, err := preguntale.Evaluate(bad); err == nil {
			t.Errorf("%q should fail", bad)
		}
	}
}
