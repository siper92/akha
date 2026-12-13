package utils

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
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
	defaultFile = ".env"

	keyCacheDir      = "cache_dir"
	keyDB            = "db"
	keyOutputDir     = "output_dir"
	keyAPIKey        = "anthropic_api_key"
	keyModel         = "model"
	keyMaxTokens     = "max_tokens"
	keyMaxToolRounds = "max_tool_rounds"
	keyDebugOutput   = "debug_output"
	keyDebugLevel    = "debug_level"

	envAPIKey = "ANTHROPIC_API_KEY"

	defaultCacheDir      = "_env/.cache"
	defaultDB            = "_env/flow_gen.db"
	defaultOutputDir     = "_env/output"
	defaultModel         = "claude-opus-5-5"
	defaultMaxTokens     = 64000
	defaultMaxToolRounds = 50
	defaultDebugOutput   = DebugOutputStdout
	defaultDebugLevel    = DebugLevelInfo
)

var ErrInvalid = errors.New("cfg: invalid value")

var current atomic.Pointer[Config]

type Config struct {
	CacheDir        string
	DB              string
	OutputDir       string
	AnthropicAPIKey string
	Model           string
	MaxTokens       int64
	MaxToolRounds   int
	DebugOutput     string
	DebugLevel      string
}

type Option func(v *viper.Viper)

func WithDebugLevel(level string) Option {
	return func(v *viper.Viper) { v.Set(keyDebugLevel, level) }
}

func WithDebugOutput(output string) Option {
	return func(v *viper.Viper) { v.Set(keyDebugOutput, output) }
}

func Load(path string, opts ...Option) (*Config, error) {
	v := newViper()
	for _, opt := range opts {
		opt(v)
	}

	file, err := resolveFile(path)
	if err != nil {
		return nil, err
	}
	if file != "" {
		v.SetConfigFile(file)
		v.SetConfigType("dotenv")
		if err := v.ReadInConfig(); err != nil {
			return nil, fmt.Errorf("cfg: read %s: %w", file, err)
		}
	}

	c := fromViper(v)
	if c.MaxTokens <= 0 {
		return nil, fmt.Errorf("%w: %s must be a positive number", ErrInvalid, keyMaxTokens)
	}
	if c.MaxToolRounds <= 0 {
		return nil, fmt.Errorf("%w: %s must be a positive number", ErrInvalid, keyMaxToolRounds)
	}
	if !slices.Contains(debugOutputs, c.DebugOutput) {
		return nil, fmt.Errorf("%w: %s must be one of %s", ErrInvalid, keyDebugOutput, strings.Join(debugOutputs, ", "))
	}
	if !slices.Contains(debugLevels, c.DebugLevel) {
		return nil, fmt.Errorf("%w: %s must be one of %s", ErrInvalid, keyDebugLevel, strings.Join(debugLevels, ", "))
	}

	current.Store(c)

	Debug("config: log_level=%s db=%s cache=%s output=%s model=%s max_tokens=%d max_tool_rounds=%d",
		c.DebugLevel, c.DB, c.CacheDir, c.OutputDir,
		c.Model, c.MaxTokens, c.MaxToolRounds)

	return c, nil
}

func Get() *Config {
	if c := current.Load(); c != nil {
		return c
	}

	return fromViper(newViper())
}

func newViper() *viper.Viper {
	v := viper.New()
	v.SetDefault(keyCacheDir, defaultCacheDir)
	v.SetDefault(keyDB, defaultDB)
	v.SetDefault(keyOutputDir, defaultOutputDir)
	v.SetDefault(keyModel, defaultModel)
	v.SetDefault(keyMaxTokens, defaultMaxTokens)
	v.SetDefault(keyMaxToolRounds, defaultMaxToolRounds)
	v.SetDefault(keyDebugOutput, defaultDebugOutput)
	v.SetDefault(keyDebugLevel, defaultDebugLevel)
	_ = v.BindEnv(keyAPIKey, envAPIKey)

	return v
}

func fromViper(v *viper.Viper) *Config {
	return &Config{
		CacheDir:        v.GetString(keyCacheDir),
		DB:              v.GetString(keyDB),
		OutputDir:       v.GetString(keyOutputDir),
		AnthropicAPIKey: v.GetString(keyAPIKey),
		Model:           v.GetString(keyModel),
		MaxTokens:       v.GetInt64(keyMaxTokens),
		MaxToolRounds:   v.GetInt(keyMaxToolRounds),
		DebugOutput:     strings.ToLower(v.GetString(keyDebugOutput)),
		DebugLevel:      strings.ToLower(v.GetString(keyDebugLevel)),
	}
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
