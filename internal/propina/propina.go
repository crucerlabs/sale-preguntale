// Package propina es el módulo de ejemplo: suma a la cuenta la propina que elija quien paga.
package propina

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"modulo/kit/sale"
)

const (
	maxBillCents = 10_000_000
	maxPercent   = 100
	maxPercents  = 4
)

var (
	ErrInvalidBill     = errors.New("la cuenta o la propina no son válidas")
	ErrInvalidPercents = errors.New("los porcentajes no son válidos")

	defaultPercents = []int{10, 15, 20}
)

type Service struct {
	db      *pgxpool.Pool
	sale    *sale.Client
	origins sale.Origins
	log     *slog.Logger
}

func New(db *pgxpool.Pool, client *sale.Client, origins sale.Origins, log *slog.Logger) *Service {
	return &Service{db: db, sale: client, origins: origins, log: log}
}

type Bill struct {
	InstallID uuid.UUID `json:"install_id"`
	BillCents int64     `json:"bill_cents"`
	// Percent es cero si no deja propina.
	Percent int `json:"percent"`
}

// Propose calcula la propina con los porcentajes del comercio, nunca con un total que mande el navegador.
func (s *Service) Propose(ctx context.Context, screen sale.Screen, pass string, bill Bill) (proposalID string, err error) {
	percents, err := s.Percents(ctx, bill.InstallID)
	if err != nil {
		return "", err
	}
	if bill.BillCents < 1 || bill.BillCents > maxBillCents || (bill.Percent != 0 && !slices.Contains(percents, bill.Percent)) {
		return "", ErrInvalidBill
	}
	tipCents := tipOf(bill.BillCents, bill.Percent)
	id := uuid.New()
	proposalID, err = s.sale.ProposeFrom(ctx, screen, sale.Proposal{
		SessionToken: pass, InstallID: bill.InstallID, AmountCents: bill.BillCents + tipCents,
		Concept: conceptOf(bill.Percent), Metadata: map[string]string{"tip_id": id.String()},
	})
	if err != nil {
		return "", err
	}
	// Se guarda cuando SALE ya revisó el pase: si no, cualquiera podría llenar la base.
	if _, err := s.db.Exec(ctx, `INSERT INTO tips (id, install_id, bill_cents, tip_cents) VALUES ($1, $2, $3, $4)`,
		id, bill.InstallID, bill.BillCents, tipCents); err != nil {
		return "", fmt.Errorf("guardar la cuenta: %w", err)
	}
	return proposalID, nil
}

// tipOf redondea al centavo más cercano.
func tipOf(billCents int64, percent int) int64 { return (billCents*int64(percent) + 50) / 100 }

func conceptOf(percent int) string {
	if percent == 0 {
		return "Cuenta"
	}
	return fmt.Sprintf("Cuenta con %d%% de propina", percent)
}

// MarkPaid anota el pago en la cuenta que lo propuso.
func MarkPaid(ctx context.Context, tx pgx.Tx, paid sale.Payment) error {
	id, err := uuid.Parse(paid.Metadata["tip_id"])
	if err != nil {
		return nil
	}
	if _, err := tx.Exec(ctx, `UPDATE tips SET payment_id = $3, paid_at = $4 WHERE id = $1 AND install_id = $2 AND paid_at IS NULL`,
		id, paid.InstallID, paid.PaymentID, paid.PaidAt); err != nil {
		return fmt.Errorf("anotar el pago: %w", err)
	}
	return nil
}

// Percents son los que ofrece el comercio, de menor a mayor.
func (s *Service) Percents(ctx context.Context, install uuid.UUID) (percents []int, err error) {
	err = s.db.QueryRow(ctx, `SELECT percents FROM tip_settings WHERE install_id = $1`, install).Scan(&percents)
	if errors.Is(err, pgx.ErrNoRows) {
		return defaultPercents, nil
	}
	if err != nil {
		return nil, fmt.Errorf("leer los porcentajes: %w", err)
	}
	return percents, nil
}

func (s *Service) SetPercents(ctx context.Context, install uuid.UUID, percents []int) error {
	percents = slices.Compact(slices.Sorted(slices.Values(percents)))
	if len(percents) == 0 || len(percents) > maxPercents || percents[0] < 1 || percents[len(percents)-1] > maxPercent {
		return ErrInvalidPercents
	}
	if _, err := s.db.Exec(ctx, `
		INSERT INTO tip_settings (install_id, percents) VALUES ($1, $2)
		ON CONFLICT (install_id) DO UPDATE SET percents = excluded.percents`, install, percents); err != nil {
		return fmt.Errorf("guardar los porcentajes: %w", err)
	}
	return nil
}

// Earned es la propina de las cuentas ya pagadas.
func (s *Service) Earned(ctx context.Context, install uuid.UUID) (cents int64, err error) {
	err = s.db.QueryRow(ctx, `SELECT coalesce(sum(tip_cents), 0)::bigint FROM tips WHERE install_id = $1 AND paid_at IS NOT NULL`, install).Scan(&cents)
	if err != nil {
		return 0, fmt.Errorf("sumar las propinas: %w", err)
	}
	return cents, nil
}
