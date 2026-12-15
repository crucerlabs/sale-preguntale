package preguntale

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// The semantic layer: the only way the model sees the business. Every tool answers with
// aggregates computed here, never one payment and never a payer ref.

const (
	// minPayers is the k-anonymity floor for anything about payers.
	minPayers = 10
	maxDays   = 400
	zone      = "America/Mexico_City"
)

var mexico = mustZone(zone)

func mustZone(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}
	return loc
}

// ToolError is a problem the model can fix by calling the tool again differently.
type ToolError struct{ Message string }

func (e *ToolError) Error() string { return e.Message }

func toolErr(format string, args ...any) error { return &ToolError{fmt.Sprintf(format, args...)} }

type Tool struct {
	Name, Description string
	Properties        map[string]any
	Required          []string
}

var dateProp = map[string]any{"type": "string", "description": "Fecha AAAA-MM-DD, inclusive, hora de México"}
var pointProp = map[string]any{"type": "string", "description": "Optional: only this QR, by the name resumen gives"}

var Tools = []Tool{
	{
		Name:        "resumen",
		Description: "What data exists: today's date, first and last day with payments, total sold, number of payments and the names of the merchant's QR codes (cashier, tables). Call it first when you do not know the dates or the QR names.",
		Properties:  map[string]any{},
	},
	{
		Name: "ventas",
		Description: "Sales between two dates, grouped. Each row: total in pesos, number of payments, average ticket, days with sales and average per day with sales. " +
			"Compare weekdays, weeks or months with promedio_por_dia_pesos, since they have different numbers of days. Only payments made through SALE: no cash.",
		Properties: map[string]any{
			"desde":   dateProp,
			"hasta":   dateProp,
			"agrupar": map[string]any{"type": "string", "enum": []string{"total", "dia", "dia_semana", "hora", "caja", "semana", "mes"}},
			"caja":    pointProp,
		},
		Required: []string{"desde", "hasta", "agrupar"},
	},
	{
		Name:        "comparar",
		Description: "Compares two periods: total and payments of each, difference in pesos and percent change of B against A.",
		Properties: map[string]any{
			"a_desde": dateProp, "a_hasta": dateProp, "b_desde": dateProp, "b_hasta": dateProp, "caja": pointProp,
		},
		Required: []string{"a_desde", "a_hasta", "b_desde", "b_hasta"},
	},
	{
		Name: "clientes_que_regresan",
		Description: "How many payers paid two or more times between two dates, counted with an anonymous code. Only payers who accepted being recognized: " +
			"payments with a CoDi QR are not counted, so it also says what share of payments it covers. Refuses when there are too few people. Never says who.",
		Properties: map[string]any{"desde": dateProp, "hasta": dateProp},
		Required:   []string{"desde", "hasta"},
	},
	{
		Name:        "calcular",
		Description: "Arithmetic on numbers you got from other tools: + - * / and parentheses. Use it for every number you derive yourself, so it can be checked.",
		Properties:  map[string]any{"expresion": map[string]any{"type": "string"}},
		Required:    []string{"expresion"},
	},
}

// Business runs the tools for one installation.
type Business struct {
	db      *pgxpool.Pool
	install uuid.UUID
	now     time.Time
}

func NewBusiness(db *pgxpool.Pool, install uuid.UUID, now time.Time) Business {
	return Business{db: db, install: install, now: now.In(mexico)}
}

func (b Business) Today() string { return b.now.Format(time.DateOnly) }

func (b Business) Run(ctx context.Context, name string, input json.RawMessage) (any, error) {
	switch name {
	case "resumen":
		return b.summary(ctx)
	case "ventas":
		var in struct{ Desde, Hasta, Agrupar, Caja string }
		if err := decode(input, &in); err != nil {
			return nil, err
		}
		return b.sales(ctx, in.Desde, in.Hasta, in.Agrupar, in.Caja)
	case "comparar":
		var in struct {
			ADesde string `json:"a_desde"`
			AHasta string `json:"a_hasta"`
			BDesde string `json:"b_desde"`
			BHasta string `json:"b_hasta"`
			Caja   string `json:"caja"`
		}
		if err := decode(input, &in); err != nil {
			return nil, err
		}
		return b.compare(ctx, in.ADesde, in.AHasta, in.BDesde, in.BHasta, in.Caja)
	case "clientes_que_regresan":
		var in struct{ Desde, Hasta string }
		if err := decode(input, &in); err != nil {
			return nil, err
		}
		return b.returning(ctx, in.Desde, in.Hasta)
	case "calcular":
		var in struct{ Expresion string }
		if err := decode(input, &in); err != nil {
			return nil, err
		}
		v, err := Evaluate(in.Expresion)
		if err != nil {
			return nil, toolErr("%s", err.Error())
		}
		return map[string]any{"expresion": in.Expresion, "resultado": round2(v)}, nil
	}
	return nil, toolErr("no existe la herramienta %q", name)
}

