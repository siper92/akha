package debug

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/siper92/akha/projects/flow_gen/internal/cfg"
)

type DebuggerService interface {
	Log(format string, args ...any)
	LogFile(name string, format string, args ...any) error
}

var (
	once     sync.Once
	debugger DebuggerService
)

func Debugger() DebuggerService {
	once.Do(func() {
		debugger = newFileLogger(
			filepath.Join(cfg.GetCacheDir(), "debug"))
	})

	return debugger
}

type fileLogger struct {
	mu   sync.Mutex
	path string
}

var _ DebuggerService = (*fileLogger)(nil)

func newFileLogger(dir string) *fileLogger {
	return &fileLogger{path: dir}
}

func (l *fileLogger) Log(format string, args ...any) {
	line := fmt.Sprintf(format, args...)
	fmt.Println(line)

	_ = l.LogFile("debug.log", line)
}

func (l *fileLogger) LogFile(name string, format string, args ...any) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	if err := os.MkdirAll(filepath.Dir(l.path), 0o755); err != nil {
		return err
	}

	filePath := filepath.Join(l.path, name)
	file, err := os.OpenFile(filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = fmt.Fprintln(file, fmt.Sprintf(format, args...))
	return err
}
