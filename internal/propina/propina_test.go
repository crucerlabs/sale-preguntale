package propina_test

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"modulo/internal/propina"
	"modulo/kit/sale"
	"modulo/kit/saletest"
	"modulo/migrations"
)

type module struct {
	core   *saletest.Core
	db     *pgxpool.Pool
	tips   *propina.Service
	routes *http.ServeMux
}

func newModule(t *testing.T) module {
	t.Helper()
	db, core := saletest.DB(t, migrations.FS), saletest.NewCore(t)
	origins := sale.Origins{Customer: "https://sale.example", Team: "https://cobros.example", Merchant: "https://negocio.example"}
	tips := propina.New(db, core.Client(t, "propina"), origins, slog.New(slog.DiscardHandler))
	routes := http.NewServeMux()
	tips.Routes(routes)
	return module{core: core, db: db, tips: tips, routes: routes}
}

func (m module) do(method, path, body string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	m.routes.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
	return w
}

func TestElServidorCalculaLaPropina(t *testing.T) {
	m := newModule(t)
	for _, c := range []struct {
		name    string
		bill    propina.Bill
		total   int64
		concept string
	}{
		{"con propina", propina.Bill{BillCents: 10000, Percent: 15}, 11500, "Cuenta con 15% de propina"},
		{"redondea al centavo", propina.Bill{BillCents: 333, Percent: 10}, 366, "Cuenta con 10% de propina"},
		{"sin propina", propina.Bill{BillCents: 10000}, 10000, "Cuenta"},
	} {
		c.bill.InstallID = uuid.New()
		if _, err := m.tips.Propose(t.Context(), sale.CustomerScreen, "pase", c.bill); err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		sent := m.core.Proposals()
		if last := sent[len(sent)-1]; last.AmountCents != c.total || last.Concept != c.concept || last.SessionToken != "pase" {
			t.Errorf("%s: propuso %+v", c.name, last)
		}
	}
	for name, body := range map[string]string{
		"propina que el comercio no ofrece": `{"bill_cents":10000,"percent":99}`,
		"propina negativa":                  `{"bill_cents":10000,"percent":-50}`,
		"cuenta en cero":                    `{"bill_cents":0,"percent":10}`,
		"cuenta enorme":                     `{"bill_cents":99999999999,"percent":10}`,
		"cuerpo ilegible":                   `{`,
	} {
		if w := m.do("POST", "/proposals", body); w.Code != http.StatusBadRequest {
			t.Errorf("%s: %d", name, w.Code)
		}
	}
	if got := len(m.core.Proposals()); got != 3 {
		t.Errorf("llegaron %d propuestas, esperaba 3", got)
	}
}

func TestCadaPantallaProponeConLaSuya(t *testing.T) {
	m := newModule(t)
	install := uuid.NewString()
	for path, screen := range map[string]sale.Screen{"/proposals": sale.CustomerScreen, "/team/proposals": sale.TeamScreen} {
		if w := m.do("POST", path, `{"install_id":"`+install+`","bill_cents":10000,"percent":10}`); w.Code != http.StatusCreated {
			t.Fatalf("%s: %d %s", path, w.Code, w.Body)
		}
		sent := m.core.Proposals()
		if last := sent[len(sent)-1]; last.Screen != screen {
			t.Errorf("%s propuso desde %q", path, last.Screen)
		}
	}
}

func TestLoQueRechazaSaleSeLeDiceALaPersona(t *testing.T) {
	m := newModule(t)
	m.core.Reject("Este QR está en pausa.")
	w := m.do("POST", "/proposals", `{"bill_cents":10000,"percent":10}`)
	if w.Code != http.StatusConflict || !strings.Contains(w.Body.String(), "Este QR está en pausa.") {
		t.Errorf("%d %s", w.Code, w.Body)
	}
	var saved int
	if err := m.db.QueryRow(t.Context(), `SELECT count(*) FROM tips`).Scan(&saved); err != nil || saved != 0 {
		t.Errorf("guardó %d cuentas que SALE rechazó: %v", saved, err)
	}
}

func TestSoloCuentanLasPropinasPagadas(t *testing.T) {
	m := newModule(t)
	install := uuid.New()
	for range 2 {
		if _, err := m.tips.Propose(t.Context(), sale.CustomerScreen, "pase", propina.Bill{InstallID: install, BillCents: 10000, Percent: 10}); err != nil {
			t.Fatal(err)
		}
	}
	receiver, err := sale.Receiver(m.db, slog.New(slog.DiscardHandler), "propina", saletest.Secret, sale.Handlers{sale.PaymentPaid: propina.MarkPaid})
	if err != nil {
		t.Fatal(err)
	}
	metadata := m.core.Proposals()[0].Metadata
	paid := sale.Payment{InstallID: install, PaymentID: uuid.New(), AmountCents: 1, Metadata: metadata}
	ajeno := sale.Payment{InstallID: uuid.New(), PaymentID: uuid.New(), Metadata: m.core.Proposals()[1].Metadata}
	for _, e := range []struct {
		id   string
		data sale.Payment
	}{{"evt_1", paid}, {"evt_1", paid}, {"evt_2", ajeno}, {"evt_3", sale.Payment{InstallID: install}}} {
		if status := saletest.SendEvent(t, receiver, e.id, sale.PaymentPaid, e.data); status != http.StatusNoContent {
			t.Errorf("%s: %d", e.id, status)
		}
	}
	if earned, err := m.tips.Earned(t.Context(), install); err != nil || earned != 1000 {
		t.Errorf("%d %v, esperaba 1000", earned, err)
	}
}

func TestSoloElComercioCambiaSusPorcentajes(t *testing.T) {
	m := newModule(t)
	if w := m.do("PUT", "/settings/percents", `{"percents":[5]}`); w.Code != http.StatusUnauthorized {
		t.Errorf("sin pase: %d", w.Code)
	}
	mine, other := uuid.New(), uuid.New()
	m.core.SignIn(&sale.Merchant{InstallID: mine})
	for body, want := range map[string]int{
		`{"percents":[]}`: 400, `{"percents":[0]}`: 400, `{"percents":[101]}`: 400, `{"percents":[1,2,3,4,5]}`: 400, `{"percents":[20,5,5]}`: 204,
	} {
		if w := m.do("PUT", "/settings/percents", body); w.Code != want {
			t.Errorf("%s: %d, esperaba %d", body, w.Code, want)
		}
	}
	if w := m.do("GET", "/settings/percents", ""); !strings.Contains(w.Body.String(), `"percents":[5,20]`) {
		t.Errorf("guardó %s", w.Body)
	}
	if percents, err := m.tips.Percents(t.Context(), other); err != nil || len(percents) != 3 {
		t.Errorf("cambió los de otro comercio: %v %v", percents, err)
	}
}

func TestCadaPantallaSoloSeAbreDesdeSuApp(t *testing.T) {
	m := newModule(t)
	for path, origin := range map[string]string{
		"/?install_id=" + uuid.NewString(): "https://sale.example", "/team?install_id=" + uuid.NewString(): "https://cobros.example", "/settings": "https://negocio.example",
	} {
		w := m.do("GET", path, "")
		if policy := w.Header().Get("Content-Security-Policy"); w.Code != 200 || !strings.HasSuffix(policy, "frame-ancestors "+origin) {
			t.Errorf("%s: %d %q", path, w.Code, policy)
		}
	}
	if w := m.do("GET", "/", ""); w.Code != http.StatusNotFound {
		t.Errorf("sin instalación: %d", w.Code)
	}
}
