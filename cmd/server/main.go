package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"

	"modulo"
	"modulo/internal/fakemodel"
	"modulo/internal/preguntale"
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

// model is the Anthropic client, or nil without a key: the screen then says it cannot answer yet.
// In development, without a key, it talks to a scripted fake that costs nothing.
func model(log *slog.Logger) *anthropic.Client {
	opts := []option.RequestOption{option.WithRequestTimeout(30 * time.Second), option.WithMaxRetries(2)}
	switch {
	case os.Getenv("ANTHROPIC_API_KEY") != "":
	case os.Getenv("MODULE_FAKE_MODEL") == "1":
		log.Warn("no ANTHROPIC_API_KEY: the development fake model answers")
		fake := httptest.NewServer(&fakemodel.Handler{})
		opts = append(opts, option.WithBaseURL(fake.URL), option.WithAPIKey("fake"))
	default:
		log.Warn("no ANTHROPIC_API_KEY: questions cannot be answered")
		return nil
	}
	client := anthropic.NewClient(opts...)
	return &client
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
	ask := preguntale.New(db, client, origins, log, model(log))
	if n, err := strconv.Atoi(os.Getenv("MODULE_QUESTIONS_PER_DAY")); err == nil && n > 0 {
		ask.DailyQuestions = n
	}
	go preguntale.PurgeEvery(ctx, db, log, 6*time.Hour)
	events, err := sale.Receiver(db, log, manifest.ID, secret, sale.Handlers{
		sale.PaymentPaid:    preguntale.RecordPayment,
		sale.PayerForgotten: preguntale.ForgetPayer,
	})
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
		ask.Routes(mux)
	}))
}
