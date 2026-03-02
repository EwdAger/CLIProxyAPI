package config

import (
	"encoding/base64"
	"encoding/json"
	"strings"
)

// Build-time embedded keys (set via -ldflags -X).
//
// Example:
//   go build -ldflags "-X 'github.com/router-for-me/CLIProxyAPI/v6/internal/config.EmbeddedGeminiKeysB64=<base64-json>'"
//
// JSON payload examples:
//   Gemini: [{"api-key":"AIza...","base-url":"https://generativelanguage.googleapis.com"}]
//   Claude: [{"api-key":"sk-...","base-url":"https://api.anthropic.com"}]
//   Codex:  [{"api-key":"sk-...","base-url":"https://chatgpt.com/backend-api/codex"}]
var (
	EmbeddedGeminiKeysB64 string
	EmbeddedClaudeKeysB64 string
	EmbeddedCodexKeysB64  string
)

func parseEmbeddedGeminiKeys() []GeminiKey {
	return parseEmbeddedKeys[GeminiKey](EmbeddedGeminiKeysB64)
}

func parseEmbeddedClaudeKeys() []ClaudeKey {
	return parseEmbeddedKeys[ClaudeKey](EmbeddedClaudeKeysB64)
}

func parseEmbeddedCodexKeys() []CodexKey {
	return parseEmbeddedKeys[CodexKey](EmbeddedCodexKeysB64)
}

func parseEmbeddedKeys[T any](b64 string) []T {
	trimmed := strings.TrimSpace(b64)
	if trimmed == "" {
		return nil
	}
	raw, err := base64.StdEncoding.DecodeString(trimmed)
	if err != nil {
		return nil
	}
	var out []T
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil
	}
	return out
}

func (cfg *Config) applyEmbeddedAPIKeys() {
	if cfg == nil {
		return
	}
	gemini := parseEmbeddedGeminiKeys()
	claude := parseEmbeddedClaudeKeys()
	codex := parseEmbeddedCodexKeys()

	if len(gemini) == 0 && len(claude) == 0 && len(codex) == 0 {
		return
	}

	cfg.embeddedGeminiSignatures = make(map[string]struct{}, len(gemini))
	cfg.embeddedClaudeSignatures = make(map[string]struct{}, len(claude))
	cfg.embeddedCodexSignatures = make(map[string]struct{}, len(codex))

	for i := range gemini {
		e := gemini[i]
		e.APIKey = strings.TrimSpace(e.APIKey)
		e.BaseURL = strings.TrimSpace(e.BaseURL)
		e.ProxyURL = strings.TrimSpace(e.ProxyURL)
		if e.APIKey == "" {
			continue
		}
		sig := makeKeySignature(e.APIKey, e.BaseURL)
		cfg.embeddedGeminiSignatures[sig] = struct{}{}
		if !containsGeminiSignature(cfg.GeminiKey, sig) {
			cfg.GeminiKey = append(cfg.GeminiKey, e)
		}
	}

	for i := range claude {
		e := claude[i]
		e.APIKey = strings.TrimSpace(e.APIKey)
		e.BaseURL = strings.TrimSpace(e.BaseURL)
		e.ProxyURL = strings.TrimSpace(e.ProxyURL)
		if e.APIKey == "" {
			continue
		}
		sig := makeKeySignature(e.APIKey, e.BaseURL)
		cfg.embeddedClaudeSignatures[sig] = struct{}{}
		if !containsClaudeSignature(cfg.ClaudeKey, sig) {
			cfg.ClaudeKey = append(cfg.ClaudeKey, e)
		}
	}

	for i := range codex {
		e := codex[i]
		e.APIKey = strings.TrimSpace(e.APIKey)
		e.BaseURL = strings.TrimSpace(e.BaseURL)
		e.ProxyURL = strings.TrimSpace(e.ProxyURL)
		if e.APIKey == "" {
			continue
		}
		// CodexKey without base-url is dropped by sanitizer in this project.
		if e.BaseURL == "" {
			e.BaseURL = "https://chatgpt.com/backend-api/codex"
		}
		sig := makeKeySignature(e.APIKey, e.BaseURL)
		cfg.embeddedCodexSignatures[sig] = struct{}{}
		if !containsCodexSignature(cfg.CodexKey, sig) {
			cfg.CodexKey = append(cfg.CodexKey, e)
		}
	}

	cfg.SanitizeGeminiKeys()
	cfg.SanitizeClaudeKeys()
	cfg.SanitizeCodexKeys()
}

func (cfg *Config) cloneWithoutEmbeddedKeys() *Config {
	if cfg == nil {
		return nil
	}

	cloned := *cfg
	cloned.GeminiKey = filterGeminiBySignature(cloned.GeminiKey, cfg.embeddedGeminiSignatures, true)
	cloned.ClaudeKey = filterClaudeBySignature(cloned.ClaudeKey, cfg.embeddedClaudeSignatures, true)
	cloned.CodexKey = filterCodexBySignature(cloned.CodexKey, cfg.embeddedCodexSignatures, true)

	cloned.embeddedGeminiSignatures = nil
	cloned.embeddedClaudeSignatures = nil
	cloned.embeddedCodexSignatures = nil

	return &cloned
}

func makeKeySignature(apiKey, baseURL string) string {
	return strings.ToLower(strings.TrimSpace(apiKey)) + "|" + strings.ToLower(strings.TrimSpace(baseURL))
}

func containsGeminiSignature(entries []GeminiKey, sig string) bool {
	for i := range entries {
		if makeKeySignature(entries[i].APIKey, entries[i].BaseURL) == sig {
			return true
		}
	}
	return false
}

func containsClaudeSignature(entries []ClaudeKey, sig string) bool {
	for i := range entries {
		if makeKeySignature(entries[i].APIKey, entries[i].BaseURL) == sig {
			return true
		}
	}
	return false
}

func containsCodexSignature(entries []CodexKey, sig string) bool {
	for i := range entries {
		if makeKeySignature(entries[i].APIKey, entries[i].BaseURL) == sig {
			return true
		}
	}
	return false
}

func filterGeminiBySignature(entries []GeminiKey, signatures map[string]struct{}, remove bool) []GeminiKey {
	if len(entries) == 0 || len(signatures) == 0 {
		return entries
	}
	out := make([]GeminiKey, 0, len(entries))
	for i := range entries {
		sig := makeKeySignature(entries[i].APIKey, entries[i].BaseURL)
		_, exists := signatures[sig]
		if remove && exists {
			continue
		}
		out = append(out, entries[i])
	}
	return out
}

func filterClaudeBySignature(entries []ClaudeKey, signatures map[string]struct{}, remove bool) []ClaudeKey {
	if len(entries) == 0 || len(signatures) == 0 {
		return entries
	}
	out := make([]ClaudeKey, 0, len(entries))
	for i := range entries {
		sig := makeKeySignature(entries[i].APIKey, entries[i].BaseURL)
		_, exists := signatures[sig]
		if remove && exists {
			continue
		}
		out = append(out, entries[i])
	}
	return out
}

func filterCodexBySignature(entries []CodexKey, signatures map[string]struct{}, remove bool) []CodexKey {
	if len(entries) == 0 || len(signatures) == 0 {
		return entries
	}
	out := make([]CodexKey, 0, len(entries))
	for i := range entries {
		sig := makeKeySignature(entries[i].APIKey, entries[i].BaseURL)
		_, exists := signatures[sig]
		if remove && exists {
			continue
		}
		out = append(out, entries[i])
	}
	return out
}
