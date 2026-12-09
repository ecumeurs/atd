package ollama

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"atd-tools/config"
)

// Regression test for issues/ISS-097: Query sent no options, so Ollama ran
// every model at its 4096-token default and truncated or refused atd's
// prompts. The request body must carry options.num_ctx: the configured
// llm.num_ctx, or config.DefaultNumCtx when unset.
func TestQuerySendsNumCtx(t *testing.T) {
	origListModels := ListModels
	defer func() { ListModels = origListModels }()
	savedConfig := config.Snapshot()
	defer config.Restore(savedConfig)

	for _, tc := range []struct {
		name       string
		configured int
		want       float64
	}{
		{"unset uses default", 0, float64(config.DefaultNumCtx)},
		{"configured value", 16384, 16384},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var body map[string]interface{}
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Errorf("decode request body: %v", err)
				}
				w.Write([]byte(`{"response":"{}","done":true}`))
			}))
			defer srv.Close()

			ListModels = func(baseURL string, timeoutMs int) ([]string, error) {
				return []string{"m:1"}, nil
			}
			config.ActiveConfig.LLM.Providers = []config.LLMProvider{{Name: "test", BaseURL: srv.URL}}
			config.ActiveConfig.LLM.Models = map[string]config.ModelConfig{"m:1": {Tasks: []string{"code_analysis"}}}
			config.ActiveConfig.LLM.NumCtx = tc.configured

			if _, err := Query("code_analysis", "p", nil); err != nil {
				t.Fatalf("Query: %v", err)
			}
			opts, _ := body["options"].(map[string]interface{})
			if got := opts["num_ctx"]; got != tc.want {
				t.Errorf("options.num_ctx = %v, want %v (body %v)", got, tc.want, body)
			}
		})
	}
}
