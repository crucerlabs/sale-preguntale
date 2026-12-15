package preguntale

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"modulo/kit/sale"
)

const (
	maxQuestion   = 300
	answerTimeout = 90 * time.Second
	// A wait answers before ui/sale.js gives up on the request (20 s).
	longestWait = 15 * time.Second
	// A question still pending after this lost its worker, for example in a restart.
	abandonedAfter = 2 * time.Minute
)

type question struct {
	ID         uuid.UUID       `json:"id"`
	AskedAt    time.Time       `json:"asked_at"`
	Question   string          `json:"question"`
	Status     string          `json:"status"`
	Answer     string          `json:"answer"`
	Unverified []string        `json:"unverified"`
	Steps      json.RawMessage `json:"steps"`
}

func (s *Service) questionRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /panel/questions", s.sale.AsMerchant(s.log, s.askQuestion))
	mux.HandleFunc("GET /panel/questions/{id}", s.sale.AsMerchant(s.log, s.waitForAnswer))
}

func (s *Service) askQuestion(w http.ResponseWriter, r *http.Request, merchant sale.Merchant) {
	var in struct {
		Question string `json:"question"`
	}
	if !sale.ReadJSON(w, r, &in) {
		return
	}
	text := strings.TrimSpace(in.Question)
	if text == "" || utf8.RuneCountInString(text) > maxQuestion {
		sale.ReplyError(w, http.StatusBadRequest, fmt.Sprintf("Escribe tu pregunta, de hasta %d letras.", maxQuestion))
		return
	}
	if s.model == nil {
		sale.ReplyError(w, http.StatusServiceUnavailable, "Todavía no puedo contestar. Intenta más tarde.")
		return
	}
	id, err := s.saveQuestion(r.Context(), merchant.InstallID, text)
	if errors.Is(err, errBusy) {
		sale.ReplyError(w, http.StatusConflict, "Todavía estoy contestando tu pregunta anterior.")
		return
	}
	if errors.Is(err, errDailyLimit) {
		sale.ReplyError(w, http.StatusTooManyRequests, fmt.Sprintf("Ya hiciste las %d preguntas de hoy. Mañana sigo.", s.DailyQuestions))
		return
	}
	if err != nil {
		s.fail(w, "save question", err)
		return
	}
	go s.answer(merchant.InstallID, id, text)
	sale.Reply(w, http.StatusAccepted, map[string]any{"id": id})
}

var (
	errDailyLimit = errors.New("daily question limit reached")
	errBusy       = errors.New("a question is still pending")
)

// saveQuestion counts today's questions and stores the new one in one transaction, so two
// questions at once cannot both take the last slot.
func (s *Service) saveQuestion(ctx context.Context, install uuid.UUID, text string) (uuid.UUID, error) {
	id := uuid.New()
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext($1::text))`, install); err != nil {
			return err
		}
		var pending bool
		if err := tx.QueryRow(ctx, `
			SELECT EXISTS (SELECT FROM questions WHERE install_id = $1 AND status = 'pending' AND asked_at > now() - $2::interval)`,
			install, abandonedAfter.String()).Scan(&pending); err != nil {
			return err
		}
		if pending {
			return errBusy
		}
		used, err := s.usedToday(ctx, tx, install)
		if err != nil {
			return err
		}
		if used >= s.DailyQuestions {
			return errDailyLimit
		}
		_, err = tx.Exec(ctx, `INSERT INTO questions (id, install_id, question) VALUES ($1, $2, $3)`, id, install, text)
		return err
	})
	return id, err
}

type querier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// usedToday counts the questions of the Mexico City day, failed ones too: each one costs.
func (s *Service) usedToday(ctx context.Context, db querier, install uuid.UUID) (int, error) {
	var n int
	err := db.QueryRow(ctx, `
		SELECT count(*) FROM questions
		WHERE install_id = $1
			AND asked_at >= date_trunc('day', now() AT TIME ZONE '`+zone+`') AT TIME ZONE '`+zone+`'`,
		install).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("count questions: %w", err)
	}
	return n, nil
}

func (s *Service) answer(install, id uuid.UUID, text string) {
	ctx, cancel := context.WithTimeout(context.Background(), answerTimeout)
	defer cancel()
	ans, err := Ask(ctx, *s.model, NewBusiness(s.db, install, s.now()), text)
	// The answer is stored even when the model used up the whole timeout.
	store, cancelStore := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelStore()
	steps, _ := json.Marshal(ans.Steps)
	status := "answered"
	if err != nil {
		s.log.Error("answer question", "install_id", install, "error", err)
		status = "failed"
	}
	if ans.Unverified == nil {
		ans.Unverified = []string{}
	}
	if _, err := s.db.Exec(store, `
		UPDATE questions SET status = $3, answer = $4, unverified = $5, steps = $6, input_tokens = $7, output_tokens = $8
		WHERE id = $1 AND install_id = $2`,
		id, install, status, ans.Text, ans.Unverified, steps, ans.InputTokens, ans.OutputTokens); err != nil {
		s.log.Error("store answer", "install_id", install, "error", err)
	}
}

// waitForAnswer holds the request until the answer is ready or longestWait passes. On Cloud
// Run the instance only gets CPU while a request is open, so the screen keeps one open.
func (s *Service) waitForAnswer(w http.ResponseWriter, r *http.Request, merchant sale.Merchant) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	deadline := time.Now().Add(longestWait)
	for {
		q, err := s.question(r.Context(), merchant.InstallID, id)
		if errors.Is(err, pgx.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		if err != nil {
			s.fail(w, "read question", err)
			return
		}
		if q.Status == "pending" && time.Since(q.AskedAt) > abandonedAfter {
			q.Status = "failed"
			_, _ = s.db.Exec(r.Context(), `UPDATE questions SET status = 'failed' WHERE id = $1 AND status = 'pending'`, id)
		}
		if q.Status != "pending" || time.Now().After(deadline) {
			sale.Reply(w, http.StatusOK, q)
			return
		}
		select {
		case <-r.Context().Done():
			return
		case <-time.After(400 * time.Millisecond):
		}
	}
}

func (s *Service) question(ctx context.Context, install, id uuid.UUID) (question, error) {
	var q question
	err := s.db.QueryRow(ctx, `
		SELECT id, asked_at, question, status, answer, unverified, steps FROM questions
		WHERE id = $1 AND install_id = $2`, id, install).
		Scan(&q.ID, &q.AskedAt, &q.Question, &q.Status, &q.Answer, &q.Unverified, &q.Steps)
	return q, err
}

func (s *Service) recentQuestions(ctx context.Context, install uuid.UUID) ([]question, error) {
	rows, err := s.db.Query(ctx, `
		SELECT id, asked_at, question, status, answer, unverified, steps FROM questions
		WHERE install_id = $1 AND status = 'answered' ORDER BY asked_at DESC LIMIT 10`, install)
	if err != nil {
		return nil, fmt.Errorf("recent questions: %w", err)
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (question, error) {
		var q question
		err := row.Scan(&q.ID, &q.AskedAt, &q.Question, &q.Status, &q.Answer, &q.Unverified, &q.Steps)
		return q, err
	})
}
