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

	keyRunDir           = "run_dir"
	keyRunDB            = "run_db"
	keySourceMapPath    = "source_map_path"
	keySourceMapRoot    = "source_map_root"
	keySourceMapPrivate = "source_map_private"
	keyRecordCalls      = "record_calls"

	envAPIKey = "ANTHROPIC_API_KEY"

	DefaultRunDir        = "_env/runs"
	DefaultRunDB         = "gen.db"
	DefaultSourceMapPath = "_env/.dev_cache/source_map_flow_gen_latest.goyml"
	DefaultSourceMapRoot = "."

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

type Loader[T any] interface {
	Load(path string, opts ...Option) (T, error)
}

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

	RunDir           string `mapstructure:"run_dir"`
	RunDB            string `mapstructure:"run_db"`
	SourceMapPath    string `mapstructure:"source_map_path"`
	SourceMapRoot    string `mapstructure:"source_map_root"`
	SourceMapPrivate bool   `mapstructure:"source_map_private"`
	RecordCalls      bool   `mapstructure:"record_calls"`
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

func withDefault(key string, value any) Option {
	return func(v *viper.Viper) { v.SetDefault(key, value) }
}

func Load(path string, opts ...Option) (*Config, error) {
	base := []Option{
		withEnv(keyAPIKey, envAPIKey),
		withEnv(keyRunDir, "RUN_DIR"),
		withEnv(keyRunDB, "RUN_DB"),
		withEnv(keySourceMapPath, "SOURCE_MAP_PATH"),
		withEnv(keySourceMapRoot, "SOURCE_MAP_ROOT"),
		withEnv(keySourceMapPrivate, "SOURCE_MAP_PRIVATE"),
		withEnv(keyRecordCalls, "RECORD_CALLS"),
		withDefault(keySourceMapPrivate, true),
		withDefault(keyRecordCalls, true),
	}
	opts = append(base, opts...)

	c, err := NewLoader[Config]().Load(path, opts...)
	if err != nil {
		return nil, err
	}

	current.Store(&c)

	Debug(
		"config: log_level=%s cache=%s output=%s model=%s max_tokens=%d max_tool_rounds=%d",
		c.DebugLevel, c.CacheDir, c.OutputDir,
		c.Model, c.MaxTokens, c.MaxToolRounds,
	)

	return &c, nil
}

func Get() *Config {
	if c := current.Load(); c != nil {
		return c
	}

	c := &Config{AnthropicAPIKey: os.Getenv(envAPIKey), SourceMapPrivate: true, RecordCalls: true}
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
	if c.RunDir == "" {
		c.RunDir = DefaultRunDir
	}
	if c.RunDB == "" {
		c.RunDB = DefaultRunDB
	}
	if c.SourceMapPath == "" {
		c.SourceMapPath = DefaultSourceMapPath
	}
	if c.SourceMapRoot == "" {
		c.SourceMapRoot = DefaultSourceMapRoot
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

	if strings.TrimSpace(c.RunDir) == "" {
		return fmt.Errorf("%w: %s must not be empty", ErrInvalid, keyRunDir)
	}

	if strings.TrimSpace(c.RunDB) == "" {
		return fmt.Errorf("%w: %s must not be empty", ErrInvalid, keyRunDB)
	}

	if strings.TrimSpace(c.SourceMapPath) == "" {
		return fmt.Errorf("%w: %s must not be empty", ErrInvalid, keySourceMapPath)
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
