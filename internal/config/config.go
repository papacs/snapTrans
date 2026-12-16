package config

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"snaptrans/internal/jsonfile"
)

type Config struct {
	Features                  Features `json:"features"`
	UILanguage                string   `json:"uiLanguage"`
	Theme                     string   `json:"theme"`
	ShortcutKey               string   `json:"shortcutKey"`
	ScreenshotShortcutKey     string   `json:"screenshotShortcutKey"`
	APIKey                    string   `json:"apiKey"`
	BaseURL                   string   `json:"baseURL"`
	Model                     string   `json:"model"`
	Provider                  string   `json:"provider"`
	CodexPath                 string   `json:"codexPath"`
	CodexModel                string   `json:"codexModel"`
	CodexReasoningEffort      string   `json:"codexReasoningEffort"`
	DirectImageInput          bool     `json:"directImageInput"`
	FastTranslation           bool     `json:"fastTranslation"`
	ReplyShortcutKey          string   `json:"replyShortcutKey"`
	RapidOCRPath              string   `json:"rapidOCRPath"`
	RapidOCRTimeoutSeconds    int      `json:"rapidOCRTimeoutSeconds"`
	TranslationTimeoutSeconds int      `json:"translationTimeoutSeconds"`
	AutoDirection             bool     `json:"autoDirection"`
	TargetLanguage            string   `json:"targetLanguage"`
	OCRLanguage               string   `json:"ocrLanguage"`
	SystemPrompt              string   `json:"systemPrompt"`
	Glossary                  string   `json:"glossary"`
	PersistentOCR             bool     `json:"persistentOCR"`
	LowMemoryMode             bool     `json:"lowMemoryMode"`
	OCRIdleMinutes            int      `json:"ocrIdleMinutes"`
	AutoCopy                  bool     `json:"autoCopy"`
	RecordHistory             bool     `json:"recordHistory"`
}

// persistedConfig accepts both the current generic LLM fields and the
// DeepSeek-specific fields written by versions before LiteLLM support.
type persistedConfig struct {
	Features                  *persistedFeatures `json:"features"`
	UILanguage                string             `json:"uiLanguage"`
	Theme                     string             `json:"theme"`
	ShortcutKey               string             `json:"shortcutKey"`
	ScreenshotShortcutKey     string             `json:"screenshotShortcutKey"`
	APIKey                    string             `json:"apiKey"`
	BaseURL                   string             `json:"baseURL"`
	Model                     string             `json:"model"`
	Provider                  string             `json:"provider"`
	CodexPath                 string             `json:"codexPath"`
	CodexModel                string             `json:"codexModel"`
	CodexReasoningEffort      string             `json:"codexReasoningEffort"`
	DirectImageInput          bool               `json:"directImageInput"`
	FastTranslation           *bool              `json:"fastTranslation"`
	ReplyShortcutKey          string             `json:"replyShortcutKey"`
	DeepSeekAPIKey            string             `json:"deepSeekAPIKey"`
	DeepSeekBaseURL           string             `json:"deepSeekBaseURL"`
	DeepSeekModel             string             `json:"deepSeekModel"`
	RapidOCRPath              string             `json:"rapidOCRPath"`
	RapidOCRTimeoutSeconds    int                `json:"rapidOCRTimeoutSeconds"`
	TranslationTimeoutSeconds int                `json:"translationTimeoutSeconds"`
	AutoDirection             *bool              `json:"autoDirection"`
	TargetLanguage            string             `json:"targetLanguage"`
	OCRLanguage               string             `json:"ocrLanguage"`
	SystemPrompt              string             `json:"systemPrompt"`
	Glossary                  string             `json:"glossary"`
	PersistentOCR             *bool              `json:"persistentOCR"`
	LowMemoryMode             bool               `json:"lowMemoryMode"`
	OCRIdleMinutes            *int               `json:"ocrIdleMinutes"`
	AutoCopy                  *bool              `json:"autoCopy"`
	RecordHistory             *bool              `json:"recordHistory"`
}

