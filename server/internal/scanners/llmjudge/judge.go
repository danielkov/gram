package llmjudge

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/speakeasy-api/gram/server/internal/judgemessage"
	"github.com/speakeasy-api/gram/server/internal/scanners"
)

const Source = "llm_judge"

const Rule = "llm_judge"

// Evaluator evaluates one message against a natural-language guardrail prompt.
type Evaluator interface {
	Evaluate(ctx context.Context, in Input) *Verdict
}

type Input struct {
	OrgID     string
	ProjectID string
	Prompt    string
	Message   judgemessage.Message
	Config    Config
}

type Verdict struct {
	Matched          bool
	Confidence       float64
	Rationale        string
	CostUSD          float64
	PromptTokens     int
	CompletionTokens int
	TotalTokens      int
}

type Config struct {
	Model       string
	Temperature *float64
	FailOpen    bool
}

func ParseConfig(raw []byte) Config {
	cfg := Config{Model: "", Temperature: nil, FailOpen: true}
	if len(raw) == 0 {
		return cfg
	}
	var parsed struct {
		Model       *string  `json:"model"`
		Temperature *float64 `json:"temperature"`
		FailOpen    *bool    `json:"fail_open"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return cfg
	}
	if parsed.Model != nil {
		cfg.Model = strings.TrimSpace(*parsed.Model)
	}
	cfg.Temperature = parsed.Temperature
	if parsed.FailOpen != nil {
		cfg.FailOpen = *parsed.FailOpen
	}
	return cfg
}

func NewFinding(verdict Verdict) scanners.Finding {
	description := verdict.Rationale
	if description == "" {
		description = "Message matched the prompt-based policy."
	}
	return scanners.Finding{
		Source:              Source,
		RuleID:              Rule,
		Description:         description,
		Match:               "",
		StartPos:            0,
		EndPos:              0,
		Tags:                []string{},
		Confidence:          verdict.Confidence,
		DeadLetterReason:    "",
		McpLookupToolCallID: "",
		SpanGroupKey:        "",
		Field:               "",
		Path:                "",
	}
}
