package preguntale_test

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"modulo/internal/preguntale"
	"modulo/kit/sale"
	"modulo/kit/saletest"
	"modulo/migrations"
)

type module struct {
	core   *saletest.Core
	db     *pgxpool.Pool
	routes *http.ServeMux
	events http.Handler
}

func newModule(t *testing.T) module {
	t.Helper()
	db, core := saletest.DB(t, migrations.FS), saletest.NewCore(t)
	log := slog.New(slog.DiscardHandler)
	origins := sale.Origins{Customer: "https://sale.example", Team: "https://cobros.example", Merchant: "https://negocio.example"}
	routes := http.NewServeMux()
	preguntale.New(db, core.Client(t, "preguntale"), origins, log, nil).Routes(routes)
	events, err := sale.Receiver(db, log, "preguntale", saletest.Secret, sale.Handlers{
		sale.PaymentPaid:    preguntale.RecordPayment,
		sale.PayerForgotten: preguntale.ForgetPayer,
	})
	if err != nil {
		t.Fatal(err)
	}
	return module{core: core, db: db, routes: routes, events: events}
}

func (m module) get(t *testing.T, install uuid.UUID, path string) *httptest.ResponseRecorder {
	t.Helper()
	m.core.SignIn(&sale.Merchant{InstallID: install})
	r := httptest.NewRequest(http.MethodGet, path, nil)
	r.Header.Set("Authorization", "Bearer pase")
	w := httptest.NewRecorder()
	m.routes.ServeHTTP(w, r)
	return w
}

func (m module) paid(t *testing.T, eventID string, p sale.Payment) {
	t.Helper()
	if status := saletest.SendEvent(t, m.events, eventID, sale.PaymentPaid, p); status != http.StatusNoContent {
		t.Fatalf("payment.paid answered %d", status)
	}
}

func payment(install uuid.UUID, payer string) sale.Payment {
	return sale.Payment{
		InstallID: install, PaymentID: uuid.New(), AmountCents: 12500, Concept: "Comida de Doña Lupita",
		PayerRef: payer, Metadata: map[string]string{}, Point: &sale.Point{ID: uuid.New(), Name: "Mesa 4"},
	}
}

func TestEveryPaymentIsStoredOnceAndOnlyForItsMerchant(t *testing.T) {
	m := newModule(t)
	mine, other := uuid.New(), uuid.New()
	p := payment(mine, "")
	m.paid(t, "evt_1", p)
	m.paid(t, "evt_1", p) // SALE retried the same event.
	p.PaymentID = uuid.New()
	m.paid(t, "evt_2", p)

	for install, want := range map[uuid.UUID]int64{mine: 2, other: 0} {
		w := m.get(t, install, "/panel/overview")
		if w.Code != http.StatusOK {
			t.Fatalf("overview: %d %s", w.Code, w.Body)
		}
		var got struct{ Payments int64 }
		if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if got.Payments != want {
			t.Errorf("install %s sees %d payments, want %d", install, got.Payments, want)
		}
	}
}

func TestTheSamePaymentCountsForEachInstallThatReceivesIt(t *testing.T) {
	m := newModule(t)
	first, second := uuid.New(), uuid.New()
	p := payment(first, "")
	m.paid(t, "evt_1", p)
	p.InstallID = second
	m.paid(t, "evt_2", p)
	var got struct{ Payments int64 }
	if err := json.Unmarshal(m.get(t, second, "/panel/overview").Body.Bytes(), &got); err != nil || got.Payments != 1 {
		t.Fatalf("second install sees %d payments, %v", got.Payments, err)
	}
}

func TestTheConceptIsNeverStored(t *testing.T) {
	m := newModule(t)
	m.paid(t, "evt_1", payment(uuid.New(), ""))
	var row string
	if err := m.db.QueryRow(t.Context(), `SELECT row_to_json(p)::text FROM payments p`).Scan(&row); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(row, "Lupita") {
		t.Fatalf("the concept was stored: %s", row)
	}
}

func TestAForgottenPayerStaysForgottenEvenIfAPaymentArrivesLate(t *testing.T) {
	m := newModule(t)
	install := uuid.New()
	m.paid(t, "evt_1", payment(install, "pref_a"))
	if status := saletest.SendEvent(t, m.events, "evt_2", sale.PayerForgotten,
		sale.Payment{InstallID: install, PayerRef: "pref_a"}); status != http.StatusNoContent {
		t.Fatalf("payer.forgotten answered %d", status)
	}
	m.paid(t, "evt_3", payment(install, "pref_a"))

	var left int
	if err := m.db.QueryRow(t.Context(), `SELECT count(*) FROM payments WHERE payer_ref <> ''`).Scan(&left); err != nil {
		t.Fatal(err)
	}
	if left != 0 {
		t.Fatalf("%d payments still carry the forgotten payer ref", left)
	}
}

func TestPurgeKeepsTheRetentionPromises(t *testing.T) {
	m := newModule(t)
	install := uuid.New()
	for _, q := range []string{
		`INSERT INTO payments (payment_id, install_id, amount_cents, payer_ref, paid_at) VALUES (gen_random_uuid(), $1, 100, 'pref_old', now() - interval '100 days')`,
		`INSERT INTO payments (payment_id, install_id, amount_cents, payer_ref, paid_at) VALUES (gen_random_uuid(), $1, 100, 'pref_new', now() - interval '1 day')`,
		`INSERT INTO payments (payment_id, install_id, amount_cents, paid_at) VALUES (gen_random_uuid(), $1, 100, now() - interval '401 days')`,
		`INSERT INTO questions (id, install_id, question, asked_at) VALUES (gen_random_uuid(), $1, 'vieja', now() - interval '401 days')`,
	} {
		if _, err := m.db.Exec(t.Context(), q, install); err != nil {
			t.Fatal(err)
		}
	}
	if err := preguntale.Purge(t.Context(), m.db); err != nil {
		t.Fatal(err)
	}
	var payments int
	var refs []string
	if err := m.db.QueryRow(t.Context(), `SELECT count(*), array_remove(array_agg(payer_ref), '') FROM payments`).Scan(&payments, &refs); err != nil {
		t.Fatal(err)
	}
	var questions int
	if err := m.db.QueryRow(t.Context(), `SELECT count(*) FROM questions`).Scan(&questions); err != nil || questions != 0 {
		t.Fatalf("%d old questions left, %v", questions, err)
	}
	if payments != 2 || len(refs) != 1 || refs[0] != "pref_new" {
		t.Fatalf("after purge: %d payments, refs %v", payments, refs)
	}
}

func TestTheOverviewNeedsTheOwnersPass(t *testing.T) {
	m := newModule(t)
	w := httptest.NewRecorder()
	m.routes.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/panel/overview", nil))
	if w.Code == http.StatusOK {
		t.Fatal("the overview answered without a pass")
	}
}
