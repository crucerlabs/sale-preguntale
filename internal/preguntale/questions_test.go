package preguntale_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/google/uuid"

	"modulo/internal/fakemodel"
	"modulo/internal/preguntale"
	"modulo/kit/sale"
	"modulo/kit/saletest"
	"modulo/migrations"
)

type asking struct {
	module
	model *fakemodel.Handler
}

func newAsking(t *testing.T) asking {
	t.Helper()
	fake := &fakemodel.Handler{}
	server := httptest.NewServer(fake)
	t.Cleanup(server.Close)
	client := anthropic.NewClient(option.WithBaseURL(server.URL), option.WithAPIKey("test"), option.WithMaxRetries(0))

	db, core := saletest.DB(t, migrations.FS), saletest.NewCore(t)
	routes := http.NewServeMux()
	origins := sale.Origins{Customer: "https://sale.example", Team: "https://cobros.example", Merchant: "https://negocio.example"}
	preguntale.New(db, core.Client(t, "preguntale"), origins, slog.New(slog.DiscardHandler), &client).Routes(routes)
	return asking{module: module{core: core, db: db, routes: routes}, model: fake}
}

func (a asking) ask(t *testing.T, install uuid.UUID, question string) *httptest.ResponseRecorder {
	t.Helper()
	a.core.SignIn(&sale.Merchant{InstallID: install})
	body, _ := json.Marshal(map[string]string{"question": question})
	r := httptest.NewRequest(http.MethodPost, "/panel/questions", bytes.NewReader(body))
	r.Header.Set("Authorization", "Bearer pase")
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	a.routes.ServeHTTP(w, r)
	return w
}

type answer struct {
	Status     string
	Answer     string
	Unverified []string
	Steps      []struct{ Tool string }
}

// answerOf asks and waits for the answer, as the screen does.
func (a asking) answerOf(t *testing.T, install uuid.UUID, question string) answer {
	t.Helper()
	w := a.ask(t, install, question)
	if w.Code != http.StatusAccepted {
		t.Fatalf("ask: %d %s", w.Code, w.Body)
	}
	var created struct{ ID string }
	_ = json.Unmarshal(w.Body.Bytes(), &created)
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		got := a.get(t, install, "/panel/questions/"+created.ID)
		var ans answer
		_ = json.Unmarshal(got.Body.Bytes(), &ans)
		if got.Code != http.StatusOK {
			t.Fatalf("wait: %d %s", got.Code, got.Body)
		}
		if ans.Status != "pending" {
			return ans
		}
	}
	t.Fatal("no answer in 20 s")
	return answer{}
}

func TestAnAnswerUsesTheBusinessNumbersAndSaysHow(t *testing.T) {
	a := newAsking(t)
	install := uuid.New()
	s := seed{db: a.db, install: install}
	s.pay(t, time.Now().Add(-time.Hour).UTC().Format(time.RFC3339), 123450, caja, "Caja", "")
	s.pay(t, time.Now().Add(-time.Hour).UTC().Format(time.RFC3339), 10000, caja, "Caja", "")

	got := a.answerOf(t, install, "¿Cuánto llevo vendido?")
	if got.Status != "answered" || !strings.Contains(got.Answer, "$1,334.50 en 2 cobros") || len(got.Unverified) != 0 {
		t.Fatalf("answer = %+v", got)
	}
	if len(got.Steps) != 2 || got.Steps[0].Tool != "resumen" || got.Steps[1].Tool != "ventas" {
		t.Errorf("steps = %+v", got.Steps)
	}
}

func TestAnInventedNumberGoesBackOnceAndThenIsFlagged(t *testing.T) {
	a := newAsking(t)
	got := a.answerOf(t, uuid.New(), "inventa algo")
	if got.Status != "answered" || len(got.Unverified) == 0 || got.Unverified[0] != "98,765.43" {
		t.Fatalf("answer = %+v", got)
	}
	// resumen, ventas, the first answer and the retry.
	if n := a.model.Requests.Load(); n != 4 {
		t.Errorf("model calls = %d, want 4", n)
	}
}

func TestARefusalFails(t *testing.T) {
	a := newAsking(t)
	if got := a.answerOf(t, uuid.New(), "rechaza esto"); got.Status != "failed" {
		t.Fatalf("answer = %+v", got)
	}
}

func TestAnotherMerchantCannotReadTheAnswer(t *testing.T) {
	a := newAsking(t)
	w := a.ask(t, uuid.New(), "¿Cuánto llevo?")
	var created struct{ ID string }
	_ = json.Unmarshal(w.Body.Bytes(), &created)
	if got := a.get(t, uuid.New(), "/panel/questions/"+created.ID); got.Code != http.StatusNotFound {
		t.Fatalf("another merchant got %d", got.Code)
	}
}

func TestQuestionsAreLimited(t *testing.T) {
	a := newAsking(t)
	install := uuid.New()
	if w := a.ask(t, install, strings.Repeat("a", 301)); w.Code != http.StatusBadRequest {
		t.Errorf("a 301-letter question got %d", w.Code)
	}
	if w := a.ask(t, install, "   "); w.Code != http.StatusBadRequest {
		t.Errorf("an empty question got %d", w.Code)
	}
	if _, err := a.db.Exec(t.Context(), `
		INSERT INTO questions (id, install_id, question, status)
		SELECT gen_random_uuid(), $1, 'antes', 'answered' FROM generate_series(1, 30)`, install); err != nil {
		t.Fatal(err)
	}
	w := a.ask(t, install, "¿Una más?")
	if w.Code != http.StatusTooManyRequests || !strings.Contains(w.Body.String(), "Mañana sigo") {
		t.Errorf("question 31 got %d %s", w.Code, w.Body)
	}
	if w := a.ask(t, uuid.New(), "¿Y otro negocio?"); w.Code != http.StatusAccepted {
		t.Errorf("another merchant's limit is its own, got %d", w.Code)
	}
}

func TestWithoutAKeyTheScreenSaysItCannotAnswerYet(t *testing.T) {
	m := newModule(t)
	m.core.SignIn(&sale.Merchant{InstallID: uuid.New()})
	r := httptest.NewRequest(http.MethodPost, "/panel/questions", strings.NewReader(`{"question":"¿Cuánto?"}`))
	r.Header.Set("Authorization", "Bearer pase")
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	m.routes.ServeHTTP(w, r)
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("got %d", w.Code)
	}
}

func TestOneQuestionAtATime(t *testing.T) {
	a := newAsking(t)
	install := uuid.New()
	if _, err := a.db.Exec(t.Context(), `INSERT INTO questions (id, install_id, question) VALUES (gen_random_uuid(), $1, 'antes')`, install); err != nil {
		t.Fatal(err)
	}
	if w := a.ask(t, install, "¿Otra?"); w.Code != http.StatusConflict {
		t.Fatalf("a second question while one is pending got %d", w.Code)
	}
}

func TestAnAbandonedQuestionDoesNotBlockTheNextOne(t *testing.T) {
	a := newAsking(t)
	install := uuid.New()
	if _, err := a.db.Exec(t.Context(), `
		INSERT INTO questions (id, install_id, question, asked_at) VALUES (gen_random_uuid(), $1, 'antes', now() - interval '3 minutes')`,
		install); err != nil {
		t.Fatal(err)
	}
	if got := a.answerOf(t, install, "¿Cuánto llevo?"); got.Status != "answered" {
		t.Fatalf("answer = %+v", got)
	}
}
