package log

import (
	nativelog "log"

	"github.com/sirupsen/logrus"
)

type errorHook struct{}

func (e *errorHook) Levels() []logrus.Level {
	return []logrus.Level{logrus.PanicLevel, logrus.FatalLevel, logrus.ErrorLevel}
}

func (e *errorHook) Fire(entry *logrus.Entry) error {
	nativelog.Println(entry.Message, entry.Data)
	return nil
}
