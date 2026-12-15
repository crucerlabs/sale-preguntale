package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"modulo"
	"modulo/internal/propina"
	"modulo/kit/sale"
	"modulo/migrations"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(log, os.Args[1:]); err != nil {
		log.Error("el módulo se detuvo", "error", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger, args []string) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := sale.OpenDB(ctx, os.Getenv("MODULE_DATABASE_URL"))
	if err != nil {
		return err
	}
	defer db.Close()
	if len(args) > 0 {
		if args[0] != "migrate" {
			return fmt.Errorf("comando desconocido: %s", args[0])
		}
		return sale.Migrate(ctx, db, migrations.FS)
	}

	var manifest struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(modulo.Manifest, &manifest); err != nil {
		return fmt.Errorf("sale.module.json: %w", err)
	}
	origins := sale.Origins{
		Customer: os.Getenv("SALE_ORIGIN"), Team: os.Getenv("SALE_COBROS_ORIGIN"), Merchant: os.Getenv("SALE_NEGOCIO_ORIGIN"),
	}
	coreURL, secret := os.Getenv("SALE_CORE_URL"), os.Getenv("SALE_MODULE_SECRET")
	if coreURL == "" || origins.Customer == "" || origins.Team == "" || origins.Merchant == "" {
		return errors.New("falta SALE_CORE_URL, SALE_ORIGIN, SALE_COBROS_ORIGIN o SALE_NEGOCIO_ORIGIN")
	}
	client, err := sale.NewClient(coreURL, manifest.ID, secret)
	if err != nil {
		return err
	}
	tips := propina.New(db, client, origins, log)
	events, err := sale.Receiver(db, log, manifest.ID, secret, sale.Handlers{sale.PaymentPaid: propina.MarkPaid})
	if err != nil {
		return err
	}
	addr := os.Getenv("MODULE_ADDR")
	log.Info("módulo listo", "module", manifest.ID, "addr", addr)
	return sale.Serve(ctx, addr, sale.Handler(db, log, func(mux *http.ServeMux) {
		mux.HandleFunc("GET /sale.module.json", sale.Manifest(modulo.Manifest))
		mux.HandleFunc("GET /icon.png", sale.Icon(modulo.Icon))
		mux.Handle("GET /ui/{file}", sale.UI())
		mux.Handle("POST /events", events)
		tips.Routes(mux)
	}))
}
