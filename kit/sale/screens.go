package sale

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"html/template"
	"log/slog"
	"net/http"
	"strings"

	"github.com/google/uuid"
)

const (
	maxBody = 16 << 10
	// brokenScreen es lo que lee la persona cuando el módulo usa un pase donde no va: volver a abrir no lo arregla.
	brokenScreen = "Esta pantalla tiene un error. Avísale al comercio."
)

//go:embed ui/sale.css ui/sale.js
var ui embed.FS

// Origins son las tres apps de SALE. Cada pantalla solo se puede abrir desde la suya.
type Origins struct {
	// Customer es SALE, donde paga el cliente.
	Customer string
	// Team es SALE Cobros.
	Team string
	// Merchant es SALE Negocio.
	Merchant string
}

// UI sirve sale.css y sale.js, los estilos y las funciones que comparten las pantallas.
func UI() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, ui, "ui/"+r.PathValue("file"))
	})
}

// Render dibuja una pantalla que solo se puede abrir desde origin. La plantilla recibe .SaleOrigin además de data.
func Render(w http.ResponseWriter, log *slog.Logger, pages *template.Template, page, origin string, data map[string]any) {
	if data == nil {
		data = map[string]any{}
	}
	data["SaleOrigin"] = origin
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Security-Policy", "default-src 'self'; object-src 'none'; base-uri 'none'; form-action 'none'; frame-ancestors "+origin)
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	if err := pages.ExecuteTemplate(w, page, data); err != nil {
		log.Error("dibujar la pantalla", "page", page, "error", err)
	}
}

// InstallID lee de la dirección para qué comercio se abrió la pantalla. No prueba nada: solo sirve para enseñar lo público.
func InstallID(r *http.Request) (uuid.UUID, error) {
	return uuid.Parse(r.URL.Query().Get("install_id"))
}

// Pass es el pase que manda sale.js en cada solicitud.
func Pass(r *http.Request) string {
	pass, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	return pass
}

// AsMerchant le pregunta a SALE en cada solicitud: cerrar sesión o apagar el módulo cierra también la configuración.
func (c *Client) AsMerchant(log *slog.Logger, next func(http.ResponseWriter, *http.Request, Merchant)) http.HandlerFunc {
	return as(log, MerchantScreen, c.CheckMerchant, "Tu sesión venció. Vuelve a abrir el módulo desde tu panel.", next)
}

// AsTeam le pregunta a SALE en cada solicitud de la pantalla team: si esa persona cierra sesión o pierde el permiso de cobrar, ya no entra.
func (c *Client) AsTeam(log *slog.Logger, next func(http.ResponseWriter, *http.Request, Team)) http.HandlerFunc {
	return as(log, TeamScreen, c.CheckTeam, "Tu sesión venció. Vuelve a abrir el módulo desde SALE Cobros.", next)
}

// AsCustomer le pregunta a SALE en cada solicitud de la pantalla customer. No dice quién paga: solo en qué QR está.
func (c *Client) AsCustomer(log *slog.Logger, next func(http.ResponseWriter, *http.Request, Customer)) http.HandlerFunc {
	return as(log, CustomerScreen, c.CheckCustomer, "Pasó mucho tiempo. Vuelve a escanear el QR.", next)
}

func as[T any](log *slog.Logger, screen Screen, check func(context.Context, string) (T, error), expired string, next func(http.ResponseWriter, *http.Request, T)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		who, err := check(r.Context(), Pass(r))
		var rejected *RejectedError
		switch {
		case errors.Is(err, ErrWrongScreen):
			log.Error("llegó el pase de otra pantalla a una ruta de "+string(screen)+": cada pantalla revisa su pase en sus propias rutas", "error", err)
			ReplyError(w, http.StatusInternalServerError, brokenScreen)
		case errors.As(err, &rejected):
			ReplyError(w, http.StatusUnauthorized, expired)
		case err != nil:
			log.Error("revisar el pase", "screen", screen, "error", err)
			ReplyError(w, http.StatusBadGateway, "No pudimos abrir el módulo. Intenta otra vez.")
		default:
			next(w, r, who)
		}
	}
}

// ReplyProposal contesta lo que devolvió ProposeFrom, como lo espera propose de sale.js.
func ReplyProposal(w http.ResponseWriter, log *slog.Logger, proposalID string, err error) {
	var rejected *RejectedError
	switch {
	case errors.Is(err, ErrWrongScreen):
		log.Error("se propuso con el pase de otra pantalla: cada pantalla propone con la suya, en sus propias rutas", "error", err)
		ReplyError(w, http.StatusInternalServerError, brokenScreen)
	case errors.As(err, &rejected):
		ReplyError(w, http.StatusConflict, rejected.Message)
	case err != nil:
		log.Error("proponer", "error", err)
		ReplyError(w, http.StatusBadGateway, "No pudimos preparar tu pedido. Intenta otra vez.")
	default:
		Reply(w, http.StatusCreated, map[string]string{"proposal_id": proposalID})
	}
}

// ReadJSON lee un cuerpo de hasta 16 KiB. Si no se entiende, ya contestó el error.
func ReadJSON(w http.ResponseWriter, r *http.Request, into any) bool {
	return ReadJSONUpTo(w, r, into, maxBody)
}

// ReadJSONUpTo es ReadJSON para cuerpos más grandes, como una lista que se importa: limit en bytes.
func ReadJSONUpTo(w http.ResponseWriter, r *http.Request, into any, limit int64) bool {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, limit)).Decode(into); err != nil {
		ReplyError(w, http.StatusBadRequest, "No entendimos la solicitud.")
		return false
	}
	return true
}

// ReplyError contesta con un mensaje que la persona va a leer.
func ReplyError(w http.ResponseWriter, status int, message string) {
	Reply(w, status, map[string]string{"error": message})
}

func Reply(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
