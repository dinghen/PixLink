package log

import (
	"io"
	"sync"

	"gopkg.in/natefinch/lumberjack.v2"
)

var (
	writemu sync.RWMutex
	writers = make(map[string]io.Writer)
)

func GetRotateWriter(path string) io.Writer {
	if path == "" {
		panic("log: empty rotate writer path")
	}

	writemu.Lock()
	if w, ok := writers[path]; ok {
		writemu.Unlock()
		return w
	}
	writemu.Unlock()

	writemu.Lock()
	defer writemu.Unlock()

	if w, ok := writers[path]; ok {
		return w
	}

	w := &lumberjack.Logger{
		Filename:   path,
		MaxSize:    1,
		MaxAge:     15,
		MaxBackups: 7,
		LocalTime:  true,
	}
	writers[path] = w

	return w
}