func (p persistedConfig) Config() Config {
	idle := Default().OCRIdleMinutes
	if p.OCRIdleMinutes != nil {
		idle = *p.OCRIdleMinutes
	}
	return Config{
		LowMemoryMode:             p.LowMemoryMode,
		OCRIdleMinutes:            idle,
		Features:                  loadedFeatures(p.Features),
		UILanguage:                p.UILanguage,
		Theme:                     p.Theme,
		ShortcutKey:               p.ShortcutKey,
		ScreenshotShortcutKey:     p.ScreenshotShortcutKey,
		APIKey:                    firstNonEmpty(p.APIKey, p.DeepSeekAPIKey),
		BaseURL:                   firstNonEmpty(p.BaseURL, p.DeepSeekBaseURL),
		Model:                     firstNonEmpty(p.Model, p.DeepSeekModel),
		Provider:                  p.Provider,
		CodexPath:                 p.CodexPath,
		CodexModel:                p.CodexModel,
		CodexReasoningEffort:      p.CodexReasoningEffort,
		DirectImageInput:          p.DirectImageInput,
		FastTranslation:           p.FastTranslation == nil || *p.FastTranslation,
		ReplyShortcutKey:          p.ReplyShortcutKey,
		RapidOCRPath:              p.RapidOCRPath,
		RapidOCRTimeoutSeconds:    p.RapidOCRTimeoutSeconds,
		TranslationTimeoutSeconds: p.TranslationTimeoutSeconds,
		AutoDirection:             p.AutoDirection == nil || *p.AutoDirection,
		TargetLanguage:            p.TargetLanguage,
		OCRLanguage:               p.OCRLanguage,
		SystemPrompt:              p.SystemPrompt,
		Glossary:                  p.Glossary,
		PersistentOCR:             p.PersistentOCR == nil || *p.PersistentOCR,
		AutoCopy:                  p.AutoCopy != nil && *p.AutoCopy,
		RecordHistory:             p.RecordHistory == nil || *p.RecordHistory,
	}
}

type Store struct {
	Path    string
	EnvPath string
}

func Default() Config {
	return Config{
		Features:                  DefaultFeatures(),
		UILanguage:                "zh-CN",
		Theme:                     "light",
		ShortcutKey:               "Alt+Q",
		ScreenshotShortcutKey:     "Alt+W",
		BaseURL:                   "https://api.deepseek.com",
		Model:                     "deepseek-v4-flash",
		Provider:                  "openai-compatible",
		CodexReasoningEffort:      "low",
		FastTranslation:           true,
		ReplyShortcutKey:          "Alt+R",
		RapidOCRPath:              "./RapidOCR-json_v0.2.0",
		RapidOCRTimeoutSeconds:    15,
		TranslationTimeoutSeconds: 60,
		AutoDirection:             true,
		TargetLanguage:            "to-zh",
		OCRLanguage:               "default",
		PersistentOCR:             true,
		OCRIdleMinutes:            5,
		RecordHistory:             true,
	}
}

func NewStore(appName string) (*Store, error) {
	if strings.TrimSpace(appName) == "" {
		return nil, errors.New("app name is required")
	}

	base, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}

	return &Store{
		Path:    filepath.Join(base, appName, "config.json"),
		EnvPath: ".env",
	}, nil
}

func NewStoreAt(path string, envPath string) *Store {
	return &Store{Path: path, EnvPath: envPath}
}

func (s *Store) Load() (Config, error) {
	cfg := Default()
	env, envErr := readEnvFile(s.EnvPath)
	applyEnvOverrides(&cfg, env)

	if s.Path == "" {
		return cfg, envErr
	}

	raw, err := jsonfile.ReadValidated(s.Path, func(raw []byte) error {
		var decoded *persistedConfig
		if err := json.Unmarshal(raw, &decoded); err != nil {
			return err
		}
		if decoded == nil {
			return errors.New("config must be a JSON object")
		}
		return nil
	})
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return cfg, nil
		}
		return cfg, err
	}

	var saved persistedConfig
	if err := json.Unmarshal(raw, &saved); err != nil {
		return cfg, err
	}

	// A v0.2.1 settings save omits this field. Respect a prior opt-out
	// without merging credentials, endpoints or other stale settings.
	if saved.RecordHistory == nil {
		var backup struct {
			RecordHistory *bool `json:"recordHistory"`
		}
		if data, err := os.ReadFile(s.Path + ".bak"); err == nil && json.Unmarshal(data, &backup) == nil {
			saved.RecordHistory = backup.RecordHistory
		}
	}
	loaded := saved.Config()
	if strings.HasPrefix(loaded.APIKey, secretPrefix) {
		plain, err := decryptSecret(loaded.APIKey)
		if err != nil {
			return cfg, fmt.Errorf("decrypt api key: %w", err)
		}
		loaded.APIKey = plain
	}
	// Only missing flags inherit the .env value. Older .env.sample files
	// commonly set both flags to true, even after the user saved false.
	if saved.PersistentOCR == nil {
		loaded.PersistentOCR = cfg.PersistentOCR
	}
	if saved.AutoDirection == nil && saved.TargetLanguage == "" {
		loaded.AutoDirection = cfg.AutoDirection
	}
	applyEnvFallback(&loaded, env)
	return loaded, nil
}

