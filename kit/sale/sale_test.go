package sale_test

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/google/uuid"

	"modulo/kit/sale"
	"modulo/kit/saletest"
)

func TestSoloSeEnsenaLoQueLaPersonaPuedeCorregir(t *testing.T) {
	var status int
	core := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		sale.Reply(w, status, map[string]any{"error": map[string]string{"code": "x", "message": "texto"}})
	}))
	defer core.Close()
	client, err := sale.NewClient(core.URL, "ejemplo", saletest.Secret)
	if err != nil {
		t.Fatal(err)
	}
	for code, isForPeople := range map[int]bool{400: true, 409: true, 429: true, 401: false, 403: false, 500: false} {
		status = code
		_, err := client.ProposeFrom(t.Context(), sale.CustomerScreen, sale.Proposal{AmountCents: 1})
		var rejected *sale.RejectedError
		if err == nil || errors.As(err, &rejected) != isForPeople {
			t.Errorf("%d: %v", code, err)
		}
	}
}

func TestElEjemploDelContratoTraeElQR(t *testing.T) {
	body, err := os.ReadFile("../contract/examples/payment.paid.json")
	if err != nil {
		t.Fatal(err)
	}
	var event struct{ Data sale.Payment }
	if err := json.Unmarshal(body, &event); err != nil {
		t.Fatal(err)
	}
	if event.Data.Point == nil || event.Data.Point.Name != "Mesa 4" || event.Data.Point.ID == uuid.Nil {
		t.Errorf("QR: %+v", event.Data.Point)
	}
}

func TestLaPropuestaDiceDeQuePantallaViene(t *testing.T) {
	var sent sale.Proposal
	core := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &sent)
		sale.Reply(w, http.StatusCreated, map[string]string{"proposal_id": uuid.NewString()})
	}))
	defer core.Close()
	client, err := sale.NewClient(core.URL, "ejemplo", saletest.Secret)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.ProposeFrom(t.Context(), sale.TeamScreen, sale.Proposal{AmountCents: 1}); err != nil || sent.Screen != sale.TeamScreen {
		t.Errorf("propuso %+v: %v", sent, err)
	}
}

func TestElPaseDeOtraPantallaNoEsUnaSesionVencida(t *testing.T) {
	core := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		sale.Reply(w, http.StatusConflict, map[string]any{"error": map[string]string{"code": "wrong_screen", "message": "texto"}})
	}))
	defer core.Close()
	client, err := sale.NewClient(core.URL, "ejemplo", saletest.Secret)
	if err != nil {
		t.Fatal(err)
	}
	var logged strings.Builder
	log := slog.New(slog.NewTextHandler(&logged, nil))

	_, err = client.ProposeFrom(t.Context(), sale.CustomerScreen, sale.Proposal{AmountCents: 1})
	var rejected *sale.RejectedError
	if !errors.Is(err, sale.ErrWrongScreen) || errors.As(err, &rejected) {
		t.Errorf("propuesta: %v", err)
	}
	w := httptest.NewRecorder()
	sale.ReplyProposal(w, log, "", err)
	checkLoud(t, "propuesta", w, &logged)

	for name, handler := range map[string]http.Handler{
		"merchant": client.AsMerchant(log, func(http.ResponseWriter, *http.Request, sale.Merchant) { t.Error("abrió merchant") }),
		"team":     client.AsTeam(log, func(http.ResponseWriter, *http.Request, sale.Team) { t.Error("abrió team") }),
		"customer": client.AsCustomer(log, func(http.ResponseWriter, *http.Request, sale.Customer) { t.Error("abrió customer") }),
	} {
		w = httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/x", nil))
		checkLoud(t, name, w, &logged)
	}
}