func decode(input json.RawMessage, into any) error {
	if err := json.Unmarshal(input, into); err != nil {
		return toolErr("no entendí los datos: %v", err)
	}
	return nil
}

// period turns local dates into the UTC instants that bound them, end exclusive.
func period(from, to string) (time.Time, time.Time, error) {
	a, errA := time.ParseInLocation(time.DateOnly, from, mexico)
	z, errZ := time.ParseInLocation(time.DateOnly, to, mexico)
	switch {
	case errA != nil || errZ != nil:
		return a, z, toolErr("usa fechas AAAA-MM-DD")
	case z.Before(a):
		return a, z, toolErr("hasta es antes de desde")
	case z.Sub(a) > maxDays*24*time.Hour:
		return a, z, toolErr("el periodo puede ser de hasta %d días", maxDays)
	}
	return a, z.AddDate(0, 0, 1), nil
}

func (b Business) summary(ctx context.Context) (any, error) {
	var count int64
	var total int64
	var first, last *time.Time
	if err := b.db.QueryRow(ctx, `
		SELECT count(*), coalesce(sum(amount_cents), 0), min(paid_at), max(paid_at)
		FROM payments WHERE install_id = $1`, b.install).Scan(&count, &total, &first, &last); err != nil {
		return nil, fmt.Errorf("summary: %w", err)
	}
	points, err := b.pointNames(ctx)
	if err != nil {
		return nil, err
	}
	out := map[string]any{"hoy": b.Today(), "cobros": count, "total_pesos": pesos(total), "cajas": points}
	if first != nil {
		out["primer_dia"], out["ultimo_dia"] = localDay(*first), localDay(*last)
	}
	return out, nil
}

func (b Business) pointNames(ctx context.Context) ([]string, error) {
	rows, err := b.db.Query(ctx, `
		SELECT DISTINCT ON (point_id) point_name FROM payments
		WHERE install_id = $1 AND point_id IS NOT NULL
		ORDER BY point_id, paid_at DESC`, b.install)
	if err != nil {
		return nil, fmt.Errorf("point names: %w", err)
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

// pointID finds a QR by its current name. Empty name means every QR.
func (b Business) pointID(ctx context.Context, name string) (*uuid.UUID, error) {
	if name == "" {
		return nil, nil
	}
	var id uuid.UUID
	err := b.db.QueryRow(ctx, `
		SELECT point_id FROM (
			SELECT DISTINCT ON (point_id) point_id, point_name FROM payments
			WHERE install_id = $1 AND point_id IS NOT NULL ORDER BY point_id, paid_at DESC
		) latest WHERE lower(point_name) = lower($2) LIMIT 1`, b.install, name).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, toolErr("no hay una caja llamada %q; llama a resumen para ver los nombres", name)
	}
	if err != nil {
		return nil, fmt.Errorf("find point: %w", err)
	}
	return &id, nil
}

// Every key sorts correctly as text, isodow included.
var groupings = map[string]string{
	"total":      `'total'`,
	"dia":        `to_char(local, 'YYYY-MM-DD')`,
	"dia_semana": `extract(isodow FROM local)::text`,
	"hora":       `to_char(local, 'HH24":00"')`,
	"caja":       `coalesce(point_id::text, '')`,
	"semana":     `to_char(date_trunc('week', local), 'YYYY-MM-DD')`,
	"mes":        `to_char(local, 'YYYY-MM')`,
}

var weekdays = map[string]string{"1": "lunes", "2": "martes", "3": "miércoles", "4": "jueves", "5": "viernes", "6": "sábado", "7": "domingo"}

func (b Business) sales(ctx context.Context, from, to, by, point string) (any, error) {
	key, ok := groupings[by]
	if !ok {
		return nil, toolErr("agrupar puede ser total, dia, dia_semana, hora, caja, semana o mes")
	}
	start, end, err := period(from, to)
	if err != nil {
		return nil, err
	}
	pid, err := b.pointID(ctx, point)
	if err != nil {
		return nil, err
	}
	// The grouping expressions come from the fixed map above, never from the model.
	rows, err := b.db.Query(ctx, fmt.Sprintf(`
		SELECT %s AS grp, sum(amount_cents), count(*), count(DISTINCT local::date)
		FROM (SELECT *, paid_at AT TIME ZONE '%s' AS local FROM payments) p
		WHERE install_id = $1 AND paid_at >= $2 AND paid_at < $3 AND ($4::uuid IS NULL OR point_id = $4)
		GROUP BY grp ORDER BY grp`, key, zone),
		b.install, start, end, pid)
	if err != nil {
		return nil, fmt.Errorf("sales: %w", err)
	}
	type row struct {
		Group string
		Cents int64
		Count int64
		Days  int64
	}
	found, err := pgx.CollectRows(rows, pgx.RowToStructByPos[row])
	if err != nil {
		return nil, fmt.Errorf("sales: %w", err)
	}
	names, err := b.pointNamesByID(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]map[string]any, 0, len(found))
	for _, r := range found {
		label := r.Group
		switch by {
		case "dia_semana":
			label = weekdays[r.Group]
		case "caja":
			label = names[r.Group]
			if label == "" {
				label = "sin QR registrado"
			}
		case "semana":
			label = "semana del " + r.Group
		}
		out = append(out, map[string]any{
			"grupo": label, "total_pesos": pesos(r.Cents), "cobros": r.Count,
			"ticket_promedio_pesos":  round2(float64(r.Cents) / 100 / float64(r.Count)),
			"dias_con_ventas":        r.Days,
			"promedio_por_dia_pesos": round2(float64(r.Cents) / 100 / float64(r.Days)),
		})
	}
	return map[string]any{"desde": from, "hasta": to, "agrupar": by, "caja": point, "filas": out}, nil
}