func (s *Store) Save(cfg Config) error {
	if s.Path == "" {
		return errors.New("config path is required")
	}

	cfg = cfg.WithDefaults()
	if err := os.MkdirAll(filepath.Dir(s.Path), 0o700); err != nil {
		return err
	}

	saved := cfg
	encrypted, err := encryptSecret(cfg.APIKey)
	if err != nil {
		return fmt.Errorf("encrypt api key: %w", err)
	}
	saved.APIKey = encrypted

	raw, err := json.MarshalIndent(saved, "", "  ")
	if err != nil {
		return err
	}

	// Keep both copies in sync when changing consent, including the first
	// save with recording disabled. Other edits keep the previous revision.
	resetHistoryPreference := !cfg.RecordHistory

	// Legacy versions stored plaintext keys. Never copy those bytes into a
	// recovery file while migrating to DPAPI, including an older backup.
	for _, path := range []string{s.Path, s.Path + ".bak"} {
		previousRaw, err := os.ReadFile(path)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		var previous persistedConfig
		if json.Unmarshal(previousRaw, &previous) == nil {
			if path == s.Path && previous.RecordHistory != nil {
				resetHistoryPreference = *previous.RecordHistory != cfg.RecordHistory
			}
			for _, key := range []string{previous.APIKey, previous.DeepSeekAPIKey} {
				if key != "" && !strings.HasPrefix(key, secretPrefix) {
					return jsonfile.Reset(s.Path, raw)
				}
			}
		}
	}
	if resetHistoryPreference {
		return jsonfile.Reset(s.Path, raw)
	}
	return jsonfile.Write(s.Path, raw)
}

func (c Config) WithDefaults() Config {
	defaults := Default()
	switch c.OCRIdleMinutes {
	case 0, 1, 5, 15:
	default:
		c.OCRIdleMinutes = defaults.OCRIdleMinutes
	}
	if c.TargetLanguage != "to-en" && c.TargetLanguage != "to-th" {
		c.TargetLanguage = defaults.TargetLanguage
	}
	if c.OCRLanguage != "th" && c.OCRLanguage != "auto" {
		c.OCRLanguage = defaults.OCRLanguage
	}
	if c.Provider == "" {
		c.Provider = defaults.Provider
	}
	c.CodexPath = strings.TrimSpace(c.CodexPath)
	c.CodexModel = strings.TrimSpace(c.CodexModel)
	switch c.CodexReasoningEffort {
	case "default", "none", "low", "medium", "high", "xhigh":
	default:
		c.CodexReasoningEffort = defaults.CodexReasoningEffort
	}
	if strings.TrimSpace(c.ReplyShortcutKey) == "" {
		c.ReplyShortcutKey = defaults.ReplyShortcutKey
	}
	if c.UILanguage != "zh-CN" && c.UILanguage != "en" {
		c.UILanguage = defaults.UILanguage
	}
	if c.Theme != "light" && c.Theme != "dark" {
		c.Theme = defaults.Theme
	}
	if strings.TrimSpace(c.ShortcutKey) == "" {
		c.ShortcutKey = defaults.ShortcutKey
	}
	if strings.TrimSpace(c.ScreenshotShortcutKey) == "" {
		c.ScreenshotShortcutKey = defaults.ScreenshotShortcutKey
	}
	if strings.TrimSpace(c.BaseURL) == "" {
		c.BaseURL = defaults.BaseURL
	}
	if strings.TrimSpace(c.Model) == "" {
		c.Model = defaults.Model
	}
	if strings.TrimSpace(c.RapidOCRPath) == "" {
		c.RapidOCRPath = defaults.RapidOCRPath
	}
	if c.RapidOCRTimeoutSeconds <= 0 {
		c.RapidOCRTimeoutSeconds = defaults.RapidOCRTimeoutSeconds
	}
	if c.TranslationTimeoutSeconds <= 0 {
		c.TranslationTimeoutSeconds = defaults.TranslationTimeoutSeconds
	}
	// Migrate only the retired default on the official endpoint; gateway aliases stay untouched.
	if endpoint, err := url.Parse(c.BaseURL); err == nil && strings.EqualFold(endpoint.Hostname(), "api.deepseek.com") && c.Model == "deepseek-chat" {
		c.Model = defaults.Model
	}
	return c
}

