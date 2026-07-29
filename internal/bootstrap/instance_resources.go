// Package bootstrap performs idempotent, best-effort migrations for resources
// that must be created after the SQLite stores are available.
package bootstrap

import (
	_ "embed"
	"errors"
	"fmt"
	"os"
	"reflect"
	"strings"

	"github.com/xbclub/BilibiliDanmuRobot-Core/config"
	"github.com/zeromicro/go-zero/core/conf"
	"gopkg.in/yaml.v3"

	"bili_danmaku/internal/aitemplate"
	"bili_danmaku/internal/behaviorprofile"
	"bili_danmaku/internal/runner"
)

const (
	seedRoomID          = 517861
	seedAITemplateName  = "猴屁股 AI（517861）"
	seedBehaviorName    = "猴屁股话术（517861）"
	defaultAIModel      = "gpt-4o-mini"
	defaultFallbackText = "AI服务暂时不可用，请稍后再试"
)

// seed517861YAML is an immutable copy of the last complete room configuration.
// It is used only for fresh room-only installations; existing inline server
// settings are migrated from their actual merged config instead.
//
//go:embed seeds/517861.yaml
var seed517861YAML []byte

var behaviorConfigKeys = map[string]struct{}{
	"danmulen": {}, "entrymsg": {}, "pknotice": {}, "showblockmsg": {}, "goodbyeinfo": {},
	"keywordreply": {}, "keywordreplylist": {}, "talkrobotcmd": {}, "fuzzymatchcmd": {}, "robotname": {},
	"interactword": {}, "welcomeuseat": {}, "welcomedanmu": {}, "interactwordbytime": {}, "welcomedanmubytime": {},
	"entryeffect": {}, "welcomehighwealthy": {}, "welcomehighwealthylevel": {}, "thanksfocus": {}, "thanksshare": {},
	"interactself": {}, "interactanchor": {}, "focusdanmu": {}, "welcomeswitch": {}, "welcomestring": {},
	"welcomeblacklistwide": {}, "welcomeblacklist": {}, "thanksgift": {}, "thanksgifttimeout": {},
	"thanksblindboxtimeout": {}, "thanksmincost": {}, "blindboxprofitlossstat": {}, "thanksgiftuseat": {},
	"thanksgifttemplate": {}, "thanksgiftattemplate": {}, "thanksgiftbosstemplate": {}, "crondanmu": {},
	"crondanmulist": {}, "drawbylot": {}, "drawlotslist": {}, "signinenable": {}, "danmucntenable": {},
	"blindboxstat": {},
}

// EnsureInstanceResources migrates the retained 517861 instance into the
// three-part room + behavior profile + AI template model. Existing non-zero
// bindings are never replaced. Failures are returned to the caller only for
// logging; control-plane startup must continue.
func EnsureInstanceResources(manager *runner.InstanceManager, aiStore *aitemplate.Store, behaviorStore *behaviorprofile.Store) error {
	if manager == nil {
		return errors.New("instance manager is nil")
	}
	if aiStore == nil && behaviorStore == nil {
		return nil
	}

	seedConfig, err := loadSeedConfig()
	if err != nil {
		return err
	}

	var migrationErrors []error
	for _, instance := range manager.ListAll() {
		if instance.RoomId != seedRoomID {
			continue
		}
		if instance.BehaviorProfileId != 0 && behaviorStore != nil {
			if err := migrateLegacySeedDanmuLen(behaviorStore, instance.BehaviorProfileId, seedConfig); err != nil {
				migrationErrors = append(migrationErrors, fmt.Errorf("migrate behavior profile %d for room %d: %w", instance.BehaviorProfileId, instance.RoomId, err))
			}
		}
		if instance.AiTemplateId != 0 && aiStore != nil {
			if err := migrateLegacySeedPrompt(aiStore, instance.AiTemplateId, seedAITemplate(seedConfig).Prompt); err != nil {
				migrationErrors = append(migrationErrors, fmt.Errorf("migrate AI template %d for room %d: %w", instance.AiTemplateId, instance.RoomId, err))
			}
		}
		if (instance.AiTemplateId != 0 || aiStore == nil) &&
			(instance.BehaviorProfileId != 0 || behaviorStore == nil) {
			continue
		}

		currentConfig, configErr := manager.GetConfig(instance.RoomId)
		if configErr != nil {
			migrationErrors = append(migrationErrors, fmt.Errorf("load room %d config: %w", instance.RoomId, configErr))
			continue
		}

		inlineBehavior := false
		source, sourceErr := manager.ReadInstanceConfig(instance.RoomId)
		if sourceErr == nil {
			keys, keyErr := topLevelKeys(source)
			if keyErr != nil {
				migrationErrors = append(migrationErrors, fmt.Errorf("inspect room %d config: %w", instance.RoomId, keyErr))
			} else {
				inlineBehavior = containsBehaviorConfig(keys)
			}
		} else if !os.IsNotExist(sourceErr) {
			migrationErrors = append(migrationErrors, fmt.Errorf("read room %d config: %w", instance.RoomId, sourceErr))
		}

		if instance.BehaviorProfileId == 0 && behaviorStore != nil {
			profileConfig := seedConfig
			if inlineBehavior {
				profileConfig = currentConfig
			}
			if err := ensureBehaviorBinding(manager, behaviorStore, instance.RoomId, profileConfig); err != nil {
				migrationErrors = append(migrationErrors, err)
			}
		}

		if instance.AiTemplateId == 0 && aiStore != nil {
			template, bind := configuredAITemplate(currentConfig)
			if !bind {
				template = seedAITemplate(seedConfig)
			}
			if err := ensureAITemplate(manager, aiStore, instance.RoomId, template, bind); err != nil {
				migrationErrors = append(migrationErrors, err)
			}
		}
	}
	return errors.Join(migrationErrors...)
}

