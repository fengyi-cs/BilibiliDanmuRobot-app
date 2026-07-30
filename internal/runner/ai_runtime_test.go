package runner

import (
	"testing"

	"github.com/xbclub/BilibiliDanmuRobot-Core/config"

	"bili_danmaku/internal/aitemplate"
)

func TestApplyAITemplateAcceptsRegistryProviderName(t *testing.T) {
	var cfg config.Config
	cfg.RobotMode = "ChatGPT"
	cfg.ChatGPT.APIToken = "legacy-secret"
	tmpl := &aitemplate.AITemplate{
		Provider:         "  openai-compatible-gateway  ",
		APIProtocol:      "codex",
		APIUrl:           " https://gateway.example/v1 ",
		Model:            " model-a ",
		FallbackProvider: " custom-fallback ",
	}

	if err := applyAITemplate(&cfg, tmpl); err != nil {
		t.Fatal(err)
	}
	if !cfg.AI.Enabled || cfg.AI.PrimaryProvider != "openai-compatible-gateway" {
		t.Fatalf("unexpected primary AI config: enabled=%v provider=%q", cfg.AI.Enabled, cfg.AI.PrimaryProvider)
	}
	if cfg.AI.PrimaryConfig.APIUrl != "https://gateway.example/v1" {
		t.Fatalf("API URL was not normalized: %q", cfg.AI.PrimaryConfig.APIUrl)
	}
	if cfg.AI.PrimaryConfig.APIProtocol != "codex" {
		t.Fatalf("API protocol was not applied: %q", cfg.AI.PrimaryConfig.APIProtocol)
	}
	if cfg.AI.FallbackProvider != "custom-fallback" {
		t.Fatalf("fallback provider was not preserved: %q", cfg.AI.FallbackProvider)
	}
	if cfg.RobotMode != "" || cfg.ChatGPT.APIToken != "" {
		t.Fatalf("bound template retained legacy AI config: mode=%q token=%q", cfg.RobotMode, cfg.ChatGPT.APIToken)
	}
}

func TestApplyAITemplateRejectsEmptyProviderWithoutPoisoningRuntime(t *testing.T) {
	var cfg config.Config
	cfg.AI.Enabled = true
	cfg.AI.PrimaryProvider = "openai"
	cfg.AI.PrimaryConfig.APIToken = "secret"
	cfg.RobotMode = "QingYunKe"
	cfg.ChatGPT.APIToken = "legacy-secret"

	if err := applyAITemplate(&cfg, &aitemplate.AITemplate{Provider: "  "}); err == nil {
		t.Fatal("expected empty provider error")
	}
	disableRuntimeAI(&cfg)
	if cfg.AI.Enabled || cfg.AI.PrimaryProvider != "" || cfg.AI.PrimaryConfig.APIToken != "" {
		t.Fatalf("disabled runtime retained stale AI state: %+v", cfg.AI)
	}
	if cfg.RobotMode != "" || cfg.ChatGPT.APIToken != "" {
		t.Fatalf("disabled runtime retained legacy AI state: mode=%q token=%q", cfg.RobotMode, cfg.ChatGPT.APIToken)
	}
}

func TestApplyAITemplateCompletesOpenAIOriginWithV1(t *testing.T) {
	var cfg config.Config
	tmpl := &aitemplate.AITemplate{
		Provider:         "openai",
		APIUrl:           "https://gateway.example",
		FallbackProvider: "openai",
		FallbackAPIUrl:   "https://fallback.example/",
	}

	if err := applyAITemplate(&cfg, tmpl); err != nil {
		t.Fatal(err)
	}
	if got := cfg.AI.PrimaryConfig.APIUrl; got != "https://gateway.example/v1" {
		t.Fatalf("primary API URL = %q", got)
	}
	if got := cfg.AI.FallbackConfig.APIUrl; got != "https://fallback.example/v1" {
		t.Fatalf("fallback API URL = %q", got)
	}
}