func readEnvFile(path string) (map[string]string, error) {
	values := map[string]string{}
	if strings.TrimSpace(path) == "" {
		return values, nil
	}

	file, err := os.Open(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return values, nil
		}
		return values, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}

		key = strings.TrimSpace(key)
		value = strings.Trim(strings.TrimSpace(value), `"'`)
		values[key] = value
	}

	return values, scanner.Err()
}

func applyEnvFallback(cfg *Config, env map[string]string) {
	if cfg.APIKey == "" {
		cfg.APIKey = firstNonEmpty(env["LLM_API_KEY"], env["LITELLM_API_KEY"], env["DEEPSEEK_API_KEY"])
	}
	if cfg.BaseURL == "" {
		cfg.BaseURL = firstNonEmpty(env["LLM_BASE_URL"], env["LITELLM_BASE_URL"], env["DEEPSEEK_BASE_URL"])
	}
	if cfg.Model == "" {
		cfg.Model = firstNonEmpty(env["LLM_MODEL"], env["LITELLM_MODEL"], env["DEEPSEEK_MODEL"])
	}
	if cfg.RapidOCRPath == "" {
		cfg.RapidOCRPath = env["RAPIDOCR_EXE_PATH"]
	}
	if cfg.ShortcutKey == "" {
		cfg.ShortcutKey = env["SNAPTRANS_SHORTCUT"]
	}
	if cfg.ScreenshotShortcutKey == "" {
		cfg.ScreenshotShortcutKey = env["SNAPTRANS_SCREENSHOT_SHORTCUT"]
	}
	if cfg.RapidOCRTimeoutSeconds <= 0 && env["RAPIDOCR_TIMEOUT_SECONDS"] != "" {
		if parsed, err := strconv.Atoi(env["RAPIDOCR_TIMEOUT_SECONDS"]); err == nil {
			cfg.RapidOCRTimeoutSeconds = parsed
		}
	}
	if cfg.TranslationTimeoutSeconds <= 0 && env["SNAPTRANS_TRANSLATION_TIMEOUT_SECONDS"] != "" {
		if parsed, err := strconv.Atoi(env["SNAPTRANS_TRANSLATION_TIMEOUT_SECONDS"]); err == nil {
			cfg.TranslationTimeoutSeconds = parsed
		}
	}
	*cfg = cfg.WithDefaults()
}

func applyEnvOverrides(cfg *Config, env map[string]string) {
	if flag, err := strconv.ParseBool(env["SNAPTRANS_AUTO_DIRECTION"]); err == nil {
		cfg.AutoDirection = flag
	}
	if flag, err := strconv.ParseBool(env["SNAPTRANS_PERSISTENT_OCR"]); err == nil {
		cfg.PersistentOCR = flag
	}
	if value := firstNonEmpty(env["LLM_API_KEY"], env["LITELLM_API_KEY"], env["DEEPSEEK_API_KEY"]); value != "" {
		cfg.APIKey = value
	}
	if value := firstNonEmpty(env["LLM_BASE_URL"], env["LITELLM_BASE_URL"], env["DEEPSEEK_BASE_URL"]); value != "" {
		cfg.BaseURL = value
	}
	if value := firstNonEmpty(env["LLM_MODEL"], env["LITELLM_MODEL"], env["DEEPSEEK_MODEL"]); value != "" {
		cfg.Model = value
	}
	if env["RAPIDOCR_EXE_PATH"] != "" {
		cfg.RapidOCRPath = env["RAPIDOCR_EXE_PATH"]
	}
	if env["SNAPTRANS_SHORTCUT"] != "" {
		cfg.ShortcutKey = env["SNAPTRANS_SHORTCUT"]
	}
	if env["SNAPTRANS_SCREENSHOT_SHORTCUT"] != "" {
		cfg.ScreenshotShortcutKey = env["SNAPTRANS_SCREENSHOT_SHORTCUT"]
	}
	if env["RAPIDOCR_TIMEOUT_SECONDS"] != "" {
		if parsed, err := strconv.Atoi(env["RAPIDOCR_TIMEOUT_SECONDS"]); err == nil {
			cfg.RapidOCRTimeoutSeconds = parsed
		}
	}
	if env["SNAPTRANS_TRANSLATION_TIMEOUT_SECONDS"] != "" {
		if parsed, err := strconv.Atoi(env["SNAPTRANS_TRANSLATION_TIMEOUT_SECONDS"]); err == nil {
			cfg.TranslationTimeoutSeconds = parsed
		}
	}
	*cfg = cfg.WithDefaults()
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}
