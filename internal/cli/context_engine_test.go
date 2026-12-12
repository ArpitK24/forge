package cli

import (
	"encoding/json"
	"testing"

	"github.com/ArpitK24/forge/internal/core"
)

func contextEngineCfg(t *testing.T, args []string, settingsJSON string) bool {
	t.Helper()
	a, err := NewParser("forge", args).Parse()
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	cfg, err := a.ToConfig()
	if err != nil {
		t.Fatalf("ToConfig: %v", err)
	}
	s := core.DefaultSettings()
	if settingsJSON != "" {
		if err := json.Unmarshal([]byte(settingsJSON), &s); err != nil {
			t.Fatal(err)
		}
	}
	return ApplySettings(cfg, s).ContextEngine
}

func TestContextEngineIsOptIn(t *testing.T) {
	cases := []struct {
		name     string
		args     []string
		settings string
		want     bool
	}{
		{"default off", nil, "", false},
		{"flag on", []string{"--context-engine"}, "", true},
		{"settings on", nil, `{"context_engine": true}`, true},
		{"settings false stays off", nil, `{"context_engine": false}`, false},
		{"flag beats settings false", []string{"--context-engine"}, `{"context_engine": false}`, true},
	}
	for _, c := range cases {
		if got := contextEngineCfg(t, c.args, c.settings); got != c.want {
			t.Errorf("%s: ContextEngine = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestRetrieverSelection(t *testing.T) {
	if _, err := NewParser("forge", []string{"--context-retriever", "unknown"}).Parse(); err == nil {
		t.Fatal("invalid retriever accepted")
	}
	for _, mode := range [][]string{nil, {"-p", "question"}} {
		for _, tc := range []struct {
			args        []string
			saved, want string
			diag        bool
		}{
			{nil, "", "", false},
			{nil, "m2", "m2", false},
			{[]string{"--context-retriever=m1"}, "m2", "m1", false},
			{[]string{"--context-retriever", "m2", "--context-diagnostics"}, "m1", "m2", true},
		} {
			a, err := NewParser("forge", append(mode, tc.args...)).Parse()
			if err != nil {
				t.Fatal(err)
			}
			cfg, err := a.ToConfig()
			if err != nil {
				t.Fatal(err)
			}
			cfg = ApplySettings(cfg, core.Settings{ContextRetriever: tc.saved})
			if cfg.ContextEngine || cfg.ContextRetriever != tc.want || cfg.ContextDiagnostics != tc.diag {
				t.Fatalf("unexpected selection for %v %v", mode, tc)
			}
		}
	}
}
