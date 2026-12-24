package ollama

import (
	"fmt"
	"strings"
	"testing"
	"atd-tools/config"
)

func TestResolveProvider(t *testing.T) {
	// Save original ListModels
	origListModels := ListModels
	defer func() { ListModels = origListModels }()

	savedConfig := config.Snapshot()
	defer config.Restore(savedConfig)

	// Mock ListModels
	ListModels = func(baseURL string, timeoutMs int) ([]string, error) {
		if baseURL == "http://remote" {
			// Remote has tagged versions
			return []string{"llama3.2:latest", "deepseek-r1:7b", "nomic-embed-text:latest"}, nil
		}
		if baseURL == "http://local" {
			// Local has mixed versions
			return []string{"llama3.2:3b", "qwen2.5:14b"}, nil
		}
		return nil, fmt.Errorf("offline")
	}

	// Mock config
	config.ActiveConfig.LLM = config.LLMConfig{
		Providers: []config.LLMProvider{
			{Name: "remote", BaseURL: "http://remote"},
			{Name: "local", BaseURL: "http://local"},
			{Name: "ide", Type: "passthrough"},
		},
		Models: map[string]config.ModelConfig{
			"llama3.2":       {Tasks: []string{"audit"}, Priority: 0},
			"deepseek-r1:7b": {Tasks: []string{"audit"}, Priority: 10},
			"qwen2.5":        {Tasks: []string{"audit_code"}},
			"nomic-embed-text": {Tasks: []string{"embed"}},
		},
		FallbackModel: "llama3.2",
	}

	// Case 1: Priority match in same provider
	// Both llama3.2 and deepseek-r1:7b handle "audit". 
	// deepseek-r1:7b has higher priority (10 vs 0).
	// remote has both (llama3.2:latest matches "llama3.2").
	res, err := ResolveProvider("audit")
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	if res.Provider != "remote" || res.Model != "deepseek-r1:7b" {
		t.Errorf("Expected remote/deepseek-r1:7b (higher priority), got %s/%s", res.Provider, res.Model)
	}

	// Case 2: Version prefix match
	// config has "qwen2.5", server has "qwen2.5:14b". Should match.
	res, err = ResolveProvider("audit_code")
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	if res.Provider != "local" || res.Model != "qwen2.5:14b" {
		t.Errorf("Expected local/qwen2.5:14b (prefix match), got %s/%s", res.Provider, res.Model)
	}

	// Case 3: Exact match with tag
	// config has "deepseek-r1:7b". If server only had "deepseek-r1:3b", it shouldn't match.
	// (Already covered by Case 1 where it matched remote/deepseek-r1:7b)

	// Case 4: no server answers. The passthrough entry changes nothing.
	config.ActiveConfig.LLM.Providers[0].BaseURL = "http://offline"
	config.ActiveConfig.LLM.Providers[1].BaseURL = "http://offline"
	wantNoModel(t, "audit_code", "qwen2.5", "llama3.2", "no Ollama server answered")

	config.ActiveConfig.LLM.Providers = config.ActiveConfig.LLM.Providers[2:]
	wantNoModel(t, "audit_code", "qwen2.5", "names no Ollama server")
}

// wantNoModel expects the resolution of a task to fail with each of texts.
func wantNoModel(t *testing.T, task string, texts ...string) {
	t.Helper()
	res, err := ResolveProvider(task)
	if err == nil {
		t.Fatalf("Expected no model for %s, got %+v", task, res)
	}
	for _, text := range texts {
		if !strings.Contains(err.Error(), text) {
			t.Errorf("%q lacks %q", err, text)
		}
	}
}

// A reachable server without the task's model is a configuration mistake, not
// an outage, and the error says which.
func TestResolveProviderNamesAModelNoServerHas(t *testing.T) {
	origListModels := ListModels
	defer func() { ListModels = origListModels }()

	savedConfig := config.Snapshot()
	defer config.Restore(savedConfig)

	ListModels = func(baseURL string, timeoutMs int) ([]string, error) {
		// Provider is online, but its catalog never contains the
		// configured model name.
		return []string{"llama3.2:latest"}, nil
	}

	config.ActiveConfig.LLM = config.LLMConfig{
		Providers: []config.LLMProvider{
			{Name: "remote", BaseURL: "http://remote"},
			{Name: "ide", Type: "passthrough"},
		},
		Models: map[string]config.ModelConfig{
			"deepseek-r1:7b": {Tasks: []string{"text_analysis"}},
		},
		FallbackModel: "also-never-pulled",
	}

	wantNoModel(t, "text_analysis", "deepseek-r1:7b", "also-never-pulled", "every reachable server")
}

