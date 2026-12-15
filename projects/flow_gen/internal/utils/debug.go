package utils

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/fatih/color"
)

const logFile = "log"

type Level int

const (
	LevelDebug Level = iota
	LevelInfo
	LevelWarn
	LevelError
)

func (l Level) String() string {
	switch l {
	case LevelDebug:
		return DebugLevelDebug
	case LevelWarn:
		return DebugLevelWarn
	case LevelError:
		return DebugLevelError
	default:
		return DebugLevelInfo
	}
}

func (l Level) tag() string {
	return fmt.Sprintf("[%s]", l)
}

func (l Level) colorTag() string {
	return levelColor(l).Sprint(l.tag())
}

func levelColor(level Level) *color.Color {
	switch level {
	case LevelDebug:
		return color.New(color.FgCyan, color.Bold)
	case LevelWarn:
		return color.New(color.FgYellow, color.Bold)
	case LevelError:
		return color.New(color.FgRed, color.Bold)
	default:
		return color.New(color.FgGreen, color.Bold)
	}
}

func parseLevel(name string) Level {
	switch name {
	case DebugLevelDebug:
		return LevelDebug
	case DebugLevelWarn:
		return LevelWarn
	case DebugLevelError:
		return LevelError
	default:
		return LevelInfo
	}
}

type DebuggerService interface {
	Debug(format string, args ...any)
	Info(format string, args ...any)
	Warn(format string, args ...any)
	Error(format string, args ...any)
	LogFile(name string, format string, args ...any) error
}

var (
	debugMu  sync.RWMutex
	debugger DebuggerService
)

// InitDebugger sets the debugger used by Debug, Info, Warn and Error.
// The console messages are written to out, a nil out defaults to os.Stdout.
func InitDebugger(c *Config, out io.Writer) DebuggerService {
	d := newLogger(c, out)

	debugMu.Lock()
	debugger = d
	debugMu.Unlock()

	return d
}

// Debugger returns the current debugger, it is initiated with the current config and os.Stdout on first use.
func Debugger() DebuggerService {
	debugMu.RLock()
	d := debugger
	debugMu.RUnlock()

	if d != nil {
		return d
	}

	return InitDebugger(Get(), os.Stdout)
}

func Debug(format string, args ...any) { Debugger().Debug(format, args...) }

func Info(format string, args ...any) { Debugger().Info(format, args...) }

func Warn(format string, args ...any) { Debugger().Warn(format, args...) }

func Error(format string, args ...any) { Debugger().Error(format, args...) }

type logger struct {
	mu     sync.Mutex
	dir    string
	level  Level
	toFile bool
	out    io.Writer
}

var _ DebuggerService = (*logger)(nil)

func newLogger(c *Config, out io.Writer) *logger {
	if out == nil {
		out = os.Stdout
	}

	return &logger{
		dir:    filepath.Join(c.CacheDir, "debug"),
		level:  parseLevel(c.DebugLevel),
		toFile: c.DebugOutput == DebugOutputFile,
		out:    out,
	}
}

func (l *logger) Debug(format string, args ...any) { l.log(LevelDebug, format, args...) }

func (l *logger) Info(format string, args ...any) { l.log(LevelInfo, format, args...) }

func (l *logger) Warn(format string, args ...any) { l.log(LevelWarn, format, args...) }

func (l *logger) Error(format string, args ...any) { l.log(LevelError, format, args...) }

func (l *logger) LogFile(name string, format string, args ...any) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	return l.appendLine(name, fmt.Sprintf(format, args...))
}

func (l *logger) log(level Level, format string, args ...any) {
	if level < l.level {
		return
	}

	message := fmt.Sprintf(format, args...)

	l.mu.Lock()
	defer l.mu.Unlock()

	if l.toFile {
		err := l.appendLine(logFile, time.Now().Format(time.RFC3339)+" "+level.tag()+" "+message)
		if err == nil {
			return
		}
		message = fmt.Sprintf("%s (debug file: %v)", message, err)
	}

	fmt.Fprintln(l.out, level.colorTag()+" "+message)
}

func (l *logger) appendLine(name, line string) error {
	filePath := filepath.Join(l.dir, name)
	if err := os.MkdirAll(filepath.Dir(filePath), 0o755); err != nil {
		return err
	}

	file, err := os.OpenFile(filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = fmt.Fprintln(file, line)
	return err
}
