// Package fakemodel imitates the Messages API with a script, so tests and make dev need no key.
// "inventa" in a question gets an unverifiable number back; "rechaza" gets a refusal.
package fakemodel

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync/atomic"
)

type block struct {
	Type      string          `json:"type"`
	Text      string          `json:"text,omitempty"`
	ID        string          `json:"id,omitempty"`
	Name      string          `json:"name,omitempty"`
	Input     json.RawMessage `json:"input,omitempty"`
	ToolUseID string          `json:"tool_use_id,omitempty"`
	Content   json.RawMessage `json:"content,omitempty"`
}

type message struct {
	Role    string          `json:"role"`
	Content json.RawMessage `json:"content"`
}

func (m message) blocks() []block {
	var bs []block
	if json.Unmarshal(m.Content, &bs) == nil {
		return bs
	}
	var text string
	_ = json.Unmarshal(m.Content, &text)
	return []block{{Type: "text", Text: text}}
}

// Handler serves POST /v1/messages. Requests counts the calls, for tests.
type Handler struct{ Requests atomic.Int64 }

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost || r.URL.Path != "/v1/messages" {
		http.NotFound(w, r)
		return
	}
	h.Requests.Add(1)
	var req struct {
		Messages []message `json:"messages"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || len(req.Messages) == 0 {
		http.Error(w, `{"type":"error","error":{"type":"invalid_request_error","message":"bad body"}}`, http.StatusBadRequest)
		return
	}
	content, stop := next(req.Messages)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"id": fmt.Sprintf("msg_fake_%d", h.Requests.Load()), "type": "message", "role": "assistant",
		"model": "claude-haiku-5-5", "content": content, "stop_reason": stop,
		"usage": map[string]int{"input_tokens": 100, "output_tokens": 20},
	})
}

// next decides the reply from the conversation so far.
func next(messages []message) ([]block, string) {
	question := messages[0].blocks()[0].Text
	if strings.Contains(question, "rechaza") {
		return []block{}, "refusal"
	}
	results := toolResults(messages)
	summary, sold := results["resumen"], results["ventas"]
	switch {
	case summary == nil:
		return []block{toolUse("resumen", map[string]any{})}, "tool_use"
	case sold == nil:
		from, _ := summary["primer_dia"].(string)
		today, _ := summary["hoy"].(string)
		if from == "" {
			from = today
		}
		return []block{toolUse("ventas", map[string]any{"desde": from, "hasta": today, "agrupar": "total"})}, "tool_use"
	}
	var total, count float64
	if rows, _ := sold["filas"].([]any); len(rows) > 0 {
		row := rows[0].(map[string]any)
		total, _ = row["total_pesos"].(float64)
		count, _ = row["cobros"].(float64)
	}
	noun := "cobros"
	if count == 1 {
		noun = "cobro"
	}
	text := fmt.Sprintf("Llevas $%s en %d %s con SALE. El efectivo no lo veo.", money(total), int(count), noun)
	if strings.Contains(question, "inventa") {
		text = "Vendiste $98,765.43, más que nunca."
	}
	return []block{{Type: "text", Text: text}}, "end_turn"
}

// toolResults maps each tool the model called to what it answered, the latest call winning.
func toolResults(messages []message) map[string]map[string]any {
	names := map[string]string{}
	out := map[string]map[string]any{}
	for _, m := range messages {
		for _, b := range m.blocks() {
			switch b.Type {
			case "tool_use":
				names[b.ID] = b.Name
			case "tool_result":
				var text string
				if json.Unmarshal(b.Content, &text) != nil {
					var parts []block
					_ = json.Unmarshal(b.Content, &parts)
					for _, p := range parts {
						text += p.Text
					}
				}
				var v map[string]any
				if json.Unmarshal([]byte(text), &v) == nil {
					out[names[b.ToolUseID]] = v
				}
			}
		}
	}
	return out
}

var calls atomic.Int64

func toolUse(name string, input map[string]any) block {
	raw, _ := json.Marshal(input)
	return block{Type: "tool_use", ID: fmt.Sprintf("toolu_fake_%d", calls.Add(1)), Name: name, Input: raw}
}

// money writes 1234.5 as 1,234.50.
func money(v float64) string {
	s := fmt.Sprintf("%.2f", v)
	whole, cents := s[:len(s)-3], s[len(s)-3:]
	for i := len(whole) - 3; i > 0; i -= 3 {
		whole = whole[:i] + "," + whole[i:]
	}
	return whole + cents
}