func (b Business) pointNamesByID(ctx context.Context) (map[string]string, error) {
	rows, err := b.db.Query(ctx, `
		SELECT DISTINCT ON (point_id) point_id::text, point_name FROM payments
		WHERE install_id = $1 AND point_id IS NOT NULL ORDER BY point_id, paid_at DESC`, b.install)
	if err != nil {
		return nil, fmt.Errorf("point names: %w", err)
	}
	names := map[string]string{}
	var id, name string
	_, err = pgx.ForEachRow(rows, []any{&id, &name}, func() error {
		names[id] = name
		return nil
	})
	return names, err
}

func (b Business) total(ctx context.Context, from, to string, point *uuid.UUID) (cents, count int64, err error) {
	start, end, err := period(from, to)
	if err != nil {
		return 0, 0, err
	}
	err = b.db.QueryRow(ctx, `
		SELECT coalesce(sum(amount_cents), 0), count(*) FROM payments
		WHERE install_id = $1 AND paid_at >= $2 AND paid_at < $3 AND ($4::uuid IS NULL OR point_id = $4)`,
		b.install, start, end, point).Scan(&cents, &count)
	if err != nil {
		return 0, 0, fmt.Errorf("total: %w", err)
	}
	return cents, count, nil
}

func (b Business) compare(ctx context.Context, aFrom, aTo, bFrom, bTo, point string) (any, error) {
	pid, err := b.pointID(ctx, point)
	if err != nil {
		return nil, err
	}
	aCents, aCount, err := b.total(ctx, aFrom, aTo, pid)
	if err != nil {
		return nil, err
	}
	bCents, bCount, err := b.total(ctx, bFrom, bTo, pid)
	if err != nil {
		return nil, err
	}
	out := map[string]any{
		"a":                map[string]any{"desde": aFrom, "hasta": aTo, "total_pesos": pesos(aCents), "cobros": aCount},
		"b":                map[string]any{"desde": bFrom, "hasta": bTo, "total_pesos": pesos(bCents), "cobros": bCount},
		"diferencia_pesos": pesos(bCents - aCents),
	}
	if aCents > 0 {
		out["cambio_porcentaje"] = round2(float64(bCents-aCents) / float64(aCents) * 100)
	}
	return out, nil
}

