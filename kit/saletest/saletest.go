// Package saletest prueba un módulo sin SALE: una base aparte, eventos firmados y un SALE falso.
// No sustituye a `make conforme` ni a `make e2e`, que usan SALE de verdad.
package saletest

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	standardwebhooks "github.com/standard-webhooks/standard-webhooks/libraries/go"

	"modulo/kit/sale"
)

const Secret = "whsec_c2VjcmV0by1wdWJsaWNvLWRlLWRlc2Fycm9sbG8="

// DB da a cada prueba su propia base vacía, ya migrada.
func DB(t *testing.T, migrations fs.FS) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("MODULE_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("falta MODULE_TEST_DATABASE_URL; usa make test")
	}
	ctx := context.Background()
	admin, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(admin.Close)
	schema := "test_" + strings.ToLower(rand.Text())
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = admin.Exec(ctx, "DROP SCHEMA "+schema+" CASCADE") })
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	db, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	if err := sale.Migrate(ctx, db, migrations); err != nil {
		t.Fatal(err)
	}
	return db
}

// Core es un SALE falso: revisa la firma, guarda lo que le propusieron y contesta de quién es el pase.
type Core struct {
	*httptest.Server

	mu        sync.Mutex
	proposals []sale.Proposal
	merchant  *sale.Merchant
	team      *sale.Team
	customer  *sale.Customer
	rejection string
}

func NewCore(t *testing.T) *Core {
	t.Helper()
	verifier, err := standardwebhooks.NewWebhook(Secret)
	if err != nil {
		t.Fatal(err)
	}
	core := &Core{}
	core.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if err := verifier.Verify(body, r.Header); err != nil {
			t.Errorf("solicitud mal firmada: %v", err)
		}
		core.mu.Lock()
		defer core.mu.Unlock()
		if strings.HasSuffix(r.URL.Path, "/sessions") {
			core.answerSession(w, body)
			return
		}
		core.answerProposal(w, body)
	}))
	t.Cleanup(core.Close)
	return core
}

func (c *Core) answerSession(w http.ResponseWriter, body []byte) {
	var in struct {
		Screen sale.Screen `json:"screen"`
	}
	_ = json.Unmarshal(body, &in)
	switch in.Screen {
	case sale.TeamScreen:
		replySession(w, c.team)
	case sale.CustomerScreen:
		replySession(w, c.customer)
	default:
		replySession(w, c.merchant)
	}
}

func replySession[T any](w http.ResponseWriter, session *T) {
	if session == nil {
		reject(w, http.StatusConflict, "Pasó mucho tiempo. Abre esta pantalla otra vez.")
		return
	}
	sale.Reply(w, http.StatusOK, session)
}

func (c *Core) answerProposal(w http.ResponseWriter, body []byte) {
	if c.rejection != "" {
		reject(w, http.StatusConflict, c.rejection)
		return
	}
	var proposal sale.Proposal
	_ = json.Unmarshal(body, &proposal)
	c.proposals = append(c.proposals, proposal)
	sale.Reply(w, http.StatusCreated, map[string]string{"proposal_id": uuid.NewString()})
}

func reject(w http.ResponseWriter, status int, message string) {
	sale.Reply(w, status, map[string]any{"error": map[string]string{"code": "prueba", "message": message}})
}

// Client firma como el módulo, contra este SALE.
func (c *Core) Client(t *testing.T, module string) *sale.Client {
	t.Helper()
	client, err := sale.NewClient(c.URL, module, Secret)
	if err != nil {
		t.Fatal(err)
	}
	return client
}

// Proposals son las que ha recibido, en orden.
func (c *Core) Proposals() []sale.Proposal {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]sale.Proposal(nil), c.proposals...)
}

// SignIn hace que cualquier pase de la pantalla merchant sea de ese comercio; nil, que ninguno valga.
func (c *Core) SignIn(merchant *sale.Merchant) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.merchant = merchant
}

// SignInTeam hace lo mismo con los pases de la pantalla team.
func (c *Core) SignInTeam(team *sale.Team) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.team = team
}

// OpenAsCustomer hace lo mismo con los pases de la pantalla customer.
func (c *Core) OpenAsCustomer(customer *sale.Customer) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.customer = customer
}

// Reject hace que rechace las propuestas con ese mensaje.
func (c *Core) Reject(message string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.rejection = message
}

// SendEvent le manda al módulo un evento firmado y devuelve lo que contestó. Repetir id es reenviar el mismo evento.
func SendEvent(t *testing.T, receiver http.Handler, id, kind string, data sale.Payment) (status int) {
	t.Helper()
	body, err := json.Marshal(map[string]any{"id": id, "type": kind, "created_at": time.Now().UTC(), "data": data})
	if err != nil {
		t.Fatal(err)
	}
	signer, err := standardwebhooks.NewWebhook(Secret)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	signature, err := signer.Sign(id, now, body)
	if err != nil {
		t.Fatal(err)
	}
	r, w := httptest.NewRequest(http.MethodPost, "/events", strings.NewReader(string(body))), httptest.NewRecorder()
	r.Header.Set(standardwebhooks.HeaderWebhookID, id)
	r.Header.Set(standardwebhooks.HeaderWebhookTimestamp, strconv.FormatInt(now.Unix(), 10))
	r.Header.Set(standardwebhooks.HeaderWebhookSignature, signature)
	receiver.ServeHTTP(w, r)
	return w.Code
}
