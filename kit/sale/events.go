package sale

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	PaymentPaid = "payment.paid"
	// PayerForgotten pide borrar lo que el módulo guarda de ese PayerRef.
	PayerForgotten = "payer.forgotten"
	maxEventBody   = 64 << 10
)

// Payment es un pago hecho, como lo cuenta SALE. En PayerForgotten solo vienen InstallID y PayerRef.
type Payment struct {
	InstallID uuid.UUID `json:"install_id"`
	PaymentID uuid.UUID `json:"payment_id"`
	// AmountCents es lo que se cobró de verdad: con una cuenta de prueba no es lo que propuso el módulo.
	AmountCents int64  `json:"amount_cents"`
	Concept     string `json:"concept"`
	// PayerRef va vacío cuando no se sabe quién pagó.
	PayerRef string            `json:"payer_ref"`
	Metadata map[string]string `json:"metadata"`
	// Point es el QR donde se cobró. Nil en PayerForgotten y en pagos de antes del 15 de diciembre de 2026.
	Point  *Point    `json:"point"`
	PaidAt time.Time `json:"-"`
}

// Point es un QR del comercio, como una mesa o una caja. Agrupa por ID: el nombre puede cambiar.
type Point struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

// Apply guarda lo que un módulo hace con un evento, dentro de la transacción que marca el evento como recibido.
type Apply func(ctx context.Context, tx pgx.Tx, paid Payment) error

// Handlers es lo que hace un módulo con cada tipo de evento. Los que no están se dan por recibidos.
type Handlers map[string]Apply

// Receiver atiende los eventos de SALE para un módulo. Uno repetido no cambia nada: los anota en la tabla received_events.
func Receiver(db *pgxpool.Pool, log *slog.Logger, module, secret string, handlers Handlers) (http.Handler, error) {
	verifier, err := newSigner(secret)
	if err != nil {
		return nil, err
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxEventBody))
		if err != nil {
			http.Error(w, "cuerpo ilegible", http.StatusBadRequest)
			return
		}
		if err := verifier.Verify(body, r.Header); err != nil {
			log.Error("evento con firma inválida", "module", module)
			http.Error(w, "firma inválida", http.StatusUnauthorized)
			return
		}
		if err := receive(r.Context(), db, module, body, handlers); err != nil {
			log.Error("no se pudo guardar el evento", "module", module, "error", err)
			http.Error(w, "intenta después", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}), nil
}

func receive(ctx context.Context, db *pgxpool.Pool, module string, body []byte, handlers Handlers) error {
	var event struct {
		ID        string    `json:"id"`
		Type      string    `json:"type"`
		CreatedAt time.Time `json:"created_at"`
		Data      Payment   `json:"data"`
	}
	if err := json.Unmarshal(body, &event); err != nil {
		return fmt.Errorf("leer el evento: %w", err)
	}
	handle, ok := handlers[event.Type]
	if !ok {
		return nil
	}
	event.Data.PaidAt = event.CreatedAt
	return pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `INSERT INTO received_events (module, event_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, module, event.ID)
		if err != nil || tag.RowsAffected() == 0 {
			return err
		}
		return handle(ctx, tx, event.Data)
	})
}
