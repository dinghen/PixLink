package log

import (
	"errors"
	"fmt"
	"io"
	"runtime"

	"github.com/sirupsen/logrus"
)

type ILogger interface {
	SetLevel(lvl string)
	SetOutput(writer io.Writer)
	SetPrintCaller(printCaller bool)
	SetCaller(caller func() (file string, line int, funcName string, err error))

	Debug(args ...any)
	Info(args ...any)
	Warn(args ...any)
	Error(args ...any)

	DebugF(format string, args ...any)
	InfoF(format string, args ...any)
	WarnF(format string, args ...any)
	ErrorF(format string, args ...any)

	WithFields(fields map[string]any) ILogger
}

type Logger struct {
	entry       *logrus.Entry
	level       string
	printCaller bool
	caller      func() (file string, line int, funcName string, err error)
}

func NewLogger() ILogger {
	return newLogger()
}

func newLogger() *Logger {
	l := logrus.New()
	return &Logger{
		entry:       logrus.NewEntry(l),
		level:       l.GetLevel().String(),
		printCaller: false,
		caller:      defaultCaller,
	}
}

func defaultCaller() (file string, line int, funcName string, err error) {
	pc, f, l, ok := runtime.Caller(4)
	if !ok {
		err = errors.New("caller failure")
		return
	}
	funcName = runtime.FuncForPC(pc).Name()
	file, line = f, l
	return
}

func (l *Logger) getCallerInfo(level logrus.Level) map[string]any {
	mp := make(map[string]any)
	if l.printCaller || level != logrus.InfoLevel {
		if l.caller != nil {
			file, line, funcName, err := l.caller()
			if err == nil {
				mp["file"] = fmt.Sprintf("%s:%d", file, line)
				mp["func"] = funcName
			}
		}
	}
	return mp
}

func (l *Logger) log(level logrus.Level, args ...any) {
	if l == nil || l.entry == nil {
		return
	}
	l.entry.WithFields(l.getCallerInfo(level)).Log(level, args...)
}

func (l *Logger) logf(level logrus.Level, format string, args ...any) {
	if l == nil || l.entry == nil {
		return
	}
	l.entry.WithFields(l.getCallerInfo(level)).Logf(level, format, args...)
}

func (l *Logger) SetOutput(writer io.Writer) {
	l.entry.Logger.SetOutput(writer)
}

func (l *Logger) SetLevel(lvl string) {
	if lvl == "" {
		return
	}
	level, err := logrus.ParseLevel(lvl)
	if err != nil {
		return
	}
	l.level = lvl
	l.entry.Logger.Level = level
}

func (l *Logger) SetPrintCaller(printCaller bool) {
	l.printCaller = printCaller
}

func (l *Logger) SetCaller(caller func() (file string, line int, funcName string, err error)) {
	l.caller = caller
}

func (l *Logger) WithFields(fields map[string]any) ILogger {
	entry := l.entry.WithFields(fields)
	return &Logger{
		entry:       entry,
		level:       l.level,
		printCaller: l.printCaller,
		caller:      l.caller,
	}
}

func (l *Logger) Debug(args ...any) { l.log(logrus.DebugLevel, args...) }
func (l *Logger) Info(args ...any)  { l.log(logrus.InfoLevel, args...) }
func (l *Logger) Warn(args ...any)  { l.log(logrus.WarnLevel, args...) }
func (l *Logger) Error(args ...any) { l.log(logrus.ErrorLevel, args...) }

func (l *Logger) DebugF(format string, args ...any) { l.logf(logrus.DebugLevel, format, args...) }
func (l *Logger) InfoF(format string, args ...any)  { l.logf(logrus.InfoLevel, format, args...) }
func (l *Logger) WarnF(format string, args ...any)  { l.logf(logrus.WarnLevel, format, args...) }
func (l *Logger) ErrorF(format string, args ...any) { l.logf(logrus.ErrorLevel, format, args...) }

var log *Logger

func init() {
	log = newLogger()
}

func SetOutput(writer io.Writer) { log.SetOutput(writer) }
func SetLevel(lvl string)        { log.SetLevel(lvl) }
func SetPrintCaller(printCaller bool) {
	log.SetPrintCaller(printCaller)
}
func SetCaller(caller func() (file string, line int, funcName string, err error)) {
	log.SetCaller(caller)
}

func Debug(args ...any) { log.log(logrus.DebugLevel, args...) }
func Info(args ...any)  { log.log(logrus.InfoLevel, args...) }
func Warn(args ...any)  { log.log(logrus.WarnLevel, args...) }
func Error(args ...any) { log.log(logrus.ErrorLevel, args...) }

func DebugF(format string, args ...any) { log.logf(logrus.DebugLevel, format, args...) }
func InfoF(format string, args ...any)  { log.logf(logrus.InfoLevel, format, args...) }
func WarnF(format string, args ...any)  { log.logf(logrus.WarnLevel, format, args...) }
func ErrorF(format string, args ...any) { log.logf(logrus.ErrorLevel, format, args...) }

func WithFields(fields map[string]any) *Logger {
	entry := log.entry.WithFields(fields)
	return &Logger{
		entry:       entry,
		level:       log.level,
		printCaller: log.printCaller,
		caller:      log.caller,
	}
}
