// Package preguntale answers the owner's questions about their own sales, with numbers
// that can be traced back to the module's queries.
package preguntale

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"modulo/kit/sale"
)

// RecordPayment stores a payment of the merchant. It never stores the concept: it is free
// text from the register and could carry names or instructions.
func RecordPayment(ctx context.Context, tx pgx.Tx, paid sale.Payment) error {
	var pointID any
	pointName := ""
	if paid.Point != nil {
		pointID, pointName = paid.Point.ID, paid.Point.Name
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO payments (payment_id, install_id, amount_cents, point_id, point_name, payer_ref, paid_at)
		VALUES ($1, $2, $3, $4, $5,
			CASE WHEN EXISTS (
				SELECT 1 FROM forgotten_payers
				WHERE install_id = $2 AND payer_ref = $6 AND forgotten_at > now() - interval '24 hours'
			) THEN '' ELSE $6 END, $7)
		ON CONFLICT (install_id, payment_id) DO NOTHING`,
		paid.PaymentID, paid.InstallID, paid.AmountCents, pointID, pointName, paid.PayerRef, paid.PaidAt); err != nil {
		return fmt.Errorf("store payment: %w", err)
	}
	return nil
}

// ForgetPayer erases a payer_ref and remembers it for a day, because events arrive out of order.
func ForgetPayer(ctx context.Context, tx pgx.Tx, forgotten sale.Payment) error {
	if forgotten.PayerRef == "" {
		return nil
	}
	if _, err := tx.Exec(ctx, `UPDATE payments SET payer_ref = '' WHERE install_id = $1 AND payer_ref = $2`,
		forgotten.InstallID, forgotten.PayerRef); err != nil {
		return fmt.Errorf("forget payer: %w", err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO forgotten_payers (install_id, payer_ref) VALUES ($1, $2)
		ON CONFLICT (install_id, payer_ref) DO UPDATE SET forgotten_at = now()`,
		forgotten.InstallID, forgotten.PayerRef); err != nil {
		return fmt.Errorf("remember forgotten payer: %w", err)
	}
	return nil
}

// Purge applies what the manifest promises: payer refs for 90 days, payments for 400.
func Purge(ctx context.Context, db *pgxpool.Pool) error {
	for _, q := range []string{
		`UPDATE payments SET payer_ref = '' WHERE payer_ref <> '' AND paid_at < now() - interval '90 days'`,
		`DELETE FROM forgotten_payers WHERE forgotten_at < now() - interval '24 hours'`,
		`DELETE FROM payments WHERE paid_at < now() - interval '400 days'`,
		`DELETE FROM questions WHERE asked_at < now() - interval '400 days'`,
	} {
		if _, err := db.Exec(ctx, q); err != nil {
			return fmt.Errorf("purge: %w", err)
		}
	}
	return nil
}

// PurgeEvery keeps the retention promises on a server that runs for weeks.
func PurgeEvery(ctx context.Context, db *pgxpool.Pool, log *slog.Logger, every time.Duration) {
	ticker := time.NewTicker(every)
	defer ticker.Stop()
	for {
		if err := Purge(ctx, db); err != nil && ctx.Err() == nil {
			log.Error("purge", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