func (b Business) returning(ctx context.Context, from, to string) (any, error) {
	start, end, err := period(from, to)
	if err != nil {
		return nil, err
	}
	var people, back, recognized, all int64
	if err := b.db.QueryRow(ctx, `
		WITH visits AS (
			SELECT payer_ref, count(*) AS n FROM payments
			WHERE install_id = $1 AND paid_at >= $2 AND paid_at < $3 AND payer_ref <> ''
			GROUP BY payer_ref
		)
		SELECT (SELECT count(*) FROM visits), (SELECT count(*) FROM visits WHERE n >= 2),
			(SELECT coalesce(sum(n), 0) FROM visits),
			(SELECT count(*) FROM payments WHERE install_id = $1 AND paid_at >= $2 AND paid_at < $3)`,
		b.install, start, end).Scan(&people, &back, &recognized, &all); err != nil {
		return nil, fmt.Errorf("returning: %w", err)
	}
	if people < minPayers {
		return map[string]any{"respuesta": fmt.Sprintf("Menos de %d personas reconocidas en ese periodo: decirlo dejaría saber quién es.", minPayers)}, nil
	}
	return map[string]any{
		"personas_reconocidas": people, "regresaron": back,
		"porcentaje_que_regresa":           round2(float64(back) / float64(people) * 100),
		"porcentaje_de_cobros_reconocidos": round2(float64(recognized) / float64(all) * 100),
	}, nil
}

// PayerRefs lists the install's payer refs, for the egress guard.
func (b Business) PayerRefs(ctx context.Context) ([]string, error) {
	rows, err := b.db.Query(ctx, `SELECT DISTINCT payer_ref FROM payments WHERE install_id = $1 AND payer_ref <> ''`, b.install)
	if err != nil {
		return nil, fmt.Errorf("payer refs: %w", err)
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

func localDay(t time.Time) string { return t.In(mexico).Format(time.DateOnly) }
func pesos(cents int64) float64   { return float64(cents) / 100 }
func round2(v float64) float64    { return math.Round(v*100) / 100 }

// Evaluate is a small calculator: numbers, + - * / and parentheses. Commas are thousands.
func Evaluate(s string) (float64, error) {
	p := &calc{s: strings.ReplaceAll(s, ",", "")}
	v, err := p.sum()
	p.skip()
	if err == nil && p.i != len(p.s) {
		err = fmt.Errorf("no entendí %q", p.s[p.i:])
	}
	if err == nil && (math.IsInf(v, 0) || math.IsNaN(v)) {
		err = errors.New("el resultado no es un número")
	}
	return v, err
}

type calc struct {
	s string
	i int
}

func (p *calc) skip() {
	for p.i < len(p.s) && p.s[p.i] == ' ' {
		p.i++
	}
}

func (p *calc) peek() byte {
	p.skip()
	if p.i < len(p.s) {
		return p.s[p.i]
	}
	return 0
}

func (p *calc) sum() (float64, error) {
	v, err := p.product()
	for err == nil && (p.peek() == '+' || p.peek() == '-') {
		op := p.s[p.i]
		p.i++
		var w float64
		w, err = p.product()
		if op == '+' {
			v += w
		} else {
			v -= w
		}
	}
	return v, err
}

func (p *calc) product() (float64, error) {
	v, err := p.atom()
	for err == nil && (p.peek() == '*' || p.peek() == '/') {
		op := p.s[p.i]
		p.i++
		var w float64
		if w, err = p.atom(); err != nil {
			break
		}
		if op == '/' && w == 0 {
			return 0, errors.New("división entre cero")
		}
		if op == '*' {
			v *= w
		} else {
			v /= w
		}
	}
	return v, err
}

func (p *calc) atom() (float64, error) {
	switch p.peek() {
	case '(':
		p.i++
		v, err := p.sum()
		if err == nil && p.peek() != ')' {
			return 0, errors.New("falta )")
		}
		p.i++
		return v, err
	case '-':
		p.i++
		v, err := p.atom()
		return -v, err
	}
	start := p.i
	for p.i < len(p.s) && (p.s[p.i] >= '0' && p.s[p.i] <= '9' || p.s[p.i] == '.') {
		p.i++
	}
	if start == p.i {
		return 0, fmt.Errorf("esperaba un número en %q", p.s[start:])
	}
	var v float64
	_, err := fmt.Sscan(p.s[start:p.i], &v)
	return v, err
}
