package prompt

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestRecon(t *testing.T) {
	prompt := ReconBuild("atom", "code")
	if !strings.Contains(prompt, "atom") || !strings.Contains(prompt, "code") {
		t.Error("Prompt missing atom or code")
	}

	schema := ReconFormat()
	_, err := json.Marshal(schema)
	if err != nil {
		t.Errorf("FormatSchema not serializable: %v", err)
	}
}

func TestAllSchemas(t *testing.T) {
	// Simple validation that all Format functions return valid JSON (or nil)
	formats := []interface{}{
		ReconFormat(),
		IntentExtractFormat(),
		DiscoverLinksFormat(),
	}

	for i, f := range formats {
		if f == nil {
			continue
		}
		_, err := json.Marshal(f)
		if err != nil {
			t.Errorf("Format index %d not serializable: %v", i, err)
		}
	}
}
