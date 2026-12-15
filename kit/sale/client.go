// Package sale conecta un módulo con SALE: propone montos, revisa pases, recibe eventos y sirve pantallas.
package sale

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"
	standardwebhooks "github.com/standard-webhooks/standard-webhooks/libraries/go"
)

const coreTimeout = 10 * time.Second

// ErrWrongScreen es un error del módulo, no de la persona: usó el pase de una pantalla en las rutas de otra.
var ErrWrongScreen = errors.New("SALE rechazó el pase: es de otra pantalla del módulo (kit/contract/screens.md)")

// RejectedError trae un mensaje de SALE que sí se le puede mostrar a la persona.
type RejectedError struct{ Message string }

func (e *RejectedError) Error() string { return "SALE rechazó la solicitud: " + e.Message }

// Client firma lo que manda un módulo.
type Client struct {
	module string
	url    string
	signer *standardwebhooks.Webhook
	http   *http.Client
}

func NewClient(coreURL, module, secret string) (*Client, error) {
	signer, err := newSigner(secret)
	if err != nil {
		return nil, err
	}
	return &Client{module: module, url: coreURL, signer: signer, http: &http.Client{Timeout: coreTimeout}}, nil
}

func newSigner(secret string) (*standardwebhooks.Webhook, error) {
	signer, err := standardwebhooks.NewWebhook(secret)
	if err != nil {
		return nil, errors.New("el secreto del módulo no es válido")
	}
	return signer, nil
}

// Screen es la pantalla que abrió el pase. SALE rechaza el de cualquier otra con ErrWrongScreen.
type Screen string

const (
	CustomerScreen Screen = "customer"
	TeamScreen     Screen = "team"
	MerchantScreen Screen = "merchant"
)

type Proposal struct {
	SessionToken string    `json:"session_token"`
	InstallID    uuid.UUID `json:"install_id"`
	// Screen la pone ProposeFrom.
	Screen      Screen            `json:"screen"`
	AmountCents int64             `json:"amount_cents"`
	Concept     string            `json:"concept"`
	Metadata    map[string]string `json:"metadata"`
}

// ProposeFrom registra el monto en SALE diciendo desde qué pantalla, customer o team, y devuelve el
// identificador que el navegador puede llevar. Así lo que solo da el equipo no lo pide quien paga con su pase.
func (c *Client) ProposeFrom(ctx context.Context, screen Screen, p Proposal) (id string, err error) {
	p.Screen = screen
	var out struct {
		ProposalID string `json:"proposal_id"`
	}
	err = c.post(ctx, "proposals", p, &out)
	return out.ProposalID, err
}

// Merchant es el dueño, en la pantalla merchant.
type Merchant struct {
	InstallID uuid.UUID `json:"install_id"`
	// TestAmountCents es lo que se cobra por cada pedido con una cuenta de prueba; cero, su total.
	TestAmountCents int64 `json:"test_amount_cents"`
}

// Team es quien cobra, en la pantalla team, en ese QR.
type Team struct {
	InstallID       uuid.UUID `json:"install_id"`
	TestAmountCents int64     `json:"test_amount_cents"`
	Point           Point     `json:"point"`
	// Member es siempre el mismo para esa persona en esta instalación: guárdalo en lo que cree.
	Member Member `json:"member"`
}

// Member reconoce a alguien del equipo sin decir quién es.
type Member struct {
	ID string `json:"id"`
}

// Customer es quien paga, en la pantalla customer. SALE nunca dice quién es: solo en qué QR está.
type Customer struct {
	InstallID       uuid.UUID `json:"install_id"`
	TestAmountCents int64     `json:"test_amount_cents"`
	Point           Point     `json:"point"`
}

// CheckMerchant le pregunta a SALE de quién es el pase del dueño. Uno vencido o inventado es un RejectedError.
func (c *Client) CheckMerchant(ctx context.Context, sessionToken string) (merchant Merchant, err error) {
	return merchant, c.checkSession(ctx, MerchantScreen, sessionToken, &merchant)
}

// CheckTeam hace lo mismo con el pase del equipo. Deja de servir en cuanto esa persona cierra sesión o pierde el permiso de cobrar.
func (c *Client) CheckTeam(ctx context.Context, sessionToken string) (team Team, err error) {
	return team, c.checkSession(ctx, TeamScreen, sessionToken, &team)
}

// CheckCustomer hace lo mismo con el pase de quien paga.
func (c *Client) CheckCustomer(ctx context.Context, sessionToken string) (customer Customer, err error) {
	return customer, c.checkSession(ctx, CustomerScreen, sessionToken, &customer)
}

func (c *Client) checkSession(ctx context.Context, screen Screen, sessionToken string, out any) error {
	return c.post(ctx, "sessions", map[string]string{"session_token": sessionToken, "screen": string(screen)}, out)
}

func (c *Client) post(ctx context.Context, path string, in, out any) error {
	body, err := json.Marshal(in)
	if err != nil {
		return err
	}
	request, err := c.signedRequest(ctx, path, body)
	if err != nil {
		return err
	}
	response, err := c.http.Do(request)
	if err != nil {
		return fmt.Errorf("llamar a SALE: %w", err)
	}
	defer response.Body.Close()
	answer := json.NewDecoder(io.LimitReader(response.Body, 64<<10))
	if response.StatusCode/100 != 2 {
		return rejection(response.StatusCode, answer)
	}
	if err := answer.Decode(out); err != nil {
		return fmt.Errorf("leer la respuesta de SALE: %w", err)
	}
	return nil
}

func rejection(status int, answer *json.Decoder) error {
	var out struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := answer.Decode(&out); err != nil {
		return fmt.Errorf("leer la respuesta de SALE (%d): %w", status, err)
	}
	if out.Error.Code == "wrong_screen" {
		return ErrWrongScreen
	}
	// 401 y 403 son del módulo, por su firma o por estar suspendido: la persona no los puede corregir.
	if status/100 == 4 && status != http.StatusUnauthorized && status != http.StatusForbidden {
		return &RejectedError{Message: out.Error.Message}
	}
	return fmt.Errorf("SALE respondió %d: %s", status, out.Error.Message)
}

func (c *Client) signedRequest(ctx context.Context, path string, body []byte) (*http.Request, error) {
	url := c.url + "/modules/v1/" + c.module + "/" + path
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	id, now := "msg_"+uuid.NewString(), time.Now()
	signature, err := c.signer.Sign(id, now, body)
	if err != nil {
		return nil, err
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set(standardwebhooks.HeaderWebhookID, id)
	request.Header.Set(standardwebhooks.HeaderWebhookTimestamp, strconv.FormatInt(now.Unix(), 10))
	request.Header.Set(standardwebhooks.HeaderWebhookSignature, signature)
	return request, nil
}
