package utils

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"

	"github.com/spf13/viper"
)

const (
	DebugOutputStdout = "stdout"
	DebugOutputFile   = "file"

	DebugLevelDebug = "debug"
	DebugLevelInfo  = "info"
	DebugLevelWarn  = "warn"
	DebugLevelError = "error"
)

var (
	debugOutputs = []string{DebugOutputStdout, DebugOutputFile}
	debugLevels  = []string{DebugLevelDebug, DebugLevelInfo, DebugLevelWarn, DebugLevelError}
)

const (
	defaultFile       = ".env"
	defaultConfigType = "dotenv"

	keyAPIKey        = "anthropic_api_key"
	keyMaxTokens     = "max_tokens"
	keyMaxToolRounds = "max_tool_rounds"
	keyDebugOutput   = "debug_output"
	keyDebugLevel    = "debug_level"

	envAPIKey = "ANTHROPIC_API_KEY"

	DefaultCacheDir      = "_env/.cache"
	DefaultOutputDir     = "_env/output"
	DefaultModel         = "claude-haiku-5-5"
	DefaultMaxTokens     = 64000
	DefaultMaxToolRounds = 50
	DefaultDebugOutput   = DebugOutputStdout
	DefaultDebugLevel    = DebugLevelInfo
)

var (
	ErrRead    = errors.New("cfg: read config")
	ErrDecode  = errors.New("cfg: decode config")
	ErrInvalid = errors.New("cfg: invalid value")
)

// Loader reads a config file into T, applies the defaults and validates the result.
type Loader[T any] interface {
	Load(path string, opts ...Option) (T, error)
}

// Option changes the viper instance before the config is decoded.
type Option func(v *viper.Viper)

type defaulter interface {
	setDefaults()
}

type validator interface {
	validate() error
}

type loader[T any] struct{}

type Config struct {
	CacheDir        string `mapstructure:"cache_dir"`
	OutputDir       string `mapstructure:"output_dir"`
	AnthropicAPIKey string `mapstructure:"anthropic_api_key"`
	Model           string `mapstructure:"model"`
	MaxTokens       int64  `mapstructure:"max_tokens"`
	MaxToolRounds   int    `mapstructure:"max_tool_rounds"`
	DebugOutput     string `mapstructure:"debug_output"`
	DebugLevel      string `mapstructure:"debug_level"`
}

var (
	_ Loader[Config] = (*loader[Config])(nil)
	_ defaulter      = (*Config)(nil)
	_ validator      = (*Config)(nil)
)

func NewLoader[T any]() Loader[T] {
	return &loader[T]{}
}

func (l *loader[T]) Load(configPath string, opts ...Option) (T, error) {
	var out T
	v := viper.New()
	for _, opt := range opts {
		opt(v)
	}

	file, err := resolveFile(configPath)
	if err != nil {
		return out, err
	}

	if file != "" {
		v.SetConfigFile(file)
		if !slices.Contains(viper.SupportedExts, strings.TrimPrefix(filepath.Ext(file), ".")) {
			v.SetConfigType(defaultConfigType)
		}

		if err := v.ReadInConfig(); err != nil {
			return out, fmt.Errorf("%w: %s: %v", ErrRead, file, err)
		}
	}

	if err := v.Unmarshal(&out); err != nil {
		return out, fmt.Errorf("%w: %s: %v", ErrDecode, file, err)
	}

	if d, ok := any(&out).(defaulter); ok {
		d.setDefaults()
	}

	if c, ok := any(&out).(validator); ok {
		if err := c.validate(); err != nil {
			return out, err
		}
	}

	return out, nil
}

var current atomic.Pointer[Config]

func WithDebugLevel(level string) Option {
	return func(v *viper.Viper) { v.Set(keyDebugLevel, level) }
}

func WithDebugOutput(output string) Option {
	return func(v *viper.Viper) { v.Set(keyDebugOutput, output) }
}

func withEnv(key string, env string) Option {
	return func(v *viper.Viper) { _ = v.BindEnv(key, env) }
}

// Load reads the app config and makes it the current one, see Get.
func Load(path string, opts ...Option) (*Config, error) {
	opts = append([]Option{withEnv(keyAPIKey, envAPIKey)}, opts...)

	c, err := NewLoader[Config]().Load(path, opts...)
	if err != nil {
		return nil, err
	}

	current.Store(&c)

	Debug("config: log_level=%s cache=%s output=%s model=%s max_tokens=%d max_tool_rounds=%d",
		c.DebugLevel, c.CacheDir, c.OutputDir,
		c.Model, c.MaxTokens, c.MaxToolRounds)

	return &c, nil
}

// Get returns the loaded config, or the defaults when Load was not called.
func Get() *Config {
	if c := current.Load(); c != nil {
		return c
	}

	c := &Config{AnthropicAPIKey: os.Getenv(envAPIKey)}
	c.setDefaults()

	return c
}

func (c *Config) setDefaults() {
	c.DebugOutput = strings.ToLower(c.DebugOutput)
	c.DebugLevel = strings.ToLower(c.DebugLevel)

	if c.CacheDir == "" {
		c.CacheDir = DefaultCacheDir
	}
	if c.OutputDir == "" {
		c.OutputDir = DefaultOutputDir
	}
	if c.Model == "" {
		c.Model = DefaultModel
	}
	if c.MaxTokens == 0 {
		c.MaxTokens = DefaultMaxTokens
	}
	if c.MaxToolRounds == 0 {
		c.MaxToolRounds = DefaultMaxToolRounds
	}
	if c.DebugOutput == "" {
		c.DebugOutput = DefaultDebugOutput
	}
	if c.DebugLevel == "" {
		c.DebugLevel = DefaultDebugLevel
	}
}

func (c *Config) validate() error {
	if c.MaxTokens <= 0 {
		return fmt.Errorf("%w: %s must be a positive number", ErrInvalid, keyMaxTokens)
	}
	if c.MaxToolRounds <= 0 {
		return fmt.Errorf("%w: %s must be a positive number", ErrInvalid, keyMaxToolRounds)
	}
	if !slices.Contains(debugOutputs, c.DebugOutput) {
		return fmt.Errorf("%w: %s must be one of %s", ErrInvalid, keyDebugOutput, strings.Join(debugOutputs, ", "))
	}
	if !slices.Contains(debugLevels, c.DebugLevel) {
		return fmt.Errorf("%w: %s must be one of %s", ErrInvalid, keyDebugLevel, strings.Join(debugLevels, ", "))
	}

	return nil
}

func resolveFile(path string) (string, error) {
	if path != "" {
		if _, err := os.Stat(path); err != nil {
			return "", fmt.Errorf("cfg: config file: %w", err)
		}
		return path, nil
	}

	_, err := os.Stat(defaultFile)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}

	if err != nil {
		return "", fmt.Errorf("cfg: config file: %w", err)
	}

	return defaultFile, nil
}
