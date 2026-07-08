package llmjudge

import "testing"

func TestParseConfigTrimsWhitespaceModel(t *testing.T) {
	t.Parallel()

	cfg := ParseConfig([]byte(`{"model":"   ","fail_open":false}`))

	if cfg.Model != "" {
		t.Fatalf("Model = %q, want empty default model", cfg.Model)
	}
	if cfg.FailOpen {
		t.Fatalf("FailOpen = true, want false")
	}
}
