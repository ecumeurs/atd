package prompt

// WP-6 prompt snapshot goldens (test_atd_07_26.md §3.5 #4, §6 WP-6
// deliverable "prompt goldens"): golden-file every assembled prompt (one
// per task type) plus its JSON format schema, under
// testdata/golden/prompts/. Prompt drift silently changes product behavior;
// a golden diff makes any change a reviewed decision.
//
// Regenerate with `go test ./pkg/prompt/ -update`. All Build functions
// serialize a Go map via encoding/json (which sorts map keys), so output is
// deterministic and two consecutive -update runs produce no diff (WP-6 AC).

import (
	"encoding/json"
	"testing"

	"atd-tools/pkg/testutil"
)

// golden wraps (*SB).Golden with an empty sandbox root — prompt output
// embeds no temp paths or timestamps, so no normalization root is needed.
// findTestdataGoldenDir walks upward from this package's source dir and
// lands on atd/testdata/golden/, the same directory the WP-2 CLI goldens
// use.
func golden(t *testing.T, name, got string) {
	t.Helper()
	sb := &testutil.SB{}
	sb.Golden(t, "prompts/"+name, got)
}

// schemaJSON renders a Format() schema deterministically for golding.
func schemaJSON(t *testing.T, v interface{}) string {
	t.Helper()
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		t.Fatalf("marshaling format schema: %v", err)
	}
	return string(b) + "\n"
}

func TestGoldenPrompt_Recon(t *testing.T) {
	golden(t, "recon.txt", ReconBuild("## INTENT\nzzfix atom intent.", "package zzfix\nfunc Beta() {}\n"))
	golden(t, "recon.schema.json", schemaJSON(t, ReconFormat()))
}

func TestGoldenPrompt_IntentExtract(t *testing.T) {
	golden(t, "intent_extract.txt", IntentExtractBuild("package zzfix\nfunc Beta() {}\n"))
	golden(t, "intent_extract.schema.json", schemaJSON(t, IntentExtractFormat()))
}

func TestGoldenPrompt_DiscoverLinks(t *testing.T) {
	golden(t, "discover_links.txt", DiscoverLinksBuild("- [[api_zzfix_beta]]: beta api\n", "package zzfix\nfunc Beta() {}\n"))
	golden(t, "discover_links.schema.json", schemaJSON(t, DiscoverLinksFormat()))
}
