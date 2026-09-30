package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

const (
	envConfigPath = "BIGO_CONFIG_PATH"
)

var envPlaceholderPattern = regexp.MustCompile(`\$\{([^{}:]+)(?::([^{}]*))?\}`)

type Config struct {
	Server   ServerConfig   `yaml:"server"`
	Database DatabaseConfig `yaml:"database"`
	AI       AIConfig       `yaml:"ai"`
	Storage  StorageConfig  `yaml:"storage"`
	Email    EmailConfig    `yaml:"email"`
}

type ServerConfig struct {
	Port string `yaml:"port"`
}

type DatabaseConfig struct {
	DSN             string `yaml:"dsn"`
	MaxIdleConns    int    `yaml:"max_idle_conns"`
	MaxOpenConns    int    `yaml:"max_open_conns"`
	ConnMaxLifetime string `yaml:"conn_max_lifetime"`
	LogLevel        string `yaml:"log_level"`
	AutoMigrate     bool   `yaml:"auto_migrate"`
}

type AIConfig struct {
	Chat       AIProviderConfig `yaml:"chat"`
	Multimodal AIProviderConfig `yaml:"multimodal"`

	// 兼容旧配置：ai.model / ai.api_key / ai.base_url。
	Model   string `yaml:"model"`
	APIKey  string `yaml:"api_key"`
	BaseURL string `yaml:"base_url"`
}

type AIProviderConfig struct {
	Model    string `yaml:"model"`
	APIKey   string `yaml:"api_key"`
	BaseURL  string `yaml:"base_url"`
	ProxyURL string `yaml:"proxy_url"`
}

func (c AIProviderConfig) MaskedAPIKey() string {
	value := strings.TrimSpace(c.APIKey)
	if value == "" {
		return "<empty>"
	}
	if len(value) <= 4 {
		return "****"
	}
	return "****" + value[len(value)-4:]
}

type StorageConfig struct {
	OSS OSSConfig `yaml:"oss"`
}

type OSSConfig struct {
	Endpoint        string `yaml:"endpoint"`
	Bucket          string `yaml:"bucket"`
	AccessKeyID     string `yaml:"access_key_id"`
	AccessKeySecret string `yaml:"access_key_secret"`
	SecurityToken   string `yaml:"security_token"`
	PublicURL       string `yaml:"public_url"`
	Prefix          string `yaml:"prefix"`
	ACL             string `yaml:"acl"`
	UseSSL          bool   `yaml:"use_ssl"`
}

type EmailConfig struct {
	SMTPHost        string `yaml:"smtp_host"`
	SMTPPort        int    `yaml:"smtp_port"`
	Username        string `yaml:"username"`
	Password        string `yaml:"password"`
	FromName        string `yaml:"from_name"`
	FromAddress     string `yaml:"from_address"`
	UseTLS          bool   `yaml:"use_tls"`
	EncryptionKey   string `yaml:"encryption_key"`
	BackupEnabled   bool   `yaml:"backup_enabled"`
	BackupRecipient string `yaml:"backup_recipient"`
	Disabled        bool   `yaml:"-"`
}

func (c EmailConfig) Enabled() bool {
	return !c.Disabled && strings.TrimSpace(c.SMTPHost) != "" && c.SMTPPort > 0 && strings.TrimSpace(c.FromAddress) != ""
}