func TestCadaPantallaLePreguntaASaleConLaSuya(t *testing.T) {
	install, point := uuid.New(), uuid.New()
	var asked []string
	core := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			SessionToken string `json:"session_token"`
			Screen       string `json:"screen"`
		}
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &in)
		asked = append(asked, in.Screen)
		if in.SessionToken == "vencido" {
			sale.Reply(w, http.StatusConflict, map[string]any{"error": map[string]string{"code": "module_session_expired", "message": "texto"}})
			return
		}
		sale.Reply(w, http.StatusOK, map[string]any{
			"install_id": install, "test_amount_cents": 1, "screen": in.Screen, "point": map[string]any{"id": point, "name": "Caja"}, "member": map[string]string{"id": "m1"},
		})
	}))
	defer core.Close()
	client, err := sale.NewClient(core.URL, "ejemplo", saletest.Secret)
	if err != nil {
		t.Fatal(err)
	}
	log := slog.New(slog.DiscardHandler)
	var team sale.Team
	var customer sale.Customer
	var merchant sale.Merchant
	for _, handler := range []http.Handler{
		client.AsTeam(log, func(_ http.ResponseWriter, _ *http.Request, got sale.Team) { team = got }),
		client.AsCustomer(log, func(_ http.ResponseWriter, _ *http.Request, got sale.Customer) { customer = got }),
		client.AsMerchant(log, func(_ http.ResponseWriter, _ *http.Request, got sale.Merchant) { merchant = got }),
	} {
		r := httptest.NewRequest(http.MethodGet, "/x", nil)
		r.Header.Set("Authorization", "Bearer pase")
		handler.ServeHTTP(httptest.NewRecorder(), r)
	}
	if strings.Join(asked, ",") != "team,customer,merchant" {
		t.Errorf("preguntó por %v", asked)
	}
	if team.InstallID != install || team.Point.ID != point || team.Point.Name != "Caja" || team.Member.ID != "m1" || team.TestAmountCents != 1 {
		t.Errorf("equipo: %+v", team)
	}
	if customer.InstallID != install || customer.Point.ID != point || merchant.InstallID != install {
		t.Errorf("quien paga: %+v, dueño: %+v", customer, merchant)
	}

	for name, c := range map[string]struct {
		handler http.Handler
		says    string
	}{
		"team":     {client.AsTeam(log, func(http.ResponseWriter, *http.Request, sale.Team) { t.Error("abrió team vencido") }), "SALE Cobros"},
		"customer": {client.AsCustomer(log, func(http.ResponseWriter, *http.Request, sale.Customer) { t.Error("abrió customer vencido") }), "QR"},
	} {
		r, w := httptest.NewRequest(http.MethodGet, "/x", nil), httptest.NewRecorder()
		r.Header.Set("Authorization", "Bearer vencido")
		c.handler.ServeHTTP(w, r)
		if w.Code != http.StatusUnauthorized || !strings.Contains(w.Body.String(), c.says) {
			t.Errorf("%s vencido: %d %s", name, w.Code, w.Body)
		}
	}
}

// checkLoud espera que quien hace el módulo lo vea en sus logs y que a la persona no se le diga que su sesión venció.
func checkLoud(t *testing.T, name string, w *httptest.ResponseRecorder, logged *strings.Builder) {
	t.Helper()
	if w.Code != http.StatusInternalServerError || strings.Contains(w.Body.String(), "venció") || !strings.Contains(logged.String(), "otra pantalla") {
		t.Errorf("%s: %d %s, log %q", name, w.Code, w.Body, logged)
	}
	logged.Reset()
}

func TestReadJSONUpToAceptaHastaSuLimite(t *testing.T) {
	big := `{"text":"` + strings.Repeat("a", 20<<10) + `"}`
	for limit, accepts := range map[int64]bool{16 << 10: false, 32 << 10: true} {
		var into struct{ Text string }
		w := httptest.NewRecorder()
		got := sale.ReadJSONUpTo(w, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(big)), &into, limit)
		if got != accepts || (!accepts && w.Code != http.StatusBadRequest) {
			t.Errorf("con límite %d: aceptó %v, contestó %d", limit, got, w.Code)
		}
	}
}
