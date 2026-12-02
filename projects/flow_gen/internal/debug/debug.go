package debug

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/siper92/akha/projects/flow_gen/internal/cfg"
)

const logFile = "debug.log"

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
		return cfg.DebugLevelDebug
	case LevelWarn:
		return cfg.DebugLevelWarn
	case LevelError:
		return cfg.DebugLevelError
	default:
		return cfg.DebugLevelInfo
	}
}

func parseLevel(name string) Level {
	switch name {
	case cfg.DebugLevelDebug:
		return LevelDebug
	case cfg.DebugLevelWarn:
		return LevelWarn
	case cfg.DebugLevelError:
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
	once     sync.Once
	debugger DebuggerService
)

func Debugger() DebuggerService {
	once.Do(func() {
		debugger = newLogger(cfg.Get())
	})

	return debugger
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

func newLogger(c *cfg.Config) *logger {
	return &logger{
		dir:    filepath.Join(c.CacheDir, "debug"),
		level:  parseLevel(c.DebugLevel),
		toFile: c.DebugOutput == cfg.DebugOutputFile,
		out:    os.Stdout,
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

	line := fmt.Sprintf("[%s] %s", level, fmt.Sprintf(format, args...))

	l.mu.Lock()
	defer l.mu.Unlock()

	if l.toFile {
		err := l.appendLine(logFile, time.Now().Format(time.RFC3339)+" "+line)
		if err == nil {
			return
		}
		line = fmt.Sprintf("%s (debug file: %v)", line, err)
	}

	fmt.Fprintln(l.out, line)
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