func Load() (*Config, error) {
	cfg := defaultConfig()

	if explicitPath := strings.TrimSpace(os.Getenv(envConfigPath)); explicitPath != "" {
		if err := loadYAMLFile(explicitPath, cfg, true); err != nil {
			return nil, err
		}
	} else {
		if err := loadYAMLFile("config/application.yml", cfg, false); err != nil {
			return nil, err
		}
		if err := loadYAMLFile("config/application.local.yml", cfg, false); err != nil {
			return nil, err
		}
	}

	normalizeAIConfig(cfg)
	applyEnvOverrides(cfg)
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

func (c *Config) Validate() error {
	if strings.TrimSpace(c.Server.Port) == "" {
		return errors.New("server.port 不能为空")
	}
	if strings.TrimSpace(c.Database.DSN) == "" {
		return errors.New("database.dsn 不能为空")
	}
	if _, err := c.Database.ConnMaxLifetimeDuration(); err != nil {
		return err
	}
	return nil
}

func (c ServerConfig) Address() string {
	port := strings.TrimSpace(c.Port)
	if strings.HasPrefix(port, ":") {
		return port
	}
	return ":" + port
}

func (c DatabaseConfig) ConnMaxLifetimeDuration() (time.Duration, error) {
	duration := strings.TrimSpace(c.ConnMaxLifetime)
	if duration == "" {
		return time.Hour, nil
	}
	parsed, err := time.ParseDuration(duration)
	if err != nil {
		return 0, fmt.Errorf("database.conn_max_lifetime 配置错误: %w", err)
	}
	return parsed, nil
}

func defaultConfig() *Config {
	return &Config{
		Server: ServerConfig{
			Port: "8080",
		},
		Database: DatabaseConfig{
			MaxIdleConns:    10,
			MaxOpenConns:    100,
			ConnMaxLifetime: "1h",
			LogLevel:        "info",
			AutoMigrate:     true,
		},
		Storage: StorageConfig{
			OSS: OSSConfig{
				UseSSL: true,
				Prefix: "bigo/questions",
			},
		},
		Email: EmailConfig{
			SMTPPort: 587,
			FromName: "Bigo 学习提醒",
			UseTLS:   true,
		},
	}
}

func loadYAMLFile(path string, cfg *Config, required bool) error {
	resolved, ok := resolvePath(path)
	if !ok {
		if required {
			return fmt.Errorf("配置文件不存在: %s", path)
		}
		return nil
	}

	content, err := os.ReadFile(resolved)
	if err != nil {
		return fmt.Errorf("读取配置文件失败 %s: %w", resolved, err)
	}
	expanded := expandEnvPlaceholders(string(content))
	if err := yaml.Unmarshal([]byte(expanded), cfg); err != nil {
		return fmt.Errorf("解析配置文件失败 %s: %w", resolved, err)
	}
	return nil
}

func expandEnvPlaceholders(content string) string {
	expanded := content
	for i := 0; i < 10; i++ {
		next := envPlaceholderPattern.ReplaceAllStringFunc(expanded, func(match string) string {
			parts := envPlaceholderPattern.FindStringSubmatch(match)
			if len(parts) == 0 {
				return match
			}

			key := strings.TrimSpace(parts[1])
			if value, ok := os.LookupEnv(key); ok {
				return value
			}
			if len(parts) >= 3 {
				return parts[2]
			}
			return ""
		})
		if next == expanded {
			return next
		}
		expanded = next
	}
	return expanded
}

func resolvePath(path string) (string, bool) {
	if filepath.IsAbs(path) {
		return path, fileExists(path)
	}

	current, err := os.Getwd()
	if err != nil {
		return path, fileExists(path)
	}

	for i := 0; i < 5; i++ {
		candidate := filepath.Join(current, path)
		if fileExists(candidate) {
			return candidate, true
		}

		parent := filepath.Dir(current)
		if parent == current {
			break
		}
		current = parent
	}

	return path, false
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func applyEnvOverrides(cfg *Config) {
	setStringFromEnv(&cfg.Server.Port, "BIGO_SERVER_PORT", "SERVER_PORT", "PORT")
	setStringFromEnv(&cfg.Database.DSN, "BIGO_DATABASE_DSN", "DATABASE_DSN", "MYSQL_DSN")
	setIntFromEnv(&cfg.Database.MaxIdleConns, "BIGO_DATABASE_MAX_IDLE_CONNS")
	setIntFromEnv(&cfg.Database.MaxOpenConns, "BIGO_DATABASE_MAX_OPEN_CONNS")
	setStringFromEnv(&cfg.Database.ConnMaxLifetime, "BIGO_DATABASE_CONN_MAX_LIFETIME")
	setStringFromEnv(&cfg.Database.LogLevel, "BIGO_DATABASE_LOG_LEVEL")
	setBoolFromEnv(&cfg.Database.AutoMigrate, "BIGO_DATABASE_AUTO_MIGRATE")

	setStringFromEnv(&cfg.AI.Chat.Model, "BIGO_AI_CHAT_MODEL", "BIGO_AI_MODEL", "OPENAI_MODEL")
	setStringFromEnv(&cfg.AI.Chat.APIKey, "BIGO_AI_CHAT_API_KEY", "DEEPSEEK_KEY", "MIMO_KEY", "OPENAI_API_KEY")
	setStringFromEnv(&cfg.AI.Chat.BaseURL, "BIGO_AI_CHAT_BASE_URL", "BIGO_OPENAI_BASE_URL", "OPENAI_API_BASE", "OPENAI_BASE_URL")
	setStringFromEnv(&cfg.AI.Chat.ProxyURL, "BIGO_AI_CHAT_PROXY_URL")

	setStringFromEnv(&cfg.AI.Multimodal.Model, "BIGO_AI_MULTIMODAL_MODEL", "BIGO_AI_MODEL", "OPENAI_MODEL")
	setStringFromEnv(&cfg.AI.Multimodal.APIKey, "BIGO_AI_MULTIMODAL_API_KEY", "DEEPSEEK_KEY", "MIMO_KEY", "OPENAI_API_KEY")
	setStringFromEnv(&cfg.AI.Multimodal.BaseURL, "BIGO_AI_MULTIMODAL_BASE_URL", "BIGO_OPENAI_BASE_URL", "OPENAI_API_BASE", "OPENAI_BASE_URL")
	setStringFromEnv(&cfg.AI.Multimodal.ProxyURL, "BIGO_AI_MULTIMODAL_PROXY_URL")

	setStringFromEnv(&cfg.Storage.OSS.Endpoint, "BIGO_OSS_ENDPOINT", "ALIYUN_OSS_ENDPOINT")
	setStringFromEnv(&cfg.Storage.OSS.Bucket, "BIGO_OSS_BUCKET", "ALIYUN_OSS_BUCKET")
	setStringFromEnv(&cfg.Storage.OSS.AccessKeyID, "BIGO_OSS_ACCESS_KEY_ID", "ALIYUN_OSS_ACCESS_KEY_ID", "OSS_ACCESS_KEY_ID")
	setStringFromEnv(&cfg.Storage.OSS.AccessKeySecret, "BIGO_OSS_ACCESS_KEY_SECRET", "ALIYUN_OSS_ACCESS_KEY_SECRET", "OSS_ACCESS_KEY_SECRET")
	setStringFromEnv(&cfg.Storage.OSS.SecurityToken, "BIGO_OSS_SECURITY_TOKEN", "ALIYUN_OSS_SECURITY_TOKEN", "OSS_SECURITY_TOKEN")
	setStringFromEnv(&cfg.Storage.OSS.PublicURL, "BIGO_OSS_PUBLIC_URL", "ALIYUN_OSS_PUBLIC_URL")
	setStringFromEnv(&cfg.Storage.OSS.Prefix, "BIGO_OSS_PREFIX", "ALIYUN_OSS_PREFIX")
	setStringFromEnv(&cfg.Storage.OSS.ACL, "BIGO_OSS_ACL", "ALIYUN_OSS_ACL")
	setBoolFromEnv(&cfg.Storage.OSS.UseSSL, "BIGO_OSS_USE_SSL", "ALIYUN_OSS_USE_SSL")

	setStringFromEnv(&cfg.Email.SMTPHost, "BIGO_SMTP_HOST")
	setIntFromEnv(&cfg.Email.SMTPPort, "BIGO_SMTP_PORT")
	setStringFromEnv(&cfg.Email.Username, "BIGO_SMTP_USERNAME")
	setStringFromEnv(&cfg.Email.Password, "BIGO_SMTP_PASSWORD")
	setStringFromEnv(&cfg.Email.FromName, "BIGO_SMTP_FROM_NAME")
	setStringFromEnv(&cfg.Email.FromAddress, "BIGO_SMTP_FROM_ADDRESS")
	setBoolFromEnv(&cfg.Email.UseTLS, "BIGO_SMTP_USE_TLS")
	setStringFromEnv(&cfg.Email.EncryptionKey, "BIGO_SETTINGS_ENCRYPTION_KEY")
	setBoolFromEnv(&cfg.Email.BackupEnabled, "BIGO_BACKUP_EMAIL_ENABLED")
	setStringFromEnv(&cfg.Email.BackupRecipient, "BIGO_BACKUP_EMAIL_RECIPIENT")
}

func normalizeAIConfig(cfg *Config) {
	legacy := AIProviderConfig{
		Model:   strings.TrimSpace(cfg.AI.Model),
		APIKey:  strings.TrimSpace(cfg.AI.APIKey),
		BaseURL: strings.TrimSpace(cfg.AI.BaseURL),
	}

	applyAIProviderDefaults(&cfg.AI.Chat, legacy, "gpt-4o-mini")
	applyAIProviderDefaults(&cfg.AI.Multimodal, legacy, "gpt-4o-mini")
}

func applyAIProviderDefaults(target *AIProviderConfig, legacy AIProviderConfig, defaultModel string) {
	if strings.TrimSpace(target.Model) == "" {
		target.Model = firstNonEmpty(legacy.Model, defaultModel)
	}
	if strings.TrimSpace(target.APIKey) == "" {
		target.APIKey = legacy.APIKey
	}
	if strings.TrimSpace(target.BaseURL) == "" {
		target.BaseURL = legacy.BaseURL
	}
}

func setStringFromEnv(target *string, keys ...string) {
	if value := firstEnv(keys...); value != "" {
		*target = value
	}
}

func setIntFromEnv(target *int, keys ...string) {
	if value := firstEnv(keys...); value != "" {
		parsed, err := strconv.Atoi(value)
		if err == nil {
			*target = parsed
		}
	}
}

func setBoolFromEnv(target *bool, keys ...string) {
	if value := firstEnv(keys...); value != "" {
		parsed, err := strconv.ParseBool(value)
		if err == nil {
			*target = parsed
		}
	}
}

func firstEnv(keys ...string) string {
	for _, key := range keys {
		if value := strings.TrimSpace(os.Getenv(key)); value != "" {
			return value
		}
	}
	return ""
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			return trimmed
		}
	}
	return ""
}
