package runner

import (
	"errors"
	"strings"

	"github.com/xbclub/BilibiliDanmuRobot-Core/config"

	"bili_danmaku/internal/aiendpoint"
	"bili_danmaku/internal/aitemplate"
)

func disableRuntimeAI(cfg *config.Config) {
	if cfg == nil {
		return
	}
	var zero config.Config
	cfg.AI = zero.AI
	cfg.RobotMode = ""
	cfg.ChatGPT = zero.ChatGPT
}

func applyAITemplate(cfg *config.Config, tmpl *aitemplate.AITemplate) error {
	if cfg == nil || tmpl == nil {
		return errors.New("template is missing")
	}
	provider := strings.TrimSpace(tmpl.Provider)
	if provider == "" {
		return errors.New("primary provider is empty")
	}

	// A bound template is the only AI source for the runtime file. Clear legacy
	// mode/credentials so a provider initialization error cannot reactivate an
	// old ChatGPT or Qingyunke path behind the user's back.
	var zero config.Config
	cfg.RobotMode = ""
	cfg.ChatGPT = zero.ChatGPT
	cfg.AI.Enabled = true
	cfg.AI.PrimaryProvider = provider
	cfg.AI.PrimaryConfig.APIProtocol = strings.TrimSpace(tmpl.APIProtocol)
	if cfg.AI.PrimaryConfig.APIProtocol == "" {
		cfg.AI.PrimaryConfig.APIProtocol = "auto"
	}
	cfg.AI.PrimaryConfig.APIUrl = normalizedProviderURL(provider, tmpl.APIUrl)
	cfg.AI.PrimaryConfig.APIToken = tmpl.APIToken
	cfg.AI.PrimaryConfig.Model = strings.TrimSpace(tmpl.Model)
	cfg.AI.PrimaryConfig.Temperature = tmpl.Temperature
	cfg.AI.PrimaryConfig.MaxTokens = tmpl.MaxTokens
	cfg.AI.FallbackProvider = strings.TrimSpace(tmpl.FallbackProvider)
	cfg.AI.FallbackConfig.APIUrl = normalizedProviderURL(cfg.AI.FallbackProvider, tmpl.FallbackAPIUrl)
	cfg.AI.FallbackConfig.APIToken = tmpl.FallbackToken
	// The template currently exposes one model choice. Reuse it for an
	// OpenAI-compatible fallback instead of silently choosing another model.
	cfg.AI.FallbackConfig.Model = strings.TrimSpace(tmpl.Model)
	cfg.AI.Prompt = tmpl.Prompt
	cfg.AI.MemoryEnabled = tmpl.MemoryEnabled
	cfg.AI.QPSLimit = tmpl.QPSLimit
	cfg.AI.UserCooldownSec = tmpl.UserCooldownSec
	cfg.AI.RetryCount = tmpl.RetryCount
	cfg.AI.FallbackText = tmpl.FallbackText
	return nil
}

func normalizedProviderURL(providerName, rawURL string) string {
	rawURL = strings.TrimSpace(rawURL)
	if providerName != "openai" || rawURL == "" {
		return rawURL
	}
	normalized, err := aiendpoint.NormalizeOpenAIBaseURL(rawURL)
	if err != nil {
		return rawURL
	}
	return normalized
}