func loadSeedConfig() (config.Config, error) {
	var cfg config.Config
	if err := conf.LoadFromYamlBytes(seed517861YAML, &cfg); err != nil {
		return cfg, fmt.Errorf("load embedded room %d seed: %w", seedRoomID, err)
	}
	return cfg, nil
}

func topLevelKeys(data []byte) (map[string]struct{}, error) {
	keys := make(map[string]struct{})
	if len(strings.TrimSpace(string(data))) == 0 {
		return keys, nil
	}
	var values map[string]any
	if err := yaml.Unmarshal(data, &values); err != nil {
		return nil, err
	}
	for key := range values {
		keys[strings.ToLower(strings.TrimSpace(key))] = struct{}{}
	}
	return keys, nil
}

func containsBehaviorConfig(keys map[string]struct{}) bool {
	for key := range keys {
		if _, ok := behaviorConfigKeys[key]; ok {
			return true
		}
	}
	return false
}

func ensureBehaviorBinding(manager *runner.InstanceManager, store *behaviorprofile.Store, roomID int, cfg config.Config) error {
	profiles, err := store.List()
	if err != nil {
		return fmt.Errorf("list behavior profiles for room %d: %w", roomID, err)
	}
	for _, profile := range profiles {
		if profile.Name == seedBehaviorName {
			if err := migrateLegacySeedDanmuLen(store, profile.ID, cfg); err != nil {
				return fmt.Errorf("migrate behavior profile %d for room %d: %w", profile.ID, roomID, err)
			}
			if err := manager.SetBehaviorProfileId(roomID, profile.ID); err != nil {
				return fmt.Errorf("bind behavior profile %d to room %d: %w", profile.ID, roomID, err)
			}
			return nil
		}
	}

	profile := behaviorprofile.FromConfig(seedBehaviorName, cfg)
	if err := store.Create(profile); err != nil {
		return fmt.Errorf("create behavior profile for room %d: %w", roomID, err)
	}
	if err := manager.SetBehaviorProfileId(roomID, profile.ID); err != nil {
		return fmt.Errorf("bind behavior profile %d to room %d: %w", profile.ID, roomID, err)
	}
	return nil
}

// migrateLegacySeedDanmuLen upgrades only the exact, untouched 20-character
// profile shipped by the application. Any user customization makes the
// profile differ from the legacy seed and is therefore preserved.
func migrateLegacySeedDanmuLen(store *behaviorprofile.Store, profileID int64, seedConfig config.Config) error {
	current, err := store.GetByID(profileID)
	if err != nil || current == nil {
		return err
	}
	expected := behaviorprofile.FromConfig(seedBehaviorName, seedConfig)
	expected.DanmuLen = 20

	currentComparable := *current
	currentComparable.ID = 0
	currentComparable.CreatedAt = 0
	currentComparable.UpdatedAt = 0
	if !reflect.DeepEqual(currentComparable, *expected) {
		return nil
	}
	current.DanmuLen = seedConfig.DanmuLen
	return store.Update(current)
}

