package preguntale

import (
	"embed"
	"html/template"
	"log/slog"
	"net/http"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/jackc/pgx/v5/pgxpool"

	"modulo/kit/sale"
)

//go:embed screens
var files embed.FS

var pages = template.Must(template.ParseFS(files, "screens/*.html"))

type Service struct {
	db      *pgxpool.Pool
	sale    *sale.Client
	origins sale.Origins
	log     *slog.Logger
	// model is nil until the server has an Anthropic API key.
	model *anthropic.Client
	now   func() time.Time
	// DailyQuestions caps what one business asks per day: each question costs.
	DailyQuestions int
}

func New(db *pgxpool.Pool, client *sale.Client, origins sale.Origins, log *slog.Logger, model *anthropic.Client) *Service {
	return &Service{db: db, sale: client, origins: origins, log: log, model: model, now: time.Now, DailyQuestions: 30}
}

// Routes serves the only screen, merchant: everything the business sold is the owner's.
func (s *Service) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /panel", func(w http.ResponseWriter, _ *http.Request) {
		sale.Render(w, s.log, pages, "panel.html", s.origins.Merchant, nil)
	})
	mux.HandleFunc("GET /panel.js", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, files, "screens/panel.js")
	})
	mux.HandleFunc("GET /panel/overview", s.sale.AsMerchant(s.log, s.overview))
	s.questionRoutes(mux)
}

type overview struct {
	Payments        int64      `json:"payments"`
	Since           *time.Time `json:"since"`
	TestAmountCents int64      `json:"test_amount_cents"`
	CanAnswer       bool       `json:"can_answer"`
	LeftToday       int        `json:"left_today"`
	Recent          []question `json:"recent"`
}

func (s *Service) overview(w http.ResponseWriter, r *http.Request, merchant sale.Merchant) {
	ctx, install := r.Context(), merchant.InstallID
	out := overview{TestAmountCents: merchant.TestAmountCents, CanAnswer: s.model != nil}
	if err := s.db.QueryRow(ctx, `SELECT count(*), min(paid_at) FROM payments WHERE install_id = $1`,
		install).Scan(&out.Payments, &out.Since); err != nil {
		s.fail(w, "read overview", err)
		return
	}
	used, err := s.usedToday(ctx, s.db, install)
	if err != nil {
		s.fail(w, "read overview", err)
		return
	}
	out.LeftToday = max(0, s.DailyQuestions-used)
	if out.Recent, err = s.recentQuestions(ctx, install); err != nil {
		s.fail(w, "read overview", err)
		return
	}
	sale.Reply(w, http.StatusOK, out)
}

func (s *Service) fail(w http.ResponseWriter, what string, err error) {
	s.log.Error(what, "error", err)
	sale.ReplyError(w, http.StatusInternalServerError, "Algo falló. Intenta otra vez.")
}
