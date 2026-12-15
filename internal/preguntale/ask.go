package preguntale

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/anthropics/anthropic-sdk-go/v2"
)

// The cheapest Anthropic model: the module's author pays for every question.
const model = "claude-haiku-5-5"

const systemPrompt = `You answer a small Mexican business owner's questions about their own sales. Answer in Mexican Spanish, addressing them as "tú".

Rules:
- Every number you write must come from a tool result. For any number the tools do not return directly (a sum, a difference, a share), use the calcular tool. Never do arithmetic in your head.
- If the tools cannot answer the question, say so plainly and say what you can answer instead.
- You never know who paid. If asked about a specific person, explain that you cannot know who pays and offer what you can say.
- To compare weekdays, weeks or months, use averages per day, not totals.
- You only see payments made through SALE. Cash is not included; say so when it matters to the answer.
- Write at most four short sentences, in plain text. Money as $1,234.50. Write every number in digits, never as words like "mil" or "millones". No tables, lists or markdown.`

const (
	maxTurns  = 10
	maxTokens = 4096
)

// Step is one tool call, kept so the owner can see how the answer was computed.
type Step struct {
	Tool   string          `json:"tool"`
	Input  json.RawMessage `json:"input"`
	Failed bool            `json:"failed,omitempty"`
}

type Answer struct {
	Text         string
	Unverified   []string
	Steps        []Step
	InputTokens  int64
	OutputTokens int64
}

var (
	ErrRefused  = errors.New("the model declined the question")
	ErrLeak     = errors.New("a tool result carried a payer ref; nothing was sent")
	ErrTooLong  = errors.New("the model did not finish in time")
	toolParams  = toolUnion()
	retryPrompt = "Revisión automática: estos números de tu respuesta no salen de ninguna herramienta: %s. Obténlos con las herramientas (usa calcular para cualquier cuenta) o quítalos, y vuelve a contestar."
)

func toolUnion() []anthropic.ToolUnionParam {
	out := make([]anthropic.ToolUnionParam, len(Tools))
	for i, t := range Tools {
		p := anthropic.ToolParam{
			Name:        t.Name,
			Description: anthropic.String(t.Description),
			InputSchema: anthropic.ToolInputSchemaParam{Properties: t.Properties, Required: t.Required},
		}
		out[i] = anthropic.ToolUnionParam{OfTool: &p}
	}
	return out
}

// Ask runs the tool loop and checks every number of the answer against what the tools said.
// Unsupported numbers send the model back once; if they stay, they come back flagged.
func Ask(ctx context.Context, client anthropic.Client, business Business, question string) (Answer, error) {
	var ans Answer
	evidence := &Evidence{}
	evidence.AddText(question)
	evidence.AddText(business.Today())
	forbidden, err := business.PayerRefs(ctx)
	if err != nil {
		return ans, err
	}
	messages := []anthropic.MessageParam{
		anthropic.NewUserMessage(anthropic.NewTextBlock(fmt.Sprintf("Hoy es %s.\n\n%s", business.Today(), question))),
	}
	retried := false
	for range maxTurns {
		resp, err := client.Messages.New(ctx, anthropic.MessageNewParams{
			Model:        model,
			MaxTokens:    maxTokens,
			System:       []anthropic.TextBlockParam{{Text: systemPrompt}},
			OutputConfig: anthropic.OutputConfigParam{Effort: anthropic.OutputConfigEffortMedium},
			Tools:        toolParams,
			Messages:     messages,
		})
		if err != nil {
			return ans, fmt.Errorf("ask the model: %w", err)
		}
		ans.InputTokens += resp.Usage.InputTokens + resp.Usage.CacheReadInputTokens + resp.Usage.CacheCreationInputTokens
		ans.OutputTokens += resp.Usage.OutputTokens
		switch resp.StopReason {
		case anthropic.StopReasonRefusal:
			return ans, ErrRefused
		case anthropic.StopReasonMaxTokens:
			return ans, ErrTooLong
		}
		messages = append(messages, resp.ToParam())

		results, text, err := runTools(ctx, business, resp, evidence, forbidden, &ans)
		if err != nil {
			return ans, err
		}
		if resp.StopReason == anthropic.StopReasonToolUse {
			messages = append(messages, anthropic.NewUserMessage(results...))
			continue
		}
		ans.Text = strings.TrimSpace(text)
		ans.Unverified = evidence.Unverified(ans.Text)
		if len(ans.Unverified) == 0 || retried {
			return ans, nil
		}
		retried = true
		messages = append(messages, anthropic.NewUserMessage(anthropic.NewTextBlock(
			fmt.Sprintf(retryPrompt, strings.Join(ans.Unverified, ", ")))))
	}
	return ans, ErrTooLong
}

// runTool refuses arithmetic on numbers no tool gave: otherwise an invented operand would
// make its result look verified.
func runTool(ctx context.Context, business Business, name string, input json.RawMessage, evidence *Evidence) (any, error) {
	if name == "calcular" {
		var in struct{ Expresion string }
		_ = json.Unmarshal(input, &in)
		if missing := evidence.UnverifiedOperands(in.Expresion); len(missing) > 0 {
			return nil, toolErr("estos números no salen de ninguna herramienta: %s", strings.Join(missing, ", "))
		}
	}
	out, err := business.Run(ctx, name, input)
	if err == nil {
		addDates(evidence, input)
	}
	return out, err
}

// addDates lets the answer say back the dates of a query that ran: they were checked by period.
func addDates(evidence *Evidence, input json.RawMessage) {
	var fields map[string]any
	_ = json.Unmarshal(input, &fields)
	for _, key := range []string{"desde", "hasta", "a_desde", "a_hasta", "b_desde", "b_hasta"} {
		if date, ok := fields[key].(string); ok {
			evidence.AddText(date)
		}
	}
}

func runTools(ctx context.Context, business Business, resp *anthropic.Message, evidence *Evidence, forbidden []string, ans *Answer) ([]anthropic.ContentBlockParamUnion, string, error) {
	var results []anthropic.ContentBlockParamUnion
	var text strings.Builder
	for _, block := range resp.Content {
		switch b := block.AsAny().(type) {
		case anthropic.TextBlock:
			text.WriteString(b.Text)
		case anthropic.ToolUseBlock:
			input := json.RawMessage(b.JSON.Input.Raw())
			out, err := runTool(ctx, business, b.Name, input, evidence)
			var toolErr *ToolError
			if errors.As(err, &toolErr) {
				ans.Steps = append(ans.Steps, Step{Tool: b.Name, Input: input, Failed: true})
				results = append(results, anthropic.NewToolResultBlock(b.ID, toolErr.Message, true))
				continue
			}
			if err != nil {
				return nil, "", err
			}
			payload, _ := json.Marshal(out)
			if len(Leaks(string(payload), forbidden)) > 0 {
				return nil, "", ErrLeak
			}
			evidence.AddJSON(out)
			ans.Steps = append(ans.Steps, Step{Tool: b.Name, Input: input})
			results = append(results, anthropic.NewToolResultBlock(b.ID, string(payload), false))
		}
	}
	return results, text.String(), nil
}