func ensureAITemplate(manager *runner.InstanceManager, store *aitemplate.Store, roomID int, template *aitemplate.AITemplate, bind bool) error {
	templates, err := store.List()
	if err != nil {
		return fmt.Errorf("list AI templates for room %d: %w", roomID, err)
	}
	var templateID int64
	for _, existing := range templates {
		if existing.Name == seedAITemplateName {
			templateID = existing.ID
			break
		}
	}
	if templateID == 0 {
		templateID, err = store.Create(template)
		if err != nil {
			return fmt.Errorf("create AI template for room %d: %w", roomID, err)
		}
	} else if err := migrateLegacySeedPrompt(store, templateID, template.Prompt); err != nil {
		return fmt.Errorf("migrate AI template %d for room %d: %w", templateID, roomID, err)
	} else if bind {
		// A placeholder may have been seeded on an earlier AI-disabled run. If
		// the room now carries an explicit enabled/legacy configuration, import
		// it into that stable row before binding instead of keeping the placeholder.
		current, getErr := store.GetByIDUnmasked(templateID)
		if getErr != nil {
			return fmt.Errorf("load existing AI template %d for room %d: %w", templateID, roomID, getErr)
		}
		if current == nil {
			return fmt.Errorf("existing AI template %d for room %d was not found", templateID, roomID)
		}
		template.ID = templateID
		template.CreatedAt = current.CreatedAt
		if err := store.Update(template); err != nil {
			return fmt.Errorf("update AI template %d for room %d: %w", templateID, roomID, err)
		}
	}
	if !bind {
		return nil
	}
	if err := manager.SetAiTemplateId(roomID, templateID); err != nil {
		return fmt.Errorf("bind AI template %d to room %d: %w", templateID, roomID, err)
	}
	return nil
}

func migrateLegacySeedPrompt(store *aitemplate.Store, templateID int64, currentSeedPrompt string) error {
	current, err := store.GetByIDUnmasked(templateID)
	if err != nil || current == nil {
		return err
	}
	legacyPrompt := strings.ReplaceAll(currentSeedPrompt, "超过40个字符", "超过20个字符")
	if current.Name != seedAITemplateName || current.Prompt != legacyPrompt {
		return nil
	}
	current.Prompt = currentSeedPrompt
	return store.Update(current)
}

func configuredAITemplate(cfg config.Config) (*aitemplate.AITemplate, bool) {
	if cfg.AI.Enabled {
		provider := strings.TrimSpace(cfg.AI.PrimaryProvider)
		if provider == "" {
			provider = "openai"
		}
		return &aitemplate.AITemplate{
			Name:             seedAITemplateName,
			Provider:         provider,
			APIUrl:           strings.TrimSpace(cfg.AI.PrimaryConfig.APIUrl),
			APIToken:         cfg.AI.PrimaryConfig.APIToken,
			Model:            strings.TrimSpace(cfg.AI.PrimaryConfig.Model),
			Temperature:      cfg.AI.PrimaryConfig.Temperature,
			MaxTokens:        cfg.AI.PrimaryConfig.MaxTokens,
			Prompt:           cfg.AI.Prompt,
			MemoryEnabled:    cfg.AI.MemoryEnabled,
			QPSLimit:         cfg.AI.QPSLimit,
			UserCooldownSec:  cfg.AI.UserCooldownSec,
			RetryCount:       cfg.AI.RetryCount,
			FallbackProvider: strings.TrimSpace(cfg.AI.FallbackProvider),
			FallbackAPIUrl:   strings.TrimSpace(cfg.AI.FallbackConfig.APIUrl),
			FallbackToken:    cfg.AI.FallbackConfig.APIToken,
			FallbackText:     cfg.AI.FallbackText,
		}, true
	}

	switch {
	case strings.EqualFold(strings.TrimSpace(cfg.RobotMode), "ChatGPT"):
		model := strings.TrimSpace(cfg.ChatGPT.Model)
		if model == "" {
			model = defaultAIModel
		}
		return &aitemplate.AITemplate{
			Name:            seedAITemplateName,
			Provider:        "openai",
			APIUrl:          strings.TrimSpace(cfg.ChatGPT.APIUrl),
			APIToken:        cfg.ChatGPT.APIToken,
			Model:           model,
			Temperature:     0.7,
			Prompt:          cfg.ChatGPT.Prompt,
			MemoryEnabled:   true,
			QPSLimit:        1,
			UserCooldownSec: 5,
			RetryCount:      1,
			FallbackText:    defaultFallbackText,
		}, true
	case strings.EqualFold(strings.TrimSpace(cfg.RobotMode), "QingYunKe"):
		return &aitemplate.AITemplate{
			Name:            seedAITemplateName,
			Provider:        "qingyunke",
			Temperature:     0.7,
			Prompt:          cfg.AI.Prompt,
			MemoryEnabled:   false,
			QPSLimit:        1,
			UserCooldownSec: 5,
			RetryCount:      1,
			FallbackText:    defaultFallbackText,
		}, true
	default:
		return nil, false
	}
}

func seedAITemplate(seed config.Config) *aitemplate.AITemplate {
	prompt := strings.TrimSpace(seed.ChatGPT.Prompt)
	if prompt == "" {
		prompt = seed.AI.Prompt
	}
	return &aitemplate.AITemplate{
		Name:            seedAITemplateName,
		Provider:        "openai",
		Model:           defaultAIModel,
		Temperature:     0.7,
		Prompt:          prompt,
		MemoryEnabled:   true,
		QPSLimit:        1,
		UserCooldownSec: 5,
		RetryCount:      1,
		FallbackText:    defaultFallbackText,
	}
}
