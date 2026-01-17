package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"ossviewer/internal/logger"
)

// Config 应用配置
type Config struct {
	// 阿里云配置
	Aliyun AliyunConfig `json:"aliyun"`

	// 应用配置
	App AppConfig `json:"app"`

	// 日志配置
	Logger LoggerConfig `json:"logger"`
}

// AliyunConfig 阿里云配置
type AliyunConfig struct {
	AccessKeyID     string `json:"access_key_id"`
	AccessKeySecret string `json:"access_key_secret"`
	Endpoint        string `json:"endpoint"`
	BucketName      string `json:"bucket_name"`
	SecurityToken   string `json:"security_token,omitempty"`
	Region          string `json:"region,omitempty"`
	Profiles        []ProfileConfig `json:"profiles,omitempty"`
}

// ProfileConfig 阿里云账号配置
type ProfileConfig struct {
	Name            string `json:"name"`
	AccessKeyID     string `json:"access_key_id"`
	AccessKeySecret string `json:"access_key_secret"`
	Endpoint        string `json:"endpoint"`
	BucketName      string `json:"bucket_name"`
	SecurityToken   string `json:"security_token,omitempty"`
	Region          string `json:"region,omitempty"`
	IsDefault       bool   `json:"is_default,omitempty"`
}

// AppConfig 应用配置
type AppConfig struct {
	Name         string `json:"name"`
	Version      string `json:"version"`
	WindowWidth  int    `json:"window_width"`
	WindowHeight int    `json:"window_height"`
	Language     string `json:"language"`
	Theme        string `json:"theme"`
}

// LoggerConfig 日志配置
type LoggerConfig struct {
	Level      string `json:"level"`
	Format     string `json:"format"`
	OutputFile string `json:"output_file"`
	EnableConsole bool `json:"enable_console"`
}

// ConfigManager 配置管理器
type ConfigManager struct {
	config     *Config
	configPath string
	logger     *logger.Logger
}

// NewConfigManager 创建配置管理器
func NewConfigManager() (*ConfigManager, error) {
	logger := logger.NewLogger()

	// 获取配置目录
	configDir, err := getConfigDir()
	if err != nil {
		logger.Warn("Failed to get config directory", "error", err)
		configDir = "."
	}

	configPath := filepath.Join(configDir, "config.json")
	manager := &ConfigManager{
		configPath: configPath,
		logger:     logger,
	}

	// 加载配置
	if err := manager.loadConfig(); err != nil {
		logger.Warn("Failed to load config", "error", err)
		// 如果加载失败，创建默认配置
		manager.config = getDefaultConfig()
		manager.saveConfig()
	}

	logger.Info("Config manager initialized", "config_path", configPath)
	return manager, nil
}

// loadConfig 从文件加载配置
func (c *ConfigManager) loadConfig() error {
	// 首先尝试从文件加载
	if c.fileExists(c.configPath) {
		data, err := os.ReadFile(c.configPath)
		if err != nil {
			return fmt.Errorf("failed to read config file: %w", err)
		}

		var config Config
		if err := json.Unmarshal(data, &config); err != nil {
			return fmt.Errorf("failed to parse config file: %w", err)
		}

		// 从环境变量覆盖配置
		config.loadFromEnv()
		c.config = &config
		return nil
	}

	// 如果文件不存在，使用环境变量或默认配置
	c.config = getDefaultConfig()
	c.config.loadFromEnv()
	return nil
}

