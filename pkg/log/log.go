package log

import (
	"io"
	"runtime"

	"github.com/sirupsen/logrus"
)

type ILogger interface {
	// 输出流与级别控制
	SetOutput(out io.Writer)
	SetLevel(level string)

	// 普通参数日志
	Debug(args ...any)
	Info(args ...any)
	Warn(args ...any)
	Error(args ...any)

	// 格式化日志：注意项目方法名是大写 F
	DebugF(format string, args ...any)
	InfoF(format string, args ...any)
	WarnF(format string, args ...any)
	ErrorF(format string, args ...any)

	// 派生带字段的 logger（如果原接口有）
	WithFields(fields map[string]any) ILogger
	//WithFields(fields logrus.Fields) ILogger
	//WithError(err error) ILogger
}

type Logger struct {
	entry       *logrus.Entry
	level       string
	printCaller bool
	caller      func() (file string, line int, funcName string, ok bool)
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
		caller:      nil,
	}
}

func (l *Logger) log(level logrus.Level, args ...any) {
	if l == nil || l.entry == nil {
		return
	}
	l.entry.Log(level, args...)
}

func (l *Logger) logf(level logrus.Level, format string, args ...any) {
	if l == nil || l.entry == nil {
		return
	}
	l.entry.Logf(level, format, args...)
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

func (l *Logger) SetCaller(skip int) (file string, line int, funcName string, ok bool) {
	if !l.printCaller {
		return "", 0, "", false
	}

	pc, file, line, ok := runtime.Caller(skip)
	if !ok {
		return "", 0, "", false
	}

	fn := runtime.FuncForPC(pc)
	if fn != nil {
		funcName = fn.Name()
	}
	return file, line, funcName, true
}

func (l *Logger) SetPrintCaller(caller bool) {
	l.printCaller = caller
}

func (l *Logger) WithFields(fields map[string]any) ILogger {
	Entry := l.entry.WithFields(fields)
	return &Logger{
		entry:       Entry,
		level:       "",
		printCaller: false,
		caller:      nil,
	}

}

// 普通参数日志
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

func SetOutput(writer io.Writer)        { log.SetOutput(writer) }
func SetLevel(lvl string)               { log.SetLevel(lvl) }
func Debug(args ...any)                 { log.Debug(args...) }
func Info(args ...any)                  { log.Info(args...) }
func Warn(args ...any)                  { log.Warn(args...) }
func Error(args ...any)                 { log.Error(args...) }
func DebugF(format string, args ...any) { log.DebugF(format, args...) }
func InfoF(format string, args ...any)  { log.InfoF(format, args...) }
func WarnF(format string, args ...any)  { log.WarnF(format, args...) }
func ErrorF(format string, args ...any) { log.ErrorF(format, args...) }