// A model the server lists and then fails to run is still named.
func TestQueryNamesTheModelThatDidNotAnswer(t *testing.T) {
	origListModels, origGenerate, origEmbed := ListModels, Generate, Embed
	defer func() { ListModels, Generate, Embed = origListModels, origGenerate, origEmbed }()

	savedConfig := config.Snapshot()
	defer config.Restore(savedConfig)

	ListModels = func(string, int) ([]string, error) { return []string{"zz-model:1"}, nil }
	Generate = func(string, string, string, interface{}, *Options, int) (*GenerateResponse, error) {
		return nil, fmt.Errorf("gone")
	}
	Embed = func(string, string, string, int) ([]float32, error) { return nil, fmt.Errorf("gone") }
	config.ActiveConfig.LLM = config.LLMConfig{
		Providers: []config.LLMProvider{{Name: "one", BaseURL: "http://listed-only"}},
		Models:    map[string]config.ModelConfig{"zz-model": {Tasks: []string{"*", "embed"}}},
	}

	_, generated := Query("code_analysis", "p", nil)
	_, embedded := QueryEmbed("p")
	for _, err := range []error{generated, embedded} {
		if err == nil || !strings.Contains(err.Error(), "zz-model:1") {
			t.Errorf("want a failure naming zz-model:1, got %v", err)
		}
	}
}

// No model stands in for the one that makes embeddings, not even when a server
// has the others, and none is asked.
//
// @test-link [[service_atd_tiered_provider]]
func TestNothingStandsInForAnEmbeddingModel(t *testing.T) {
	origListModels := ListModels
	defer func() { ListModels = origListModels }()
	savedConfig := config.Snapshot()
	defer config.Restore(savedConfig)

	asked := 0
	ListModels = func(string, int) ([]string, error) {
		asked++
		return []string{"zz-general:1", "zz-last:1", "llama3.2:1"}, nil
	}
	config.ActiveConfig.Model = "zz-general"
	config.ActiveConfig.LLM = config.LLMConfig{
		Providers:     []config.LLMProvider{{Name: "one", BaseURL: "http://general-only"}},
		Models:        map[string]config.ModelConfig{"zz-general": {Tasks: []string{"*"}}},
		FallbackModel: "zz-last",
	}
	wantNoModel(t, "embed", "task embed", "llm.models")
	if err := CheckAssigned("embed"); err == nil || asked != 0 {
		t.Errorf("CheckAssigned: %v, after %d servers asked", err, asked)
	}
	if err := CheckAssigned("code_analysis"); err != nil {
		t.Error(err)
	}

	config.ActiveConfig.LLM.Models["zz-vectors"] = config.ModelConfig{Tasks: []string{"embed"}}
	wantNoModel(t, "embed", "zz-vectors is missing")
}

func TestQueryEmbed(t *testing.T) {
	// Save original ListModels
	origListModels := ListModels
	defer func() { ListModels = origListModels }()

	savedConfig := config.Snapshot()
	defer config.Restore(savedConfig)

	// Case: Remote offline, Local offline, IDE only
	ListModels = func(baseURL string, timeoutMs int) ([]string, error) {
		return nil, fmt.Errorf("offline")
	}
	config.ActiveConfig.LLM.Providers = []config.LLMProvider{
		{Name: "remote", BaseURL: "http://offline"},
		{Name: "ide", Type: "passthrough"},
	}

	_, err := QueryEmbed("hello")
	if err == nil {
		t.Error("Expected error for QueryEmbed with no model, got nil")
	}
}

// @test-link [[service_atd_tiered_provider]]
func TestQueryEmbedRefusesAnEmptyVector(t *testing.T) {
	origListModels, origEmbed := ListModels, Embed
	defer func() { ListModels, Embed = origListModels, origEmbed }()

	savedConfig := config.Snapshot()
	defer config.Restore(savedConfig)

	ListModels = func(string, int) ([]string, error) { return []string{"zz-hollow:1"}, nil }
	config.ActiveConfig.LLM = config.LLMConfig{
		Providers: []config.LLMProvider{{Name: "one", BaseURL: "http://empty-vectors"}},
		Models:    map[string]config.ModelConfig{"zz-hollow": {Tasks: []string{"embed"}}},
	}

	for _, empty := range [][]float32{nil, {}} {
		Embed = func(string, string, string, int) ([]float32, error) { return empty, nil }
		vector, err := QueryEmbed("p")
		if err == nil || !strings.Contains(err.Error(), "zz-hollow:1") {
			t.Errorf("want a failure naming zz-hollow:1, got %v with %v", err, vector)
		}
	}
}