// saveConfig 保存配置到文件
func (c *ConfigManager) saveConfig() error {
	// 确保配置目录存在
	if err := os.MkdirAll(filepath.Dir(c.configPath), 0755); err != nil {
		c.logger.Error("Failed to create config directory", "error", err)
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	// 序列化为 JSON
	data, err := json.MarshalIndent(c.config, "", "  ")
	if err != nil {
		c.logger.Error("Failed to marshal config", "error", err)
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	// 写入文件
	if err := os.WriteFile(c.configPath, data, 0644); err != nil {
		c.logger.Error("Failed to write config file", "error", err)
		return fmt.Errorf("failed to write config file: %w", err)
	}

	c.logger.Info("Config saved successfully", "path", c.configPath)
	return nil
}

// GetConfig 获取当前配置
func (c *ConfigManager) GetConfig() *Config {
	return c.config
}

// UpdateConfig 更新配置
func (c *ConfigManager) UpdateConfig(config *Config) error {
	c.config = config
	return c.saveConfig()
}

// GetAliyunConfig 获取阿里云配置
func (c *ConfigManager) GetAliyunConfig() *AliyunConfig {
	return &c.config.Aliyun
}

// GetCurrentProfile 获取当前使用的配置档案
func (c *ConfigManager) GetCurrentProfile() *ProfileConfig {
	if len(c.config.Aliyun.Profiles) == 0 {
		// 如果没有档案，返回基本配置作为默认档案
		return &ProfileConfig{
			Name:            "default",
			AccessKeyID:     c.config.Aliyun.AccessKeyID,
			AccessKeySecret: c.config.Aliyun.AccessKeySecret,
			Endpoint:        c.config.Aliyun.Endpoint,
			BucketName:      c.config.Aliyun.BucketName,
			SecurityToken:   c.config.Aliyun.SecurityToken,
			Region:          c.config.Aliyun.Region,
			IsDefault:       true,
		}
	}

	// 查找默认档案
	for _, profile := range c.config.Aliyun.Profiles {
		if profile.IsDefault {
			return &profile
		}
	}

	// 如果没有标记为默认的档案，返回第一个
	return &c.config.Aliyun.Profiles[0]
}

// GetProfiles 获取所有配置档案
func (c *ConfigManager) GetProfiles() []ProfileConfig {
	return c.config.Aliyun.Profiles
}

// AddProfile 添加配置档案
func (c *ConfigManager) AddProfile(profile ProfileConfig) error {
	// 检查档案名是否已存在
	for i, p := range c.config.Aliyun.Profiles {
		if p.Name == profile.Name {
			c.config.Aliyun.Profiles[i] = profile
			return c.saveConfig()
		}
	}

	// 添加新档案
	c.config.Aliyun.Profiles = append(c.config.Aliyun.Profiles, profile)
	return c.saveConfig()
}

// RemoveProfile 移除配置档案
func (c *ConfigManager) RemoveProfile(name string) error {
	for i, profile := range c.config.Aliyun.Profiles {
		if profile.Name == name {
			c.config.Aliyun.Profiles = append(c.config.Aliyun.Profiles[:i], c.config.Aliyun.Profiles[i+1:]...)
			return c.saveConfig()
		}
	}
	return fmt.Errorf("profile not found: %s", name)
}

// SetDefaultProfile 设置默认档案
func (c *ConfigManager) SetDefaultProfile(name string) error {
	for i := range c.config.Aliyun.Profiles {
		c.config.Aliyun.Profiles[i].IsDefault = c.config.Aliyun.Profiles[i].Name == name
	}
	return c.saveConfig()
}

// fileExists 检查文件是否存在
func (c *ConfigManager) fileExists(filename string) bool {
	_, err := os.Stat(filename)
	return err == nil
}

// getConfigDir 获取配置目录
func getConfigDir() (string, error) {
	// 优先使用环境变量
	if configDir := os.Getenv("OSSVIEWER_CONFIG_DIR"); configDir != "" {
		return configDir, nil
	}

	// Windows: %APPDATA%/ossviewer
	if appData := os.Getenv("APPDATA"); appData != "" {
		return filepath.Join(appData, "ossviewer"), nil
	}

	// macOS: ~/Library/Application Support/ossviewer
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(homeDir, ".config", "ossviewer"), nil
}

// getDefaultConfig 获取默认配置
func getDefaultConfig() *Config {
	return &Config{
		Aliyun: AliyunConfig{
			Endpoint: "https://oss-cn-hangzhou.aliyuncs.com",
			Region:   "cn-hangzhou",
		},
		App: AppConfig{
			Name:         "OSSViewer",
			Version:      "1.0.0",
			WindowWidth:  1200,
			WindowHeight: 800,
			Language:     "zh-CN",
			Theme:        "light",
		},
		Logger: LoggerConfig{
			Level:         "info",
			Format:        "json",
			OutputFile:    "logs/ossviewer.log",
			EnableConsole: true,
		},
	}
}

// loadFromEnv 从环境变量加载配置
func (c *Config) loadFromEnv() {
	// 阿里云配置
	if accessKeyID := os.Getenv("ALIYUN_ACCESS_KEY_ID"); accessKeyID != "" {
		c.Aliyun.AccessKeyID = accessKeyID
	}
	if accessKeySecret := os.Getenv("ALIYUN_ACCESS_KEY_SECRET"); accessKeySecret != "" {
		c.Aliyun.AccessKeySecret = accessKeySecret
	}
	if endpoint := os.Getenv("ALIYUN_OSS_ENDPOINT"); endpoint != "" {
		c.Aliyun.Endpoint = endpoint
	}
	if bucketName := os.Getenv("ALIYUN_OSS_BUCKET"); bucketName != "" {
		c.Aliyun.BucketName = bucketName
	}
	if securityToken := os.Getenv("ALIYUN_SECURITY_TOKEN"); securityToken != "" {
		c.Aliyun.SecurityToken = securityToken
	}
	if region := os.Getenv("ALIYUN_REGION"); region != "" {
		c.Aliyun.Region = region
	}

	// 应用配置
	if windowWidth := os.Getenv("OSSVIEWER_WINDOW_WIDTH"); windowWidth != "" {
		fmt.Sscanf(windowWidth, "%d", &c.App.WindowWidth)
	}
	if windowHeight := os.Getenv("OSSVIEWER_WINDOW_HEIGHT"); windowHeight != "" {
		fmt.Sscanf(windowHeight, "%d", &c.App.WindowHeight)
	}
	if language := os.Getenv("OSSVIEWER_LANGUAGE"); language != "" {
		c.App.Language = language
	}
	if theme := os.Getenv("OSSVIEWER_THEME"); theme != "" {
		c.App.Theme = theme
	}

	// 日志配置
	if logLevel := os.Getenv("OSSVIEWER_LOG_LEVEL"); logLevel != "" {
		c.Logger.Level = logLevel
	}
	if logFile := os.Getenv("OSSVIEWER_LOG_FILE"); logFile != "" {
		c.Logger.OutputFile = logFile
	}
}