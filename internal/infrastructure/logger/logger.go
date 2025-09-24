package logger

import (
    "strings"

    "github.com/sirupsen/logrus"
)

func New(level string) *logrus.Logger {
    l := logrus.New()
    l.SetFormatter(&logrus.JSONFormatter{})
    switch strings.ToLower(level) {
    case "debug":
        l.SetLevel(logrus.DebugLevel)
    case "warn":
        l.SetLevel(logrus.WarnLevel)
    case "error":
        l.SetLevel(logrus.ErrorLevel)
    default:
        l.SetLevel(logrus.InfoLevel)
    }
    return l
}
