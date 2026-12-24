package ollama
// @spec-link [[service_atd_tiered_provider]]

import (
	"atd-tools/config"
	"fmt"
	"os"
	"slices"
	"strings"
	"sync"
	"time"
)

// Resolution holds the result of provider resolution.
type Resolution struct {
	BaseURL  string
	Model    string
	Provider string // Provider name for logging
}

type providerCacheEntry struct {
	lastChecked time.Time
	isOffline   bool
	models      []string
}

var (
	cacheMu    sync.Mutex
	globalCache = make(map[string]providerCacheEntry)
)

type providerModels struct {
	provider config.LLMProvider
	models   []string
	offline  bool
}

// ResolveProvider determines which provider and model to use for a given task type.
func ResolveProvider(taskType string) (Resolution, error) {
	return ResolveProviderWithConfig(taskType, &config.ActiveConfig, false)
}

// ResolveProviderWithConfig is like ResolveProvider but accepts a config parameter.
// It fails, naming the models it looked for, when no server has one of them.
// @spec-link [[service_atd_tiered_provider]]
func ResolveProviderWithConfig(taskType string, cfg *config.Config, force bool) (Resolution, error) {
	if cfg == nil {
		cfg = &config.ActiveConfig
	}

	llmConfig := cfg.LLM
	candidateModels := cfg.ModelsFor(taskType)
	if len(candidateModels) == 0 {
		return Resolution{}, unassignedError(taskType)
	}
	providers := probeProviders(llmConfig, force)

	for _, desired := range candidateModels {
		if res, ok := findModel(providers, desired); ok {
			fmt.Fprintf(os.Stderr, "[LLM] Task=%s Model=%s Provider=%s\n", taskType, res.Model, res.Provider)
			return res, nil
		}
	}

	if llmConfig.FallbackModel != "" && taskType != config.EmbedTask {
		if res, ok := findModel(providers, llmConfig.FallbackModel); ok {
			fmt.Fprintf(os.Stderr, "[LLM] Task=%s Model=%s Provider=%s (Fallback)\n", taskType, res.Model, res.Provider)
			return res, nil
		}
		if !slices.Contains(candidateModels, llmConfig.FallbackModel) {
			candidateModels = append(candidateModels, llmConfig.FallbackModel)
		}
	}

	return Resolution{}, noModelError(taskType, candidateModels, providers)
}

// CheckAssigned fails when the settings give a task to no model. It asks no
// server.
func CheckAssigned(taskType string) error {
	if len(config.ModelForTask(taskType)) == 0 {
		return unassignedError(taskType)
	}
	return nil
}

func unassignedError(taskType string) error {
	return fmt.Errorf(`no model is given the task %s: name it in the tasks of one under llm.models in .atd, e.g. "nomic-embed-text": {"tasks": ["%s"]}; a model with the task "*" and fallback_model don't serve it`,
		taskType, taskType)
}

// probeProviders lists the models of each Ollama server, from the cache while
// it holds. A passthrough entry is not a server and is left out.
func probeProviders(llmConfig config.LLMConfig, force bool) []providerModels {
	var probed []providerModels
	for _, provider := range llmConfig.Providers {
		if provider.Type == "passthrough" {
			continue
		}

		cacheMu.Lock()
		entry, found := globalCache[provider.BaseURL]
		cacheMu.Unlock()

		var serverModels []string
		var offline bool
		var err error

		healthTTL := time.Duration(llmConfig.HealthTTLs) * time.Millisecond
		modelTTL := time.Duration(llmConfig.ModelTTLs) * time.Millisecond

		useCache := found && !force
		if useCache {
			if entry.isOffline && time.Since(entry.lastChecked) < healthTTL {
				offline = true
			} else if !entry.isOffline && time.Since(entry.lastChecked) < modelTTL {
				serverModels = entry.models
			}
		}

		if !useCache || (!offline && serverModels == nil) {
			serverModels, err = ListModels(provider.BaseURL, provider.TimeoutMs)

			cacheMu.Lock()
			if err != nil {
				globalCache[provider.BaseURL] = providerCacheEntry{
					lastChecked: time.Now(),
					isOffline:   true,
				}
				offline = true
			} else {
				globalCache[provider.BaseURL] = providerCacheEntry{
					lastChecked: time.Now(),
					isOffline:   false,
					models:      serverModels,
				}
			}
			cacheMu.Unlock()
		}

		probed = append(probed, providerModels{provider, serverModels, offline})
	}
	return probed
}

// findModel returns the first reachable provider that has desired. A name
// without a tag matches any tag of that model.
func findModel(providers []providerModels, desired string) (Resolution, bool) {
	hasTag := strings.Contains(desired, ":")
	for _, pt := range providers {
		if pt.offline {
			continue
		}
		for _, m := range pt.models {
			if m == desired || (!hasTag && strings.HasPrefix(m, desired+":")) {
				return Resolution{BaseURL: pt.provider.BaseURL, Model: m, Provider: pt.provider.Name}, true
			}
		}
	}
	return Resolution{}, false
}

// noModelError tells apart a model that no reachable server has, most likely a
// typo or one never pulled, from servers that did not answer.
func noModelError(taskType string, wanted []string, providers []providerModels) error {
	var reached, silent []string
	for _, pt := range providers {
		if pt.offline {
			silent = append(silent, fmt.Sprintf("%s (%s)", pt.provider.Name, pt.provider.BaseURL))
		} else {
			reached = append(reached, fmt.Sprintf("%s(models=%v)", pt.provider.Name, pt.models))
		}
	}
	missing := fmt.Sprintf("no model for task %s: %s is missing", taskType, strings.Join(wanted, " or "))
	switch {
	case len(reached) > 0:
		return fmt.Errorf("%s from every reachable server, %s: check llm.models and fallback_model in .atd, or pull the model",
			missing, strings.Join(reached, ", "))
	case len(silent) > 0:
		return fmt.Errorf("%s: no Ollama server answered, tried %s: start one, or correct llm.providers in .atd",
			missing, strings.Join(silent, ", "))
	}
	return fmt.Errorf("%s: llm.providers in .atd names no Ollama server", missing)
}

// Query resolves a provider for the given task, then calls Generate.
func Query(taskType, prompt string, format interface{}) (*GenerateResponse, error) {
	res, err := ResolveProvider(taskType)
	if err != nil {
		return nil, err
	}
	resp, err := Generate(res.BaseURL, res.Model, prompt, format, &Options{NumCtx: config.GetNumCtx()}, config.GetGenerateTimeoutMs())
	if err != nil {
		return nil, fmt.Errorf("model %s did not answer: %w", res.Model, err)
	}
	return resp, nil
}

// QueryEmbed resolves a provider for the "embed" task, then calls Embed.
// @spec-link [[service_atd_tiered_provider]]
func QueryEmbed(text string) ([]float32, error) {
	res, err := ResolveProvider(config.EmbedTask)
	if err != nil {
		return nil, err
	}
	vector, err := Embed(res.BaseURL, res.Model, text, config.GetGenerateTimeoutMs())
	if err != nil {
		return nil, fmt.Errorf("model %s did not answer: %w", res.Model, err)
	}
	if len(vector) == 0 {
		return nil, fmt.Errorf("model %s answered with an empty vector", res.Model)
	}
	return vector, nil
}
